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
	logos = log.New(log.Default().Writer(), tools.Red.Paint("SRC> | "), 0)
}

func defReq(q comm.CommandQueue) error {
	if err := q.WriteOp(comm.Op1); err != nil {
		return fmt.Errorf("op write fail | %w", err)
	}

	var op uint32
	if err := q.ReadOp(&op); err != nil {
		return fmt.Errorf("op read fail | %w", err)
	}
	q.Logos.Printf("INFO: op: %d\n", op)
	return nil
}

func szRqg(q comm.CommandQueue, path string) error {
	if err := q.WriteOp(comm.OpSize); err != nil {
		return fmt.Errorf("op write fail | %w", err)
	}
	if err := q.WriteString(path); err != nil {
		return fmt.Errorf("data write fail | %w", err)
	}
	var op uint32
	if err := q.ReadOp(&op); err != nil {
		return fmt.Errorf("op read fail | %w", err)
	}
	if op != comm.OpSizeRet {
		return fmt.Errorf("bad op")
	}
	var text string
	if err := q.ReadString(&text); err != nil {
		return fmt.Errorf("resp read fail | %w", err)
	}
	q.Logos.Printf("INFO: %s\n", text)
	q.Logos.Printf("INFO: finish\n")
	return nil
}

func main() {
	server := flag.String("server", "localhost:7777", "dstfs address")
	stop := flag.Bool("stop", false, "stops server")
	sizePath := flag.String("size", "", "asks server for the size of the given file path")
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

	if *sizePath != "" {
		err = szRqg(queue, *sizePath)
		tools.ExitOnErr(err, "size request failed")
	} else {
		err = defReq(queue)
		tools.ExitOnErr(err, "default request failed")
	}

	if *stop {
		if err := queue.WriteOp(comm.OpServStop); err != nil {
			logos.Printf("!!! write err | %s\n", err.Error())
			return
		}
	}

	logos.Printf("INFO: client finished\n")
}
