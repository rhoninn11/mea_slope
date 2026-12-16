// main files
package main

import (
	"encoding/binary"
	"flag"
	"io"
	"log"
	"net"
	"time"
)

var logos *log.Logger

func init() {
	logos = log.New(log.Default().Writer(), ">DST | ", 0)
}

func main() {
	addr := flag.String("addr", ":7777", "listen address")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("INFO: listen: %v", err)
	}

	logos.Printf("INFO: listening on %s", ln.Addr())

	const MAX_TICK = 10
	go func() {
		var ticker = time.NewTicker(time.Second)
		var n int = 0
		for n < MAX_TICK {
			_ = <-ticker.C
			logos.Printf("INFO: time ticks %d\n", n)
			n += 1
		}
	}()

	var doneCh = make(chan struct{})
	var acceptCh = make(chan net.Conn, 2)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				logos.Printf("ERR: on accept | %s", err.Error())
				return
			}
			acceptCh <- conn
		}
	}()

	var letClients = true

looping:
	for {
		select {
		case conn := <-acceptCh:
			if letClients {
				go handle(conn, doneCh)
			}
		case <-doneCh:
			if err := ln.Close(); err != nil {
				logos.Printf("ERR: on accept | %s", err.Error())
				return
			}
			break looping
		}
	}
	logos.Printf("INFO: server finished\n")
}

func handle(conn net.Conn, doneCh chan struct{}) {
	defer conn.Close()
	// Plain-text commands, one per line, e.g. "sync path/to/file".

	const baked1 uint32 = 6464
	const baked2 uint32 = 8181
	const baked3 uint32 = 1313

	var looping = true
	var lb [4]byte
	var n uint32
	var toExit = false

	for looping {
		_, err := io.ReadFull(conn, lb[:])
		if err != nil {
			logos.Printf("ERR: read err | %s\n", err)
			break
		}
		n = binary.BigEndian.Uint32(lb[:])
		logos.Printf("INFO: reads %d\n", n)
		if n == baked2 {
			toExit = true
			break
		}

		n = baked3
		binary.BigEndian.PutUint32(lb[:], n)
		_, err = conn.Write(lb[:])
		if err != nil {
			logos.Printf("ERR: read err | %s\n", err)
			break
		}
		logos.Printf("INFO: writes %d\n", n)
	}

	logos.Printf("INFO: connection with client finished\n")
	if toExit {
		doneCh <- struct{}{}
	}
}
