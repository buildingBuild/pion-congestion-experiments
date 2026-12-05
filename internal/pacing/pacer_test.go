package pacing

import (
	"errors"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

func TestPacerCloseCancelsWaitingWrite(t *testing.T) {
	pacer := New(80_000, 50_000, 100_000)
	pacer.AddStream(1, interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
		return header.MarshalSize() + len(payload), nil
	}))
	header := &rtp.Header{Version: 2, SSRC: 1}
	if _, err := pacer.Write(header, make([]byte, 10_000), nil); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := pacer.Write(header, []byte{1}, nil)
		result <- err
	}()
	if err := pacer.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, ErrClosed) {
			t.Fatalf("expected cancelled paced write, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pacer close left a write blocked")
	}
	if err := pacer.Close(); err != nil {
		t.Fatalf("repeated close failed: %v", err)
	}
}

func TestPacerEnforcesRateBoundsAndPropagatesErrors(t *testing.T) {
	pacer := New(500_000, 100_000, 1_000_000)
	defer pacer.Close()
	pacer.SetTargetBitrate(1)
	if got := pacer.bitrate.Load(); got != 100_000 {
		t.Fatalf("bitrate below configured minimum: %d", got)
	}
	pacer.SetTargetBitrate(10_000_000)
	if got := pacer.bitrate.Load(); got != 1_000_000 {
		t.Fatalf("bitrate above configured maximum: %d", got)
	}
	writeFailure := errors.New("write failed")
	pacer.AddStream(1, interceptor.RTPWriterFunc(func(*rtp.Header, []byte, interceptor.Attributes) (int, error) {
		return 0, writeFailure
	}))
	if _, err := pacer.Write(&rtp.Header{SSRC: 1}, nil, nil); !errors.Is(err, writeFailure) {
		t.Fatalf("write failure was swallowed: %v", err)
	}
	if _, err := pacer.Write(&rtp.Header{SSRC: 2}, nil, nil); err == nil {
		t.Fatal("unregistered RTP stream was accepted")
	}
}
