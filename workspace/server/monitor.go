package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

type Varz struct {
	Connections int `json:"connections"`
}

type Connz struct {
	Connections []ConnInfo `json:"connections"`
}

type ConnInfo struct {
	CID uint64 `json:"cid"`
}

func (s *Server) startMonitoring() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/varz", s.handleVarz)
	mux.HandleFunc("/connz", s.handleConnz)

	addr := fmt.Sprintf("%s:%d", s.opts.Host, s.opts.HTTPPort)
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	go func() {
		s.httpServer.Serve(ln)
	}()

	return nil
}

func (s *Server) handleVarz(w http.ResponseWriter, r *http.Request) {
	varz := &Varz{
		Connections: s.NumClients(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(varz)
}

func (s *Server) handleConnz(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	conns := make([]ConnInfo, 0, len(s.clients))
	for _, c := range s.clients {
		conns = append(conns, ConnInfo{CID: c.cid})
	}
	s.mu.Unlock()

	connz := &Connz{
		Connections: conns,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(connz)
}
