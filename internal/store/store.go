package store

import (
	"errors"
	"fmt"
	"sync"
)


type Store struct {
	mu   sync.RWMutex
	data map[string][]byte
}

var ErrKeyNotFound = errors.New("key not found")

func New() *Store {
	return &Store{
		data: make(map[string][]byte),
	}
}

func (s *Store) Set(k string, v []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
}
func (s *Store) Get(k string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[k]
	return v, ok
}
func (s *Store) Delete(k string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[k]; !ok {
		return false
	}
	delete(s.data, k)
	return true
}
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}
func (s *Store) KeysAndValues() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	arr := []string{}
	for k, v := range s.data {
		s := fmt.Sprintf("SET %s %s", k, v)
		arr = append(arr, s)
	}
	return arr
}