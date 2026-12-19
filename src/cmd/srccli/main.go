package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"

	"grzelak.com/gosync/src/internal/comm"
	"grzelak.com/gosync/src/internal/tools"
)

var logos *log.Logger

func init() {
	logos = log.New(log.Default().Writer(), "SRC> | ", 0)
}

func main() {
	server := flag.String("server", "localhost:7777", "antena server address")
	stop := flag.Bool("stop", false, "stops server")
	flag.Parse()

	conn, err := net.Dial("tcp", *server)
	tools.ExitOnErr(err, fmt.Sprintf("conn dial %s: %v", *server, err))
	defer conn.Close()

	logos.Printf("INFO: conn connected to %s", conn.RemoteAddr())

	var queue = comm.CommandQueue{
		Ctx:   context.Background(),
		Conn:  conn,
		Logos: logos,
	}

	if err := queue.WriteOp(comm.Op1); err != nil {
		logos.Printf("!!! write err | %s\n", err.Error())
		return
	}

	var n uint32
	if err := queue.ReadOp(&n); err != nil {
		logos.Printf("!!! read err | %s\n", err.Error())
		return
	}
	logos.Printf("INFO: n: %d\n", n)

	if *stop {
		if err := queue.WriteOp(comm.OpServStop); err != nil {
			logos.Printf("!!! write err | %s\n", err.Error())
			return
		}
	}

	logos.Printf("INFO: finish\n")
}
