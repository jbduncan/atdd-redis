package atdd_redis

import (
	"log"
	"net"
	"testing"
	"time"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	_, err := conn.Write([]byte("ACK: Hello"))
	if err != nil {
		log.Println("Error writing to connection:", err)
	}
}

func startServer(t *testing.T) net.Listener {
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		t.Fatal(err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go handleConnection(conn)
	}
}

func TestServer(t *testing.T) {
	t.Run("Given a server", func(t *testing.T) {
		t.Run("When it starts", func(t *testing.T) {
			// Start the server here
			go func() {
				listener := startServer(t)
				t.Cleanup(func() { listener.Close() })
			}()
			t.Run("Then it should accept connections", func(t *testing.T) {

				connection, err := net.DialTimeout("tcp", "localhost:6379", 5*time.Second)
				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				t.Cleanup(func() { _ = connection.Close() })
			})
		})
	})
}
