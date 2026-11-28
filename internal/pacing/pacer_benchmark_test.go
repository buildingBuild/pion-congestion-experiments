package pacing

import (
	"fmt"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

// Includes timer waits: ns/op is not CPU processing cost.
func BenchmarkPacer(b *testing.B) {
	for _, bitrate := range []int{1_000_000, 5_000_000, 10_000_000} {
		b.Run(fmt.Sprintf("%dMbps", bitrate/1_000_000), func(b *testing.B) {
			pacer := New(bitrate, 100_000, 100_000_000)
			defer pacer.Close()
			pacer.AddStream(1, interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
				return header.MarshalSize() + len(payload), nil
			}))
			header := &rtp.Header{Version: 2, SSRC: 1}
			payload := make([]byte, 1188)
			b.SetBytes(1200)
			b.ReportAllocs()
			b.ResetTimer()
			started := time.Now()
			for i := 0; i < b.N; i++ {
				if _, err := pacer.Write(header, payload, nil); err != nil {
					b.Fatal(err)
				}
			}
			elapsed := time.Since(started)
			b.StopTimer()
			b.ReportMetric(float64(bitrate)/1_000_000, "target-Mbps")
			b.ReportMetric(float64(b.N)*1200*8/elapsed.Seconds()/1_000_000, "achieved-Mbps")
		})
	}
}
