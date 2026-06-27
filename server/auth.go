package server

import (
	"errors"
	"sync"
	"time"
)

var ErrAccessDenied = errors.New("access denied: token expired or invalid")

type Token struct {
	Value     string
	ExpiresAt time.Time
}

type IAMCache struct {
	mu     sync.RWMutex
	tokens map[string]Token
}

func NewIAMCache() *IAMCache {
	return &IAMCache{
		tokens: make(map[string]Token),
	}
}

func (c *IAMCache) AddToken(token Token) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tokens[token.Value] = token
}

func (c *IAMCache) ValidateToken(tokenVal string) error {
	c.mu.RLock()
	token, exists := c.tokens[tokenVal]
	c.mu.RUnlock()

	if !exists {
		return ErrAccessDenied
	}

	if time.Now().After(token.ExpiresAt) {
		c.mu.Lock()
		delete(c.tokens, tokenVal)
		c.mu.Unlock()
		return ErrAccessDenied
	}

	return nil
}

func (c *IAMCache) Reload() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for val, token := range c.tokens {
		if now.After(token.ExpiresAt) {
			delete(c.tokens, val)
		}
	}
}
