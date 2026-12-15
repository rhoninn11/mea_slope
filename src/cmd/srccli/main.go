package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"grzelak.com/gosync/src/internal/tools"
)

var logos *log.Logger

func init() {
	logos = log.New(log.Default().Writer(), "<SRC | ", 0)
}

func main() {
	server := flag.String("server", "localhost:7777", "antena server address")
	flag.Parse()

	conn, err := net.Dial("tcp", *server)
	tools.ExitOnErr(err, fmt.Sprintf("conn dial %s: %v", *server, err))

	defer conn.Close()
	logos.Printf("INFO: conn connected to %s", conn.RemoteAddr())

	// Keep the tunnel open so the session stays observable.
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			logos.Printf("INFO| conn: <- %q", buf[:n])
		}
		if err != nil {
			logos.Printf("INFO: conn: tunnel closed: %v", err)
			return
		}
	}
	// TODO: handshake and tunnel logic.
}
