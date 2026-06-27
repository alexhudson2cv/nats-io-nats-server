package main

import (
	"fmt"
	"time"

	"github.com/AndreDeleonci6/nats-io-nats-server/server"
)

func main() {
	fmt.Println("Starting verification of IAM policy cache refresh fix...")

	cache := server.NewIAMCache()
	tokenVal := "temp-session-token"
	token := server.Token{
		Value:     tokenVal,
		ExpiresAt: time.Now().Add(1 * time.Second),
	}
	cache.AddToken(token)

	if err := cache.ValidateToken(tokenVal); err != nil {
		panic(fmt.Sprintf("Expected token to be valid initially, got: %v", err))
	}
	fmt.Println("Initial authentication successful.")

	fmt.Println("Waiting for token to expire...")
	time.Sleep(2 * time.Second)

	fmt.Println("Triggering IAM policy cache refresh...")
	cache.Reload()

	err := cache.ValidateToken(tokenVal)
	if err == nil {
		panic("Security vulnerability detected: Expired token accepted after cache refresh!")
	}
	if err != server.ErrAccessDenied {
		panic(fmt.Sprintf("Expected ErrAccessDenied, got: %v", err))
	}

	fmt.Println("Verification successful: Expired token rejected after cache refresh. Fix is active!")
}
