package video

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/pion/webrtc/v4/pkg/media/ivfreader"
)

type Source struct {
	file      *os.File
	reader    *ivfreader.IVFReader
	width     uint16
	height    uint16
	loop      bool
	directory string
}

func openIVF(path string, loop bool) (*Source, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	reader, header, err := ivfreader.NewWith(file)
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("read converted video: %w", err)
	}
	if header.FourCC != "VP80" || header.NumFrames == 0 {
		_ = file.Close()
		return nil, fmt.Errorf("converted video must contain VP8 frames")
	}
	return &Source{file: file, reader: reader, width: header.Width, height: header.Height, loop: loop}, nil
}

func (s *Source) Size() (uint16, uint16) { return s.width, s.height }

func (s *Source) Next() ([]byte, error) {
	if s.file == nil {
		return nil, os.ErrClosed
	}
	frame, _, err := s.reader.ParseNextFrame()
	if !errors.Is(err, io.EOF) || !s.loop {
		return frame, err
	}
	if err := s.Rewind(); err != nil {
		return nil, err
	}
	frame, _, err = s.reader.ParseNextFrame()
	return frame, err
}

func (s *Source) Rewind() error {
	if s.file == nil {
		return os.ErrClosed
	}
	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	reader, _, err := ivfreader.NewWith(s.file)
	if err == nil {
		s.reader = reader
	}
	return err
}

func (s *Source) Close() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	if s.directory != "" {
		err = errors.Join(err, os.RemoveAll(s.directory))
	}
	return err
}
