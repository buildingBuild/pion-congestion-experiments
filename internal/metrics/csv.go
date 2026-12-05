package metrics

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"
)

var csvHeader = []string{
	"timestamp_utc", "elapsed_ms", "interval_ms", "phase", "controller",
	"target_sending_rate_mbps", "actual_sending_rate_mbps", "receiving_throughput_mbps",
	"rtt_ms", "rtt_source", "jitter_ms", "packet_loss_percent", "packets_lost",
	"packets_sent", "packets_received", "twcc_feedback_reports", "controller_decision",
	"frames_generated", "frames_sent", "frames_skipped", "frame_skip_reason",
}

type csvLog struct {
	file   *os.File
	writer *csv.Writer
}

func openCSV(path string) (*csvLog, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return nil, fmt.Errorf("create metrics CSV: %w", err)
	}
	log := &csvLog{file: file, writer: csv.NewWriter(file)}
	if err := log.write(csvHeader); err != nil {
		_ = file.Close()
		return nil, err
	}
	return log, nil
}

func (log *csvLog) write(row []string) error {
	if err := log.writer.Write(row); err != nil {
		return fmt.Errorf("write metrics CSV: %w", err)
	}
	log.writer.Flush()
	if err := log.writer.Error(); err != nil {
		return fmt.Errorf("flush metrics CSV: %w", err)
	}
	return nil
}

func (log *csvLog) Write(sample Sample) error {
	return log.write([]string{
		sample.Timestamp.UTC().Format(time.RFC3339Nano), number(float64(sample.Elapsed) / float64(time.Millisecond)),
		number(float64(sample.Interval) / float64(time.Millisecond)), sample.Phase, sample.Controller,
		optionalNumber(sample.TargetMbps), number(sample.SentMbps), optionalNumber(sample.ReceivedMbps),
		optionalNumber(sample.RTTMillis), sample.RTTSource, optionalNumber(sample.JitterMillis), optionalNumber(sample.LossPercent),
		strconv.FormatInt(sample.LostPackets, 10), strconv.FormatUint(sample.SentPackets, 10),
		strconv.FormatUint(sample.ReceivedPackets, 10), strconv.FormatUint(sample.FeedbackReports, 10), sample.Decision,
		strconv.FormatUint(sample.Frames.Generated, 10), strconv.FormatUint(sample.Frames.Sent, 10),
		strconv.FormatUint(sample.Frames.Skipped, 10), sample.Frames.SkipReason,
	})
}

func (log *csvLog) Close() error {
	if log.file == nil {
		return nil
	}
	file := log.file
	log.file = nil
	log.writer.Flush()
	writeErr := log.writer.Error()
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("flush metrics CSV: %w", writeErr)
	}
	return closeErr
}

func number(value float64) string { return strconv.FormatFloat(value, 'f', 6, 64) }
func optionalNumber(value *float64) string {
	if value == nil {
		return ""
	}
	return number(*value)
}
