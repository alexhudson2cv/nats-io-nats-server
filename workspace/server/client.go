package server

import (
	"net"
	"sync"
	"time"
)

type client struct {
	mu               sync.Mutex
	cid              uint64
	srv              *Server
	nc               net.Conn
	pingTimer        *time.Timer
	pingsOutstanding int
	closed           bool
	done             chan struct{}
}

func (c *client) run() {
	c.mu.Lock()
	c.setPingTimer()
	c.mu.Unlock()

	buf := make([]byte, 1024)
	for {
		n, err := c.nc.Read(buf)
		if err != nil {
			c.closeConnection()
			return
		}
		if n > 0 {
			c.mu.Lock()
			c.pingsOutstanding = 0
			c.setPingTimer()
			c.mu.Unlock()
		}
	}
}

func (c *client) setPingTimer() {
	if c.pingTimer != nil {
		c.pingTimer.Stop()
	}
	c.pingTimer = time.AfterFunc(c.srv.opts.PingInterval, func() {
		c.processPingTimer()
	})
}

func (c *client) processPingTimer() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.pingsOutstanding++
	if c.pingsOutstanding > c.srv.opts.MaxPingsOut {
		c.mu.Unlock()
		c.closeConnection()
		return
	}

	if c.srv.opts.WriteDeadline > 0 {
		c.nc.SetWriteDeadline(time.Now().Add(c.srv.opts.WriteDeadline))
	}

	_, err := c.nc.Write([]byte("PING\n"))
	if err != nil {
		c.mu.Unlock()
		c.closeConnection()
		return
	}

	if c.srv.opts.WriteDeadline > 0 {
		c.nc.SetWriteDeadline(time.Time{})
	}

	c.setPingTimer()
	c.mu.Unlock()
}

func (c *client) closeConnection() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	if c.pingTimer != nil {
		c.pingTimer.Stop()
	}
	c.nc.Close()
	c.mu.Unlock()

	c.srv.removeClient(c)
}
