package wal

import (
	"os"
	"testing"
)

func TestWAL_AppendAndReplay(t *testing.T) {
	tmpfile := "/tmp/test_wal_append.log"
	defer os.Remove(tmpfile)
	
	w, err := NewWal(tmpfile)
	if err != nil {
		t.Fatalf("failed to create WAL: %v", err)
	}
	
	entries := []string{
		"SET key1 value1",
		"SET key2 value2",
		"DEL key1",
	}
	
	for _, entry := range entries {
		err := w.Append(entry)
		if err != nil {
			t.Fatalf("failed to append: %v", err)
		}
	}
	
	w.Close()
	
	w2, err := NewWal(tmpfile)
	if err != nil {
		t.Fatalf("failed to reopen WAL: %v", err)
	}
	defer w2.Close()
	
	var replayed []string
	err = w2.Replay(func(line string) {
		replayed = append(replayed, line)
	})
	
	if err != nil {
		t.Fatalf("replay failed: %v", err)
	}
	
	if len(replayed) != len(entries) {
		t.Fatalf("expected %d entries, got %d", len(entries), len(replayed))
	}
	
	for i, entry := range entries {
		if replayed[i] != entry {
			t.Errorf("entry %d: got %s, want %s", i, replayed[i], entry)
		}
	}
}

func TestWAL_Empty(t *testing.T) {
	tmpfile := "/tmp/test_wal_empty.log"
	defer os.Remove(tmpfile)
	
	w, err := NewWal(tmpfile)
	if err != nil {
		t.Fatalf("failed to create WAL: %v", err)
	}
	defer w.Close()
	
	count := 0
	err = w.Replay(func(line string) {
		count++
	})
	
	if err != nil {
		t.Fatalf("replay failed: %v", err)
	}
	
	if count != 0 {
		t.Errorf("expected 0 entries, got %d", count)
	}
}

func TestWAL_MultipleAppends(t *testing.T) {
	tmpfile := "/tmp/test_wal_multi.log"
	defer os.Remove(tmpfile)
	
	w, err := NewWal(tmpfile)
	if err != nil {
		t.Fatalf("failed to create WAL: %v", err)
	}
	
	n := 100
	for i := 0; i < n; i++ {
		err := w.Append("SET key value")
		if err != nil {
			t.Fatalf("append %d failed: %v", i, err)
		}
	}
	
	w.Close()
	
	w2, err := NewWal(tmpfile)
	if err != nil {
		t.Fatalf("failed to reopen: %v", err)
	}
	defer w2.Close()
	
	count := 0
	w2.Replay(func(line string) {
		count++
	})
	
	if count != n {
		t.Errorf("expected %d entries, got %d", n, count)
	}
}