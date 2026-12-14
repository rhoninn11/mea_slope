// Command antena starts the gosync server.
//
// The antena listens for incoming connections from conn clients
// and mediates access to remote files over an encrypted tunnel.
package main

import (
	"bufio"
	"flag"
	"log"
	"net"
	"time"
)

func main() {
	addr := flag.String("addr", ":7777", "listen address")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("INFO: listen: %v", err)
	}
	log.Printf("INFO: listening on %s", ln.Addr())

	const MAX_TICK = 10
	go func() {
		var ticker = time.NewTicker(time.Second)
		var n int = 0
		for n < MAX_TICK {
			_ = <-ticker.C
			log.Printf("INFO: time ticks %d\n", n)
			n += 1
		}
	}()

	// TODO: accept connections, establish encrypted tunnel, serve file ops.
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("INFO: accept: %v", err)
			continue
		}
		log.Printf("INFO: client connected: %s", conn.RemoteAddr())
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	// Plain-text commands, one per line, e.g. "sync path/to/file".
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		log.Printf("antena: cmd from %s: %q", conn.RemoteAddr(), sc.Text())
		// TODO: handshake and tunnel logic, act on commands.
	}
	log.Printf("antena: client gone: %s", conn.RemoteAddr())
}
