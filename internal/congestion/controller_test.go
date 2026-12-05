package congestion

import (
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
)

func TestFixedControllerPacesPacketsAndIgnoresFeedback(t *testing.T) {
	options := testConfig()
	options.Mode = "fixed"
	options.MinBitrate, options.InitialBitrate = 50_000, 80_000
	controller, err := New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })
	writes := make(chan time.Time, 3)
	writer := controller.AddStream(&interceptor.StreamInfo{SSRC: 7}, interceptor.RTPWriterFunc(
		func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
			writes <- time.Now()
			return header.MarshalSize() + len(payload), nil
		}))
	for i := 0; i < 3; i++ {
		_, err := writer.Write(&rtp.Header{Version: 2, SSRC: 7, SequenceNumber: uint16(i)}, make([]byte, 1000), nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	var times []time.Time
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for len(times) < 3 {
		select {
		case at := <-writes:
			times = append(times, at)
		case <-deadline.C:
			t.Fatal("pacer did not release the queued packets")
		}
	}
	if times[2].Sub(times[0]) < 50*time.Millisecond {
		t.Fatal("packets were sent in an unpaced burst")
	}
	if err := controller.WriteRTCP([]rtcp.Packet{&rtcp.ReceiverReport{}}, nil); err != nil {
		t.Fatal(err)
	}
	if got := controller.GetTargetBitrate(); got != 80_000 {
		t.Fatalf("fixed controller adapted to feedback: %d", got)
	}
}

func TestControllersRegisterRetransmissionStreams(t *testing.T) {
	for _, mode := range []string{"fixed", "gcc"} {
		t.Run(mode, func(t *testing.T) {
			options := testConfig()
			options.Mode = mode
			controller, err := New(options)
			if err != nil {
				t.Fatal(err)
			}
			defer controller.Close()
			var deliveredSSRC uint32
			writer := controller.AddStream(&interceptor.StreamInfo{SSRC: 7, SSRCRetransmission: 8}, interceptor.RTPWriterFunc(
				func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
					deliveredSSRC = header.SSRC
					return header.MarshalSize() + len(payload), nil
				}))
			if _, err := writer.Write(&rtp.Header{Version: 2, SSRC: 8}, []byte{1, 2, 3}, nil); err != nil {
				t.Fatalf("RTX packet rejected by pacer: %v", err)
			}
			if deliveredSSRC != 8 {
				t.Fatalf("RTX did not reach downstream writer: %d", deliveredSSRC)
			}
		})
	}
}

func testConfig() Config {
	return Config{Mode: Fixed, InitialBitrate: 1_000_000, MinBitrate: 100_000, MaxBitrate: 5_000_000}
}
