package main

import (
	"encoding/binary"
	"io"
	"net"
)

func clientLogic(conn net.Conn, doneCh chan struct{}) {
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
