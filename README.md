# Pion congestion experiments

A Go/Pion testbed for text, synthetic audio, and video traffic between two local
peers. Video can use synthetic bytes or a local MP4, with legacy, fixed-rate, or
GCC control and TWCC feedback.

## Code layout

| Package | Responsibility |
| --- | --- |
| `internal/cli` | Arguments, interactive menu, and input prompts |
| `internal/experiment` | Peer setup, signaling, media sessions, and sample generation |
| `internal/congestion` | Fixed/GCC controllers, bitrate limits, RTX registration, and TWCC normalization |
| `internal/pacing` | Packet scheduling, backpressure, and shutdown |
| `internal/metrics` | RTP counters, interval samples, RTT, and CSV output |
| `internal/video` | MP4 conversion, VP8 frame reading, looping, and receiver recording |

`main.go` calls the CLI. Tests live beside the packages they exercise. The
analysis script is in `scripts/`.

## Run

Requires Go 1.26.1 or newer and permission to open local UDP sockets. Both peers
run in the same process; no public STUN/TURN server is required.

```sh
go run .
go run . text hello from A
go run . audio -duration 3s
go run . video -duration 5s -video-start-bytes 4000 -video-step-bytes 1000
go run . video -duration 10s -controller fixed -bitrate 1000000
go run . video -duration 10s -controller gcc -bitrate 500000 -max-bitrate 2000000
go run . video -video-file media/local-demo.mp4 -controller gcc -duration 8s
```

The video menu offers synthetic bytes or a local MP4. Select fixed/GCC through
CLI flags. In `all` mode, controller, source, and CSV options apply to video.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-controller` | `legacy` | `legacy`, `fixed`, or `gcc` |
| `-bitrate` | `1000000` | Fixed or initial GCC target, bits/s |
| `-min-bitrate` | `100000` | Minimum effective target, bits/s |
| `-max-bitrate` | `5000000` | Maximum effective target, bits/s |
| `-metrics-every` | `500ms` | Video sampling interval; at least `10ms` |
| `-csv` | disabled | New metrics file; existing files are rejected |
| `-frame-skipping` | false | Skip overdue synthetic frames with fixed/GCC control |
| `-frame-latency-budget` | `100ms` | Maximum allowed frame schedule delay; must be positive |
| `-nack-retries` | `2` | Maximum NACK requests per missing packet in fixed/GCC mode; `1..10` |
| `-video-source` | `synthetic` | `synthetic` or `file` |
| `-video-file` | none | Local MP4 path; selects `file` unless source is explicitly set |
| `-video-loop` | false | Repeat the file until the run duration ends |
| `-record-video` | disabled | Save received VP8 as a new `.ivf` recording |

Synthetic fixed/GCC modes derive sample size from the target. Payload size flags
(`-video-start-bytes`, `-video-step-bytes`, `-video-step-every`) require the
synthetic source with the legacy controller. Controlled bitrate bounds must
satisfy `100000 <= min <= initial <= max <= 100000000`.

Enable frame skipping for synthetic fixed/GCC runs:

```sh
go run . video -controller gcc -duration 10s -frame-skipping -frame-latency-budget 100ms
```

Each scheduled frame has a deadline equal to its scheduled time plus the latency
budget. After a blocked send, expired frame slots are skipped before allocating
payloads. Generation resumes at the next eligible slot. Skipping advances RTP
time without sending packets or introducing sequence gaps. It does not cancel
packets already being transmitted, predict transmission completion, or guarantee
end-to-end latency. MP4 and legacy-mode skipping are rejected.

Live output, the final summary, and CSVs include cumulative `frames_generated`,
`frames_sent`, and `frames_skipped` counts. Sent means successfully submitted to
Pion, not confirmed receiver delivery. Skip events report lateness, budget, and
`latency_budget_exceeded`; `frame_skip_reason` retains the last skip reason and
is empty before any skip. Skipping is disabled by default.

## Local MP4 input

File mode requires FFmpeg with the `libvpx` encoder on PATH. It converts up to the
requested run duration into temporary VP8/IVF at 30 fps, preserving the input
dimensions apart from rounding odd dimensions down to even values. Audio is
excluded. The original MP4 is not modified; temporary files are removed afterward.

The video is encoded once at 90% of the initial bitrate. Every encoded frame is
sent intact. Fixed/GCC control packet pacing; they do not re-encode the file or
change its quality during the run. Backpressure can slow frame delivery. The
run ends at the duration limit or file EOF, unless looping is enabled.

```sh
mkdir -p results
go run . video -video-file media/local-demo.mp4 -controller gcc -duration 8s -record-video results/received.ivf -csv results/video.csv
ffmpeg -i results/received.ivf -c:v libx264 -pix_fmt yuv420p results/received.mp4
```

Recording requires file mode. Existing recordings are rejected. The IVF recorder
stores frames from received RTP; it is best-effort under loss and reordering.
The validation test checks intact frame delivery and successful FFmpeg decoding
over a lossless in-memory network.

## Sending and metrics

Controlled synthetic video allocates 90% of its RTP target to payload and keeps
10% for packetization overhead. The pacer serializes writes and blocks until
the next scheduled departure. It supports primary and negotiated RTX streams,
propagates write errors, and cancels waits on close. Controller selection is per
run. GCC uses the existing Pion `cc.BandwidthEstimator` interface.

Video statistics print during the run. To save them:

```sh
mkdir -p results
go run . video -controller gcc -duration 10s -csv results/gcc-01.csv
```

Use a new filename for each run. Rates are in Mbit/s; RTT and jitter are in
milliseconds. Empty CSV measurements are unavailable. Sent bytes include RTP
headers and payload, excluding SRTP, UDP, and IP overhead.

## Tests and measurements

```sh
go test ./...
go test -race ./... -timeout=90s
go vet ./...
```

Integration tests use Pion's in-memory `vnet` network. They check delivery,
feedback, rate bounds, loss response, and subsequent target growth. Unit tests
cover pacing, shutdown, configuration, metric calculations, and CSV handling.

The MP4 test generates a small local fixture when FFmpeg is available. To use
an existing MP4 and preserve decoded receiver recordings:

```sh
PION_TEST_VIDEO="$PWD/media/local-demo.mp4" PION_VIDEO_RESULTS_DIR="$PWD/results/video" go test ./internal/experiment -run '^TestVideoFileDelivery$' -v -count=1 -timeout=45s
```

Each controller produces `received.ivf`, a playable `received.mp4`, sampled
metrics, and a manifest. The test compares received encoded frames with the
converted source and decodes the recording with FFmpeg.

To preserve three loss/recovery runs and measure the standalone pacer:

```sh
PION_TEST_RESULTS_DIR="$PWD/results/validation" go test ./internal/experiment -run '^TestVideoLossRecovery$' -v -count=3 -timeout=90s
go test ./internal/pacing -run '^$' -bench '^BenchmarkPacer$' -benchtime=1s -count=3 -benchmem > results/validation/pacer-bench.txt
python3 scripts/summarize_validation.py results/validation
```

The runner creates a directory per repetition with raw CSVs, phase summaries,
and metadata. The script aggregates passing runs. Generated results are ignored
by Git.

## Research scope

Synthetic mode does not produce a decodable movie. File mode produces real
encoded video, but local and in-memory runs do not establish Internet throughput,
rendering quality, or bottleneck capacity.

Syntra's policy, belief construction, encoder adaptation, FEC, and frame skipping
are not implemented. GCC is Pion's Go implementation with a custom pacer and a
TWCC padding guard, rather than the Chromium executable in the original
[Syntra artifact](https://github.com/tonyPan123/syntra-experiment). The
[paper](https://www.usenix.org/system/files/nsdi26-pan.pdf) describes the full
research system.
