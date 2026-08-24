package rack

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Copy slot_seq (n) along with the shelf label: the occupancy round must
	// travel with the forked copy, otherwise the clone opens on a stale round
	// while the source session keeps incrementing its own counter.
	return &LiveSession{label: s.label, n: s.n}
}
