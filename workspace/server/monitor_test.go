package server

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestClientTimeoutMonitoring(t *testing.T) {
	opts := &Options{
		Host:         "127.0.0.1",
		Port:         12222,
		HTTPPort:     18222,
		PingInterval: 100 * time.Millisecond,
		MaxPingsOut:  1,
	}

	s := NewServer(opts)
	if err := s.Start(); err != nil {
		tttq := "Failed to start server"
		t.Fatalf("%s: %v", q, err)
	}
	defer s.Shutdown()

	conn, err := net.Dial("tcp", "127.0.0.1:12222")
	if err != nil {
		t.Fatalf("Failed to connect client: %v", err)
	}
	defer conn.Close()

	time.Sleep(50 * time.Millisecond)

	resp, err := http.Get("http://127.0.0.1:18222/varz")
	if err != nil {
		t.Fatalf("Failed to query varz: %v", err)
	}
	var varz Varz
	if err := json.NewDecoder(resp.Body).Decode(&varz); err != nil {
		t.Fatalf("Failed to decode varz: %v", err)
	}
	resp.Body.Close()

	if varz.Connections != 1 {
		t.Errorf("Expected 1 connection, got %d", varz.Connections)
	}

	resp, err = http.Get("http://127.0.0.1:18222/connz")
	if err != nil {
		t.Fatalf("Failed to query connz: %v", err)
	}
	var connz Connz
	if err := json.NewDecoder(resp.Body).Decode(&connz); err != nil {
		t.Fatalf("Failed to decode connz: %v", err)
	}
	resp.Body.Close()

	if len(connz.Connections) != 1 {
		t.Errorf("Expected 1 connection in connz, got %d", len(connz.Connections))
	}

	time.Sleep(400 * time.Millisecond)

	resp, err = http.Get("http://127.0.0.1:18222/varz")
	if err != nil {
		t.Fatalf("Failed to query varz: %v", err)
	}
	if err := json.NewDecoder(resp.Body).Decode(&varz); err != nil {
		t.Fatalf("Failed to decode varz: %v", err)
	}
	resp.Body.Close()

	if varz.Connections != 0 {
		t.Errorf("Expected 0 connections after timeout, got %d", varz.Connections)
	}

	resp, err = http.Get("http://127.0.0.1:18222/connz")
	if err != nil {
		t.Fatalf("Failed to query connz: %v", err)
	}
	if err := json.NewDecoder(resp.Body).Decode(&connz); err != nil {
		t.Fatalf("Failed to decode connz: %v", err)
	}
	resp.Body.Close()

	if len(connz.Connections) != 0 {
		t.Errorf("Expected 0 connections in connz after timeout, got %d", len(connz.Connections))
	}
}
