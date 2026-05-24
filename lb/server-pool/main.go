package serverpool

import (
	"go-balancer/lb/backend"
	"sync"
)

type ServerPool struct {
	Backends         []*backend.Backend
	BackendsAlive    []*backend.Backend
	BackendDontAlive []*backend.Backend
	Current          int
	Mux              sync.RWMutex
}

func (s *ServerPool) AddBackend(backend *backend.Backend) {
	s.Mux.Lock()
	s.Backends = append(s.Backends, backend)
	s.BackendsAlive = append(s.BackendsAlive, backend)
	s.Mux.Unlock()
}

func (s *ServerPool) AddBackendAlive(backend *backend.Backend) {
	s.Mux.Lock()
	s.BackendsAlive = append(s.BackendsAlive, backend)
	index := filterBack(s.BackendDontAlive, backend)
	s.BackendDontAlive = append(s.BackendDontAlive[:index], s.BackendDontAlive[index+1:]...)
	s.Mux.Unlock()
}

func (s *ServerPool) AddBackendDontAlive(backend *backend.Backend) {
	s.Mux.Lock()
	s.BackendDontAlive = append(s.BackendDontAlive, backend)
	index := filterBack(s.BackendsAlive, backend)
	s.BackendsAlive = append(s.BackendsAlive[:index], s.BackendsAlive[index+1:]...)
	s.Mux.Unlock()
}

func filterBack(list []*backend.Backend, backend *backend.Backend) (index int) {
	for i, back := range list {
		if back.URL.String() == backend.URL.String() {
			index = i
			return
		}
	}

	index = 0
	return
}

func (s *ServerPool) GetNextPeer() *backend.Backend {
	if len(s.BackendsAlive) == 0 {
		return nil
	}

	next := s.nextIndex()
	s.Current = next
	return s.BackendsAlive[next]
}

func (s *ServerPool) nextIndex() int {
	return (s.Current + 1) % len(s.BackendsAlive)
}
