package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"grzelak.com/gosync/src/internal/comm"
	"grzelak.com/gosync/src/internal/tools"
)

func clientLogic(conn net.Conn, id int, doneCh chan struct{}) {
	defer conn.Close()
	// Plain-text commands, one per line, e.g. "sync path/to/file".
	var queue = comm.CommandQueue{
		Ctx:   context.Background(),
		Conn:  conn,
		Logos: logos,
	}

	// var looping = true
	var toExit = false

looping:
	for {
		var op uint32
		if err := queue.ReadOp(&op); err != nil {
			logos.Printf("!!! read err | %s\n", err.Error())
			break looping
		}
		logos.Printf("INFO: reads %d\n", op)
		switch op {
		case comm.OpServStop:
			toExit = true
			if err := queue.WriteOp(comm.Op2); err != nil {
				logos.Printf("!!! resp on stop failed | %s\n", err.Error())
			}
			break looping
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
			if err != nil {
				fmt.Printf("!!! error in client loop")
				break looping
			}
		default:
			if err := queue.WriteOp(comm.Op2); err != nil {
				logos.Printf("!!! resp for other op failed | %s\n", err.Error())
			}
		}
	}

	logos.Printf("INFO: connection with client %d finished\n", id)
	if toExit {
		doneCh <- struct{}{}
	}
}
