package main

import (
	"context"
	"net"

	"grzelak.com/gosync/src/internal/comm"
)

func clientLogic(conn net.Conn, doneCh chan struct{}) {
	defer conn.Close()
	// Plain-text commands, one per line, e.g. "sync path/to/file".
	var queue = comm.CommandQueue{
		Ctx:   context.Background(),
		Conn:  conn,
		Logos: logos,
	}

	var looping = true
	var toExit = false

	for looping {
		var op uint32
		if err := queue.ReadOp(&op); err != nil {
			logos.Printf("!!! read err | %s\n", err.Error())
			break
		}
		logos.Printf("INFO: reads %d\n", op)
		if op == comm.OpServStop {
			looping = false
			toExit = true
		}

		if err := queue.WriteOp(comm.Op2); err != nil {
			logos.Printf("!!! write err | %s\n", err.Error())
			break
		}
	}

	logos.Printf("INFO: connection with client finished\n")
	if toExit {
		doneCh <- struct{}{}
	}
}
