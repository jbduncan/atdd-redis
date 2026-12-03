package main

import (
	"net"
	"testing"
	"time"
)

func TestServer(t *testing.T) {
	t.Run("Given a server", func(t *testing.T) {
		t.Run("When it starts", func(t *testing.T) {
			t.Run("Then it should accept connections", func(t *testing.T) {
				Run(testLogger(t))

				connection, err := net.DialTimeout("tcp", "localhost:6379", 5*time.Second)

				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				t.Cleanup(func() { _ = connection.Close() })
			})
		})
	})
}
