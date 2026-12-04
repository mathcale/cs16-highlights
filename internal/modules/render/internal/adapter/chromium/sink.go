package chromium

import (
	"io"
	"sync"
)

// frameSink writes frames to w in index order. The page uploads several frames at once over
// separate connections, so they can arrive out of order.
type frameSink struct {
	mu      sync.Mutex
	w       io.Writer
	next    int
	pending map[int][]byte
	err     error
	onFrame func(done int)
}

func newFrameSink(w io.Writer, onFrame func(done int)) *frameSink {
	return &frameSink{w: w, pending: map[int][]byte{}, onFrame: onFrame}
}

// Put stores frame i and writes every frame that is now in order. It returns the first write
// error, which sticks.
func (s *frameSink) Put(i int, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	if i < s.next {
		return nil
	}
	s.pending[i] = data
	for {
		d, ok := s.pending[s.next]
		if !ok {
			return nil
		}
		delete(s.pending, s.next)
		if _, err := s.w.Write(d); err != nil {
			s.err = err
			return err
		}
		s.next++
		if s.onFrame != nil {
			s.onFrame(s.next)
		}
	}
}

// Written is the number of frames written so far.
func (s *frameSink) Written() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.next
}
