package main

import (
	"log"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/server"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
)

func main() {
	s := &server.Server{
		Store: store.New(),
	}

	if err := s.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
