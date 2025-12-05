package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
)


type Server struct {
	Store *store.Store
}
func (s *Server) Start() {
    ln, _ := net.Listen("tcp", ":8080")
    for {
        conn, _ := ln.Accept()
        go s.handleConnection(conn)
    }
}
func (kv *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	connbuf := bufio.NewReader(conn)
	for {
		msg, err := connbuf.ReadString('\n')
		response := kv.handleMessage(strings.TrimRight(msg, "\r\n"))
		if len(response) > 1 {
			conn.Write(response)
		}
		if err != nil {
			if err == io.EOF {
				fmt.Println("client disconnected")
			} else {
				fmt.Println("read error:", err)
			}
			break
		}
		fmt.Print(msg)
	}
}

func (kv *Server) handleMessage(msg string) []byte {
	command := strings.Split(msg, " ")
	switch command[0] {
	case "GET":
		return kv.Store.Get(command[1])
	case "SET":
		kv.Store.Set(command[1], []byte(command[2] + "\n"))
	}
	return []byte{}
}