package video

import (
	"errors"
	"os"
	"sync"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4/pkg/media/ivfwriter"
)

type Recorder struct {
	mu     sync.Mutex
	writer *ivfwriter.IVFWriter
	err    error
}

func NewRecorder(path string, width, height uint16) (*Recorder, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	writer, err := ivfwriter.NewWith(file,
		ivfwriter.WithWidthAndHeight(width, height),
		ivfwriter.WithFrameRate(1, 90000), ivfwriter.WithDirectPTS(),
	)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &Recorder{writer: writer}, nil
}

func (r *Recorder) WriteRTP(packet *rtp.Packet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.writer == nil {
		return r.err
	}
	if r.err == nil {
		r.err = r.writer.WriteRTP(packet)
	}
	return r.err
}

func (r *Recorder) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.writer == nil {
		return r.err
	}
	r.err = errors.Join(r.err, r.writer.Close())
	r.writer = nil
	return r.err
}
