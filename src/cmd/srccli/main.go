package main

import (
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net"

	"grzelak.com/gosync/src/internal/tools"
)

var logos *log.Logger

func init() {
	logos = log.New(log.Default().Writer(), "SRC> | ", 0)
}

type CommandQueue struct {
	ctx  context.Context
	conn net.Conn
	slot [4]byte
}

const verbose = true

func (cq *CommandQueue) writeN(n uint32) error {
	var buf []byte = cq.slot[:]
	binary.BigEndian.PutUint32(buf, n)
	_, err := cq.conn.Write(buf)
	if err != nil {
		return fmt.Errorf("!!! failed to write N | %w\n", err)
	}
	if verbose {
		logos.Printf("INFO: writes %d\n", n)
	}
	return nil
}
func (cq *CommandQueue) readN(n *uint32) error {
	var buf []byte = cq.slot[:]
	_, err := io.ReadFull(cq.conn, buf)
	if err != nil {
		return fmt.Errorf("!!! failed to read N | %w\n", err)
	}

	*n = binary.BigEndian.Uint32(buf)
	if verbose {
		logos.Printf("INFO: reads %d\n", n)
	}
	return nil
}

func main() {
	server := flag.String("server", "localhost:7777", "antena server address")
	flag.Parse()

	conn, err := net.Dial("tcp", *server)
	tools.ExitOnErr(err, fmt.Sprintf("conn dial %s: %v", *server, err))
	defer conn.Close()

	logos.Printf("INFO: conn connected to %s", conn.RemoteAddr())

	var ctx = context.Background()
	var queue = CommandQueue{
		ctx:  ctx,
		conn: conn,
	}
	const baked1 uint32 = 6464
	const baked2 uint32 = 8181

	var n uint32
	if err := queue.writeN(baked1); err != nil {
		logos.Printf("!!! write err | %s\n", err.Error())
		return
	}

	if err := queue.readN(&n); err != nil {
		logos.Printf("!!! read err | %s\n", err.Error())
		return
	}
	logos.Printf("INFO: n: %d\n", n)

	if err := queue.writeN(baked2); err != nil {
		logos.Printf("!!! write err | %s\n", err.Error())
		return
	}

	logos.Printf("INFO: finish\n")
}
