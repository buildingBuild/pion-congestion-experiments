package congestion

import (
	"sync"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/rtcp"
)

type gccController struct {
	cc.BandwidthEstimator
	minBitrate, maxBitrate int
	feedbackMu             sync.Mutex
	lastReportedLoss       float64
}

func (c *gccController) AddStream(info *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	primary := c.BandwidthEstimator.AddStream(info, writer)
	if info.SSRCRetransmission != 0 {
		rtx := *info
		rtx.SSRC = info.SSRCRetransmission
		c.BandwidthEstimator.AddStream(&rtx, writer)
	}
	return primary
}

func (c *gccController) WriteRTCP(packets []rtcp.Packet, attributes interceptor.Attributes) error {
	// Pion v0.1.45 counts TWCC padding as loss; trim only the estimator input.
	normalized := make([]rtcp.Packet, len(packets))
	copy(normalized, packets)
	for i, packet := range packets {
		if feedback, ok := packet.(*rtcp.TransportLayerCC); ok {
			view := trimTWCCPadding(feedback)
			normalized[i] = view
			if view.PacketStatusCount > 0 {
				lost := 0
				for _, chunk := range view.PacketChunks {
					switch chunk := chunk.(type) {
					case *rtcp.RunLengthChunk:
						if chunk.PacketStatusSymbol == rtcp.TypeTCCPacketNotReceived {
							lost += int(chunk.RunLength)
						}
					case *rtcp.StatusVectorChunk:
						for _, symbol := range chunk.SymbolList {
							if symbol == rtcp.TypeTCCPacketNotReceived {
								lost++
							}
						}
					}
				}
				c.feedbackMu.Lock()
				c.lastReportedLoss = float64(lost) / float64(view.PacketStatusCount)
				c.feedbackMu.Unlock()
			}
		}
	}
	return c.BandwidthEstimator.WriteRTCP(normalized, attributes)
}

func (c *gccController) GetStats() map[string]any {
	stats := c.BandwidthEstimator.GetStats()
	c.feedbackMu.Lock()
	stats["lastReportedLoss"] = c.lastReportedLoss
	c.feedbackMu.Unlock()
	return stats
}

func (c *gccController) GetTargetBitrate() int {
	return clampBitrate(c.BandwidthEstimator.GetTargetBitrate(), c.minBitrate, c.maxBitrate)
}

func (c *gccController) OnTargetBitrateChange(callback func(int)) {
	if callback == nil {
		c.BandwidthEstimator.OnTargetBitrateChange(nil)
		return
	}
	c.BandwidthEstimator.OnTargetBitrateChange(func(rate int) {
		callback(clampBitrate(rate, c.minBitrate, c.maxBitrate))
	})
}
