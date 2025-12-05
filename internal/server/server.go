package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
)

type Server struct {
	Store    *store.Store
	listener net.Listener
}

func (s *Server) Start(addr string) error {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	s.listener = ln
	log.Printf("listening on %s", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error %v", err)
			continue
		}
		go s.handleConnection(conn)
	}
}
func (kv *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				log.Println("client disconnected")
			} else {
				log.Println("read error:", err)
			}
			return
		}

		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		response := kv.handleCommand(msg)
		conn.Write([]byte(response + "\n"))
	}
}

func (kv *Server) handleCommand(msg string) string {
	msgParts := strings.SplitN(msg, " ", 3)
	if len(msgParts) == 0 {
		return "ERR empty command"
	}
	cmd := strings.ToUpper(msgParts[0])
	switch cmd {
	case "GET":
		if len(msgParts) < 2 {
			return "ERR usage: GET <key>"
		}
		val, ok := kv.Store.Get(msgParts[1])
		if !ok {
			return "NIL"
		}
		return string(val)
	case "SET":
		if len(msgParts) < 3 {
			return "ERR usage: SET <key> <value>"
		}
		kv.Store.Set(msgParts[1], []byte(msgParts[2]))
		return "OK"
	case "DEL":
		if len(msgParts) < 2 {
			return "ERR usage: DEL <key>"
		}
		if kv.Store.Delete(msgParts[1]) {
			return "OK"
		}
		return "NIL"
	case "KEYS":
		keys := kv.Store.Keys()
		if len(keys) == 0 {
			return "NIL"
		}
		return strings.Join(keys, " ")

	case "PING":
		return "PONG"

	default:
		return "ERR unknown command: " + cmd
	}
}
