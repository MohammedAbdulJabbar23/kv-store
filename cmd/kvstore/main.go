package main

import (
	"github.com/MohammedAbdulJabbar23/kv-store/internal/server"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
)

func main() {
	server := &server.Server{
		Store: store.New(),
	}
	server.Start()
}

