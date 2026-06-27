package server

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Options struct {
	Host          string
	Port          int
	HTTPPort      int
	PingInterval  time.Duration
	MaxPingsOut   int
	WriteDeadline time.Duration
}

type Server struct {
	mu         sync.Mutex
	opts       *Options
	listener   net.Listener
	httpServer *http.Server
	clients    map[uint64]*client
	nextCID    uint64
	running    int32
	wg         sync.WaitGroup
}

func NewServer(opts *Options) *Server {
	return &Server{
		opts:    opts,
		clients: make(map[uint64]*client),
	}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.opts.Host, s.opts.Port)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = l

	atomic.StoreInt32(&s.running, 1)

	s.wg.Add(1)
	go s.acceptLoop()

	if s.opts.HTTPPort > 0 {
		if err := s.startMonitoring(); err != nil {
			s.Shutdown()
			return err
		}
	}

	return nil
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for atomic.LoadInt32(&s.running) == 1 {
		conn, err := s.listener.Accept()
		if err != nil {
			break
		}
		s.createClient(conn)
	}
}

func (s *Server) createClient(conn net.Conn) *client {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextCID++
	c := &client{
		cid:  s.nextCID,
		srv:  s,
		nc:   conn,
		done: make(chan struct{}),
	}
	s.clients[c.cid] = c
	go c.run()
	return c
}

func (s *Server) removeClient(c *client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, c.cid)
}

func (s *Server) NumClients() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.clients)
}

func (s *Server) Shutdown() {
	if !atomic.CompareAndSwapInt32(&s.running, 1, 0) {
		return
	}
	if s.listener != nil {
		s.listener.Close()
	}
	if s.httpServer != nil {
		s.httpServer.Close()
	}

	s.mu.Lock()
	for _, c := range s.clients {
		c.closeConnection()
	}
	s.mu.Unlock()

	s.wg.Wait()
}
