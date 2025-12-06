package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/MohammedAbdulJabbar23/kv-store/internal/server"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/store"
	"github.com/MohammedAbdulJabbar23/kv-store/internal/wal"
)
func main() {
	dataDir := flag.String("data", "./data", "data directory for WAL and snapshots")
	wal,err:= wal.NewWal(*dataDir)
	if err != nil {
		log.Fatalf("failed to open WAL: %v", err)
	}
	defer wal.Close()
	s := &server.Server{
		Store: store.New(),
		Wal: wal,
	}
	err = s.Recover()
	if err != nil {
		fmt.Printf("recover error: %s",err)
	}
	if err := s.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
