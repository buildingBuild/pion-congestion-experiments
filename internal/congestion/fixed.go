package congestion

import (
	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/gcc"
	"github.com/pion/rtcp"
)

type fixedController struct {
	pacer   gcc.Pacer
	bitrate int
}

func (c *fixedController) AddStream(info *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	c.pacer.AddStream(info.SSRC, writer)
	if info.SSRCRetransmission != 0 {
		c.pacer.AddStream(info.SSRCRetransmission, writer)
	}
	return c.pacer
}

func (c *fixedController) WriteRTCP([]rtcp.Packet, interceptor.Attributes) error { return nil }
func (c *fixedController) GetTargetBitrate() int                                 { return c.bitrate }
func (c *fixedController) OnTargetBitrateChange(func(int))                       {}
func (c *fixedController) GetStats() map[string]any                              { return nil }
func (c *fixedController) Close() error                                          { return c.pacer.Close() }
