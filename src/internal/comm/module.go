package comm

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

const verbose = false

type Operation = uint32

const (
	Op1 Operation = iota + 13
	Op2
	OpServStop
	OpSize
	OpSizeRet
)

type CommandQueue struct {
	Ctx   context.Context
	Conn  net.Conn
	slot  [4]byte
	Logos *log.Logger
}

func (cq *CommandQueue) WriteOp(op uint32) error {
	var buf []byte = cq.slot[:]
	binary.BigEndian.PutUint32(buf, op)
	_, err := cq.Conn.Write(buf)
	if err != nil {
		return fmt.Errorf("!!! failed to write N | %w\n", err)
	}
	if verbose {
		cq.Logos.Printf("INFO: writes %d\n", op)
	}
	return nil
}
func (cq *CommandQueue) ReadOp(op *uint32) error {
	var buf []byte = cq.slot[:]
	_, err := io.ReadFull(cq.Conn, buf)
	if err != nil {
		return fmt.Errorf("!!! failed to read N | %w\n", err)
	}

	*op = binary.BigEndian.Uint32(buf)
	if verbose {
		cq.Logos.Printf("INFO: reads %d\n", *op)
	}
	return nil
}

const Block = 256

func (cq *CommandQueue) WriteString(s string) error {
	var buf [Block]byte
	copy(buf[:], s)
	if _, err := cq.Conn.Write(buf[:]); err != nil {
		return fmt.Errorf("!!! failed to write S | %w\n", err)
	}
	if verbose {
		cq.Logos.Printf("INFO: writes s %q\n", s)
	}
	return nil
}

func (cq *CommandQueue) ReadString(s *string) error {
	var buf [Block]byte
	if _, err := io.ReadFull(cq.Conn, buf[:]); err != nil {
		return fmt.Errorf("!!! failed to read S | %w\n", err)
	}
	end := buf[:]
	if i := bytes.IndexByte(end, 0); i >= 0 {
		end = end[:min(i, Block)]
	}
	*s = string(end)
	if verbose {
		cq.Logos.Printf("INFO: reads s %q\n", *s)
	}
	return nil
}
