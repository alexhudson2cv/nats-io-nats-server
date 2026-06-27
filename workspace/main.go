package main

import (
	"fmt"
	"log"
	"nats-server/server"
)

func main() {
	opts := &server.Options{
		Host:         "127.0.0.1",
		Port:         4222,
		HTTPPort:     8222,
		PingInterval: 2,
		MaxPingsOut:  2,
	}
	s := server.NewServer(opts)
	if err := s.Start(); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	fmt.Println("NATS Server started on port 4222, monitoring on port 8222")
	select {}
}
