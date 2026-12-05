package metrics

import (
	"sync"
	"sync/atomic"

	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
)

type SenderStats struct {
	Bytes, Packets uint64
}

// Bytes includes RTP headers and payload, excluding SRTP/UDP/IP overhead.
type Observer struct {
	interceptor.NoOp
	mu          sync.Mutex
	sent        SenderStats
	writeErr    error
	twccReports atomic.Uint64
}

func (o *Observer) NewInterceptor(string) (interceptor.Interceptor, error) { return o, nil }

func (o *Observer) FeedbackReports() uint64 { return o.twccReports.Load() }

func (o *Observer) Snapshot() (SenderStats, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.sent, o.writeErr
}

func (o *Observer) BindLocalStream(_ *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	return interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, attributes interceptor.Attributes) (int, error) {
		n, err := writer.Write(header, payload, attributes)
		o.mu.Lock()
		defer o.mu.Unlock()
		if err == nil {
			o.sent.Bytes += uint64(header.MarshalSize() + len(payload))
			o.sent.Packets++
		} else if o.writeErr == nil {
			o.writeErr = err
		}
		return n, err
	})
}

func (o *Observer) BindRTCPReader(reader interceptor.RTCPReader) interceptor.RTCPReader {
	return interceptor.RTCPReaderFunc(func(b []byte, attributes interceptor.Attributes) (int, interceptor.Attributes, error) {
		n, attributes, err := reader.Read(b, attributes)
		if err == nil {
			packets, parseErr := rtcp.Unmarshal(b[:n])
			if parseErr == nil {
				for _, packet := range packets {
					if _, ok := packet.(*rtcp.TransportLayerCC); ok {
						o.twccReports.Add(1)
					}
				}
			}
		}
		return n, attributes, err
	})
}
