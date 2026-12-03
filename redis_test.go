package main

import (
	"log/slog"
	"testing"

	"github.com/valkey-io/valkey-go"
)

func TestRedis(t *testing.T) {
	t.Run("Given a Redis server", func(t *testing.T) {
		t.Run("When sending a PING", func(t *testing.T) {
			t.Run("Then it returns PONG and closes the connection", func(t *testing.T) {
				Run(testLogger(t))
				client := valkeyClient(t)

				result, err := ping(t, client)

				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				if result != "PONG" {
					t.Fatalf("got %q, want %q", result, "PONG")
				}
			})
		})
	})
}

func valkeyClient(t *testing.T) valkey.Client {
	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	t.Cleanup(client.Close)
	return client
}

func ping(t *testing.T, client valkey.Client) (string, error) {
	return client.Do(t.Context(), client.B().Ping().Build()).ToString()
}

func testLogger(t *testing.T) *slog.Logger {
	return slog.New(slog.NewTextHandler(&tLogWriter{t: t}, nil))
}

type tLogWriter struct {
	t *testing.T
}

func (w *tLogWriter) Write(p []byte) (n int, err error) {
	w.t.Log(string(p))
	return len(p), nil
}
