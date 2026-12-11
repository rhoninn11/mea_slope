// Command antena starts the gosync server.
//
// The antena listens for incoming connections from conn clients
// and mediates access to remote files over an encrypted tunnel.
package main

import (
	"flag"
	"log"
	"net"
)

func main() {
	addr := flag.String("addr", ":7777", "listen address")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("antena: listen: %v", err)
	}
	log.Printf("antena: listening on %s", ln.Addr())

	// TODO: accept connections, establish encrypted tunnel, serve file ops.
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("antena: accept: %v", err)
			continue
		}
		log.Printf("antena: client connected: %s", conn.RemoteAddr())
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	// TODO: handshake and tunnel logic.
}
