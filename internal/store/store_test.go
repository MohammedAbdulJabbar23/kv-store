package store

import (
	"sync"
	"testing"
)


func TestStore_SetAndGet(t *testing.T) {
	s := New()
	s.Set("key1", []byte("value1"))
	val, ok := s.Get("key1")
	if !ok {
		t.Fatal("expected key1 to exist")
	}
	if string(val) != "value1" {
		t.Errorf("got %s want value1", val)
	}
}

func TestStore_GetNoneexistent(t *testing.T) {
	s := New()
	_, ok := s.Get("doesnotexist")
	if ok {
		t.Error("expected key to not exist")
	}
}

func TestStore_Delete(t *testing.T) {
	s := New()
	
	s.Set("key1", []byte("value1"))
	
	deleted := s.Delete("key1")
	if !deleted {
		t.Error("expected Delete to return true")
	}
	
	_, ok := s.Get("key1")
	if ok {
		t.Error("expected key to be deleted")
	}
}
func TestStore_DeleteNonexistent(t *testing.T) {
	s := New()
	
	deleted := s.Delete("doesnotexist")
	if deleted {
		t.Error("expected Delete to return false for non-existent key")
	}
}

func TestStore_Keys(t *testing.T) {
	s := New()
	
	s.Set("key1", []byte("value1"))
	s.Set("key2", []byte("value2"))
	
	keys := s.Keys()
	
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
}

func TestStore_ConcurrentWrites(t *testing.T) {
	s := New()

	n := 100
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(id int) {
			defer wg.Done()
			key := string(rune('a' + (id %26)))
			val := []byte{byte('A' + (id % 26))}
			s.Set(key, val)
		}(i)
	}
	wg.Wait()
	keys := s.Keys()
	if len(keys) == 0 {
		t.Error("expected keys to be set")
	}
}