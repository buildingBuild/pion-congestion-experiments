package experiment

import (
	"encoding/binary"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pion/transport/v4/vnet"
	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/buildingBuild/pion-congestion-experiments/internal/metrics"
)

func TestVideoLossRecovery(t *testing.T) {
	output := validationDirectory(t)
	rows := [][]string{{"controller", "phase", "duration_ms", "target_start_bps", "target_min_bps", "target_end_bps",
		"sent_rtp_mbps", "received_rtp_mbps", "peak_cumulative_loss_percent", "dropped_transmissions", "twcc_reports"}}
	for _, mode := range []string{"fixed", "gcc"} {
		t.Run(mode, func(t *testing.T) {
			var impair atomic.Bool
			var dropped atomic.Uint64
			filter := func(chunk vnet.Chunk) bool {
				data := chunk.UserData()
				isRTP := len(data) >= 12 && data[0]>>6 == 2 && !(data[1] >= 192 && data[1] <= 223)
				if impair.Load() && isRTP && binary.BigEndian.Uint16(data[2:4])%5 == 0 {
					dropped.Add(1)
					return false
				}
				return true
			}
			config := DefaultConfig()
			config.Controller.Mode, config.Controller.InitialBitrate, config.Controller.MaxBitrate = mode, 800_000, 2_000_000
			config.Metrics.CSVPath = filepath.Join(output, mode+".csv")
			session := openTestVideo(t, config, filter)
			peers, estimator, observer := session.peers, session.controller, session.observer
			monitor := session.sampler
			monitor.Start(time.Now())
			frame := time.Second / 30
			ticker := time.NewTicker(frame)
			defer ticker.Stop()
			preLossTarget, lossMin, recoveryTarget := 0, 0, 0
			for _, phase := range []string{"clean", "loss", "recovery"} {
				impair.Store(phase == "loss")
				before, _ := observer.Snapshot()
				receivedBefore := metrics.ReadRTP(peers.receiver, "video")
				started := time.Now()
				startTarget := estimator.GetTargetBitrate()
				minimum := startTarget
				peakLoss := 0.0
				dropsBefore, reportsBefore := dropped.Load(), observer.FeedbackReports()
				for i := 0; i < 60; i++ {
					<-ticker.C
					target := estimator.GetTargetBitrate()
					if target < config.Controller.MinBitrate || target > config.Controller.MaxBitrate {
						t.Fatalf("target outside configured bounds: %d", target)
					}
					minimum = min(minimum, target)
					payload := make([]byte, videoPayloadBytes(target, frame))
					fillSample(payload, i, "video")
					if err := session.track.local.WriteSample(media.Sample{Data: payload, Duration: frame}); err != nil {
						t.Fatal(err)
					}
					if i%15 == 14 {
						if err := monitor.Sample(peers.sender, peers.receiver, phase); err != nil {
							t.Fatal(err)
						}
						received := metrics.ReadRTP(peers.receiver, "video")
						peakLoss = max(peakLoss, metrics.LossPercent(received.Packets, received.LostPackets))
					}
				}
				duration := time.Since(started)
				endTarget := estimator.GetTargetBitrate()
				minimum = min(minimum, endTarget)
				after, err := observer.Snapshot()
				if err != nil {
					t.Fatal(err)
				}
				receivedAfter := metrics.ReadRTP(peers.receiver, "video")
				drops := dropped.Load() - dropsBefore
				reports := observer.FeedbackReports() - reportsBefore
				rows = append(rows, []string{mode, phase, formatNumber(float64(duration) / float64(time.Millisecond)),
					strconv.Itoa(startTarget), strconv.Itoa(minimum), strconv.Itoa(endTarget),
					formatNumber(metrics.RateMbps(after.Bytes, before.Bytes, duration)),
					formatNumber(metrics.RateMbps(receivedAfter.Bytes, receivedBefore.Bytes, duration)),
					formatNumber(peakLoss), strconv.FormatUint(drops, 10), strconv.FormatUint(reports, 10)})
				t.Logf("%s %s: target=%d -> %d (min=%d) RTP send=%.3f Mbit/s loss-peak=%.2f%% dropped=%d TWCC=%d",
					mode, phase, startTarget, endTarget, minimum, metrics.RateMbps(after.Bytes, before.Bytes, duration), peakLoss, drops, reports)
				if mode == "gcc" {
					t.Logf("upstream GCC stats at %s end: %+v", phase, estimator.GetStats())
				}
				if mode == "fixed" && (startTarget != config.Controller.InitialBitrate || endTarget != config.Controller.InitialBitrate || minimum != config.Controller.InitialBitrate) {
					t.Fatal("fixed controller changed its target")
				}
				switch phase {
				case "clean":
					preLossTarget = endTarget
				case "loss":
					lossMin = minimum
					if drops == 0 || peakLoss <= 0 {
						t.Fatal("loss injection was not observed by the receiver")
					}
				case "recovery":
					recoveryTarget = endTarget
				}
			}
			if observer.FeedbackReports() == 0 || session.track.received.packets.Load() == 0 {
				t.Fatal("missing media delivery or TWCC feedback")
			}
			if mode == "gcc" && (float64(lossMin) >= float64(preLossTarget)*.95 || recoveryTarget <= lossMin) {
				t.Fatalf("GCC did not reduce and recover: before-loss=%d loss-min=%d recovery-end=%d", preLossTarget, lossMin, recoveryTarget)
			}
		})
	}
	writeValidationResults(t, output, rows)
}

func formatNumber(value float64) string { return strconv.FormatFloat(value, 'f', 6, 64) }
