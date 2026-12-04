#!/usr/bin/env python3
"""Summarize saved vnet runs and standalone pacer measurements."""

import argparse
import csv
import json
import re
import statistics
import sys
from pathlib import Path

PHASE_METRICS = (
    "duration_ms",
    "target_start_bps",
    "target_min_bps",
    "target_end_bps",
    "sent_rtp_mbps",
    "received_rtp_mbps",
    "peak_cumulative_loss_percent",
    "dropped_transmissions",
    "twcc_reports",
)


def load_runs(directory):
    groups = {}
    run_names = []
    for run in sorted(directory.glob("loss-recovery-*")):
        if not run.is_dir():
            continue
        metadata_path = run / "run.json"
        if not metadata_path.exists():
            print(f"Skipping incomplete run: {run}", file=sys.stderr)
            continue
        metadata = json.loads(metadata_path.read_text())
        if metadata.get("test_passed") is not True:
            print(f"Skipping failed run: {run}", file=sys.stderr)
            continue
        run_names.append(run.name)
        with (run / "summary.csv").open(newline="") as source:
            for row in csv.DictReader(source):
                key = row["controller"], row["phase"]
                groups.setdefault(key, []).append(row)
    return groups, run_names


def summarize_phases(groups):
    summaries = []
    for (controller, phase), rows in groups.items():
        summary = {"controller": controller, "phase": phase, "runs": len(rows)}
        for field in PHASE_METRICS:
            values = [float(row[field]) for row in rows]
            summary[field + "_mean"] = statistics.mean(values)
            summary[field + "_min"] = min(values)
            summary[field + "_max"] = max(values)
        summaries.append(summary)
    return summaries


def read_benchmarks(path):
    measurements = {}
    pattern = r"^Benchmark(?:Packet)?Pacer/(\d+)Mbps.*?\s([\d.]+) achieved-Mbps"
    for match in re.finditer(pattern, path.read_text(), re.M):
        measurements.setdefault(int(match[1]), []).append(float(match[2]))
    return [
        {
            "target_mbps": target,
            "runs": len(values),
            "achieved_mbps_mean": statistics.mean(values),
            "achieved_mbps_min": min(values),
            "achieved_mbps_max": max(values),
        }
        for target, values in sorted(measurements.items())
    ]


def format_report(phases, benchmarks):
    lines = [
        "# Measured validation results",
        "",
        "Synthetic Pion vnet measurements; no physical network or capacity benchmark.",
        "",
        "| Controller | Phase | Runs | Mean end target (Mbps) | Mean RTP send (Mbps) | Mean duration (s) |",
        "| --- | --- | --- | --- | --- | --- |",
    ]
    for phase in phases:
        lines.append(
            f"| {phase['controller']} | {phase['phase']} | {phase['runs']} | "
            f"{phase['target_end_bps_mean'] / 1e6:.3f} | "
            f"{phase['sent_rtp_mbps_mean']:.3f} | "
            f"{phase['duration_ms_mean'] / 1000:.3f} |"
        )
    lines.extend([
        "",
        "Standalone pacer, 1,200-byte RTP packets, no-op downstream writer; timers included.",
        "",
        "| Configured target (Mbps) | Runs | Mean achieved (Mbps) | Observed range (Mbps) |",
        "| --- | --- | --- | --- |",
    ])
    for benchmark in benchmarks:
        lines.append(
            f"| {benchmark['target_mbps']} | {benchmark['runs']} | "
            f"{benchmark['achieved_mbps_mean']:.3f} | "
            f"{benchmark['achieved_mbps_min']:.3f}–{benchmark['achieved_mbps_max']:.3f} |"
        )
    lines.extend([
        "",
        "These runs validate behavior. Three repetitions do not establish a general "
        "performance guarantee or superiority over another controller.",
        "",
    ])
    return "\n".join(lines)


def save_summary(directory, run_names, phases, benchmarks):
    data = {"source_runs": run_names, "vnet": phases, "pacer": benchmarks}
    (directory / "aggregate.json").write_text(json.dumps(data, indent=2) + "\n")
    with (directory / "aggregate.csv").open("w", newline="") as target:
        writer = csv.DictWriter(target, fieldnames=phases[0].keys())
        writer.writeheader()
        writer.writerows(phases)
    report = format_report(phases, benchmarks)
    (directory / "summary.md").write_text(report)
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("results", type=Path, help="saved runs and pacer-bench.txt directory")
    directory = parser.parse_args().results
    groups, run_names = load_runs(directory)
    if not groups:
        parser.error("no completed, passing vnet runs found")
    benchmarks = read_benchmarks(directory / "pacer-bench.txt")
    if not benchmarks:
        parser.error("no pacer benchmark measurements found")
    print(save_summary(directory, run_names, summarize_phases(groups), benchmarks))


if __name__ == "__main__":
    main()
