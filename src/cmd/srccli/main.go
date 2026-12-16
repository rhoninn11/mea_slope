package main

import (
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

func main() {
	server := flag.String("server", "localhost:7777", "antena server address")
	flag.Parse()

	conn, err := net.Dial("tcp", *server)
	tools.ExitOnErr(err, fmt.Sprintf("conn dial %s: %v", *server, err))
	defer conn.Close()

	logos.Printf("INFO: conn connected to %s", conn.RemoteAddr())

	const baked1 uint32 = 6464
	const baked2 uint32 = 8181
	var lb [4]byte

	var n uint32 = baked1
	binary.BigEndian.PutUint32(lb[:], n)
	_, err = conn.Write(lb[:])
	if err != nil {
		logos.Printf("!!! write err | %s\n", err.Error())
		return
	}
	logos.Printf("INFO: writes %d\n", n)

	_, err = io.ReadFull(conn, lb[:])
	if err != nil {
		logos.Printf("!!! read err | %s\n", err.Error())
		return
	}

	n = binary.BigEndian.Uint32(lb[:])
	logos.Printf("INFO: reads %d\n", n)

	n = baked2
	binary.BigEndian.PutUint32(lb[:], n)
	_, err = conn.Write(lb[:])
	if err != nil {
		logos.Printf("!!! write err | %s\n", err.Error())
		return
	}
	logos.Printf("INFO: writes %d\n", n)

	logos.Printf("INFO: finish\n")
}
