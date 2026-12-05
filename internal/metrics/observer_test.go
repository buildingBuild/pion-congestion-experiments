package metrics

import (
	"errors"
	"testing"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

func TestObserverCountsOnlySuccessfulDownstreamWrites(t *testing.T) {
	observer := &Observer{}
	writeFailure := errors.New("socket write failed")
	writer := observer.BindLocalStream(nil, interceptor.RTPWriterFunc(
		func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
			if header.SequenceNumber == 2 {
				return 0, writeFailure
			}
			return header.MarshalSize() + len(payload), nil
		}))
	header := &rtp.Header{Version: 2, SequenceNumber: 1}
	if _, err := writer.Write(header, make([]byte, 100), nil); err != nil {
		t.Fatal(err)
	}
	header.SequenceNumber = 2
	if _, err := writer.Write(header, make([]byte, 100), nil); !errors.Is(err, writeFailure) {
		t.Fatal("downstream failure was not propagated")
	}
	stats, err := observer.Snapshot()
	if stats.Packets != 1 || stats.Bytes != 112 || !errors.Is(err, writeFailure) {
		t.Fatalf("failed write counted as delivered: %+v, %v", stats, err)
	}
}
