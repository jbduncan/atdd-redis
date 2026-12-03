package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"
)

func Run(logger *slog.Logger) {
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		logError(logger, err)
		return
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				logError(logger, err)
				continue
			}

			/* go handleConnection(conn) */
			handleConnection(conn)
		}
	}()
}

func logError(logger *slog.Logger, err error) {
	logger.Error(fmt.Sprintf("(error) %s", err))
}

func handleConnection(conn net.Conn) {
	defer func(conn net.Conn) {
		_ = conn.Close()
	}(conn)
	_, err := conn.Write([]byte("ACK: Hello\r\n"))
	if err != nil {
		log.Println("Error writing to connection:", err)
	}
}
