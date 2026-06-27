package server

import (
	"testing"
	"time"
)

func TestIAMCacheExpirationAndRefresh(t *testing.T) {
	cache := NewIAMCache()

	tokenVal := "temp-session-token"
	token := Token{
		Value:     tokenVal,
		ExpiresAt: time.Now().Add(1 * time.Second),
	}
	cache.AddToken(token)

	if err := cache.ValidateToken(tokenVal); err != nil {
		t.Fatalf("Expected token to be valid initially, got: %v", err)
	}

	time.Sleep(2 * time.Second)

	cache.Reload()

	err := cache.ValidateToken(tokenVal)
	if err == nil {
		t.Fatal("Expected token validation to fail after expiration and cache refresh, but it succeeded")
	}
	if err != ErrAccessDenied {
		t.Fatalf("Expected ErrAccessDenied, got: %v", err)
	}
}
