package atdd_redis

import (
	"context"
	"testing"
	"github.com/valkey-io/valkey-go"
)

// import (
//   "context"
//   "github.com/valkey-io/valkey-go"
// )

// func main() {
//   client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
//   if err != nil {
//     panic(err)
//   }
//   defer client.Close()

//   ctx := context.Background()
//   // SET key val NX
//   err = client.Do(ctx, client.B().Set().Key("key").Value("val").Nx().Build()).Error()
//   // HGETALL hm
//   hm, err := client.Do(ctx, client.B().Hgetall().Key("hm").Build()).AsStrMap()
// }

func TestRedis(t *testing.T) {
	t.Run("Given a Redis server", func(t *testing.T) {
		t.Run("When sending a PING", func(t *testing.T) {
			t.Run("Then it returns PONG and closes the connection", func(t *testing.T) {

				client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				t.Cleanup(func() { client.Close() })

				ctx := context.Background()
				// SET key val NX
				err = client.Do(ctx, client.B().Ping().Build()).Error()
				// HGETALL hm

				// conn, err := net.DialTimeout("tcp", "localhost:6379", 5*time.Second)
				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				// t.Cleanup(func() { _ = conn.Close() })

				// rawBytes, err := io.ReadAll(conn)
				// if err != nil {
				// 	t.Fatalf("Unexpected error: %v", err)
				// }

				// result := string(rawBytes)
				// if got, want := result, "HELLO"; got != want {
				// 	t.Fatalf("Redis returned with %q but we wanted %q", got, want)
				// }
			})
		})
	})
}
