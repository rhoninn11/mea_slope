package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"grzelak.com/gosync/src/internal/comm"
	"grzelak.com/gosync/src/internal/tools"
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
		switch op {
		case comm.OpServStop:
			looping = false
			toExit = true
			if err := queue.WriteOp(comm.Op2); err != nil {
				logos.Printf("!!! write err | %s\n", err.Error())
				break
			}
		case comm.OpSize:
			var path string
			err := func() error {
				if err := queue.ReadString(&path); err != nil {
					return fmt.Errorf("size | data in fail | %w\n", err)
				}
				var text string
				if stat, err := os.Stat(path); err != nil {
					text = "!!! Nie ma takiego pliku"
				} else {
					text = fmt.Sprintf("+++ Rozmiar pliku: %s", tools.HumanSize2(stat.Size()))
				}
				if err := queue.WriteOp(comm.OpSizeRet); err != nil {
					return fmt.Errorf("size | ret op fail | %w\n", err)
				}
				if err := queue.WriteString(text); err != nil {
					return fmt.Errorf("size | ret data fail | %w\n", err)
				}
				return nil
			}()
			tools.ExitOnErr(err, "OpSize failed")
			break
		default:
			if err := queue.WriteOp(comm.Op2); err != nil {
				logos.Printf("!!! write err | %s\n", err.Error())
				break
			}
		}
	}

	logos.Printf("INFO: connection with client finished\n")
	if toExit {
		doneCh <- struct{}{}
	}
}
