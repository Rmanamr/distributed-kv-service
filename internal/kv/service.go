package kv

import (
	"context"
	"sync"

	kvpb "github.com/Rmanamr/distributed-kv-service/proto"
)

type Service struct {
	kvpb.UnimplementedKeyValueServiceServer

	mu    sync.RWMutex
	store map[string][]byte

	watchMu  sync.Mutex
	watchers map[int]chan *kvpb.WatchResponse
	nextID   int
}

func NewService() *Service {
	return &Service{
		store:    make(map[string][]byte),
		watchers: make(map[int]chan *kvpb.WatchResponse),
	}
}

// ---------- Put ----------
func (s *Service) Put(
	ctx context.Context,
	req *kvpb.PutRequest,
) (*kvpb.PutResponse, error) {

	s.mu.Lock()
	s.store[req.Key] = req.Value
	s.mu.Unlock()

	// broadcast to watchers
	s.watchMu.Lock()
	for _, ch := range s.watchers {
		select {
		case ch <- &kvpb.WatchResponse{
			Key:   req.Key,
			Value: req.Value,
		}:
		default:
			// watcher is slow, drop event
		}
	}
	s.watchMu.Unlock()

	return &kvpb.PutResponse{}, nil
}

// ---------- Get ----------
func (s *Service) Get(
	ctx context.Context,
	req *kvpb.GetRequest,
) (*kvpb.GetResponse, error) {

	s.mu.RLock()
	value, ok := s.store[req.Key]
	s.mu.RUnlock()

	if !ok {
		return &kvpb.GetResponse{}, nil
	}

	return &kvpb.GetResponse{
		Value: value,
	}, nil
}

// ---------- Watch (Server Streaming) ----------
func (s *Service) Watch(
	req *kvpb.WatchRequest,
	stream kvpb.KeyValueService_WatchServer,
) error {

	ch := make(chan *kvpb.WatchResponse, 16)

	s.watchMu.Lock()
	id := s.nextID
	s.nextID++
	s.watchers[id] = ch
	s.watchMu.Unlock()

	// cleanup when client disconnects
	defer func() {
		s.watchMu.Lock()
		delete(s.watchers, id)
		close(ch)
		s.watchMu.Unlock()
	}()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case event := <-ch:
			if err := stream.Send(event); err != nil {
				return err
			}
		}
	}
}
