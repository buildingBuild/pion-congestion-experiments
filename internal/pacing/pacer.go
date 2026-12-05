package pacing

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

var ErrClosed = errors.New("packet pacer closed")

type Pacer struct {
	sendMu     sync.Mutex
	nextSend   time.Time
	bitrate    atomic.Int64
	minBitrate int
	maxBitrate int
	streamsMu  sync.RWMutex
	writers    map[uint32]interceptor.RTPWriter
	closed     chan struct{}
	closeOnce  sync.Once
}

func New(initial, minimum, maximum int) *Pacer {
	p := &Pacer{
		minBitrate: minimum,
		maxBitrate: maximum,
		writers:    make(map[uint32]interceptor.RTPWriter),
		closed:     make(chan struct{}),
	}
	p.SetTargetBitrate(initial)
	return p
}

func (p *Pacer) AddStream(ssrc uint32, writer interceptor.RTPWriter) {
	p.streamsMu.Lock()
	defer p.streamsMu.Unlock()
	p.writers[ssrc] = writer
}

func (p *Pacer) SetTargetBitrate(bitrate int) {
	p.bitrate.Store(int64(max(p.minBitrate, min(bitrate, p.maxBitrate))))
}

func (p *Pacer) Write(header *rtp.Header, payload []byte, attributes interceptor.Attributes) (int, error) {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()
	select {
	case <-p.closed:
		return 0, ErrClosed
	default:
	}
	p.streamsMu.RLock()
	writer, ok := p.writers[header.SSRC]
	p.streamsMu.RUnlock()
	if !ok {
		return 0, fmt.Errorf("packet pacer: unknown SSRC %d", header.SSRC)
	}
	if delay := time.Until(p.nextSend); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-p.closed:
			return 0, ErrClosed
		}
	}
	select {
	case <-p.closed:
		return 0, ErrClosed
	default:
	}
	n, err := writer.Write(header, payload, attributes)
	if err != nil {
		return n, err
	}
	spacing := time.Duration(float64(header.MarshalSize()+len(payload)) * 8 / float64(p.bitrate.Load()) * float64(time.Second))
	p.nextSend = time.Now().Add(spacing)
	return n, nil
}

func (p *Pacer) Close() error {
	p.closeOnce.Do(func() { close(p.closed) })
	p.sendMu.Lock()
	p.sendMu.Unlock()
	return nil
}
