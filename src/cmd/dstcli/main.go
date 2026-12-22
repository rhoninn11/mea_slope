// main files
package main

import (
	"flag"
	"log"
	"net"
	"time"

	"grzelak.com/gosync/src/internal/tools"
)

var logos *log.Logger

func init() {
	logos = log.New(log.Default().Writer(), tools.Green.Paint(">DST | "), 0)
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

	var clientId int = 0
looping:
	for {
		select {
		case conn := <-acceptCh:
			if letClients {
				go clientLogic(conn, clientId, doneCh)
				logos.Printf("INFO: new client (%d)", clientId)
				clientId += 1
			}
		case <-doneCh:
			if err := ln.Close(); err != nil {
				logos.Printf("ERR: on close | %s", err.Error())
				return
			}
			break looping
		}
	}
	logos.Printf("INFO: server finished\n")
}
