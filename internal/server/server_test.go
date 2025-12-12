package server

import (
	"strings"
	"testing"

	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
)

func TestServer_Ping(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	response := s.HandleCommand("PING", false)
	
	if response != "PONG" {
		t.Errorf("got %s, want PONG", response)
	}
}

func TestServer_SetGet(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	response := s.HandleCommand("SET mykey myvalue", false)
	if response != "OK" {
		t.Errorf("SET failed: %s", response)
	}
	
	response = s.HandleCommand("GET mykey", false)
	if response != "myvalue" {
		t.Errorf("got %s, want myvalue", response)
	}
}

func TestServer_Del(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	s.HandleCommand("SET key1 value1", false)
	
	response := s.HandleCommand("DEL key1", false)
	if response != "OK" {
		t.Errorf("DEL failed: %s", response)
	}
	
	response = s.HandleCommand("GET key1", false)
	if response != "NIL" {
		t.Errorf("expected NIL, got %s", response)
	}
}

func TestServer_UnknownCommand(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	response := s.HandleCommand("INVALID", false)
	
	if !strings.HasPrefix(response, "ERR") {
		t.Errorf("expected error, got %s", response)
	}
}

func TestServer_Keys(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	s.HandleCommand("SET key1 value1", false)
	s.HandleCommand("SET key2 value2", false)
	
	response := s.HandleCommand("KEYS", false)
	
	if !strings.Contains(response, "key1") {
		t.Error("expected key1 in response")
	}
	if !strings.Contains(response, "key2") {
		t.Error("expected key2 in response")
	}
}

func TestServer_EmptyCommand(t *testing.T) {
	s := &Server{
		Store: store.New(),
	}
	
	response := s.HandleCommand("", false)
	
	if !strings.HasPrefix(response, "ERR") {
		t.Errorf("expected error for empty command, got %s", response)
	}
}