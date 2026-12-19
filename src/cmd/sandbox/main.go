// Command sandbox orchestrates a local gosync session:
//
//  1. spawns the fixture filesystem (_fs/sandbox),
//  2. starts the antena server as a subprocess,
//  3. starts the conn client as a subprocess,
//
// stdout/stderr of both children is streamed into the sandbox log so the
// whole execution can be observed. Once the server reports the client has
// connected (they are "paired"), a generator goroutine emits a plain-text
// command (e.g. "sync path/to/file") every second and sends it to the
// server over a fresh TCP connection.
//
// Run it from the repository root (make sandbox) so the child `go run`
// paths resolve.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"grzelak.com/gosync/src/internal/fsx"
	"grzelak.com/gosync/src/internal/tools"
)

const (
	serverAddr   = "localhost:7777"
	fsRoot       = "_fs/sandbox"
	syncInterval = time.Second
	pairTimeout  = 30 * time.Second
)

type SpineIntem = struct {
	ctx   context.Context
	logos tools.Logos
}

func windUp(cmd *exec.Cmd, l tools.Logos) chan struct{} {
	done := make(chan struct{})
	tools.ExitOnErr(cmd.Start(), "faild to wind up")
	go func() {
		if err := cmd.Wait(); err != nil {
			code := cmd.ProcessState.ExitCode()
			l.Logf("ERROR: cmd wait, code %d | %s", code, err.Error())
		}
		close(done)
	}()
	return done
}

type WindUper struct {
	cmds  []*exec.Cmd
	chans []chan struct{}
}

func (wu *WindUper) windUp(cmd *exec.Cmd, l tools.Logos) {
	wu.chans = append(wu.chans, windUp(cmd, l))
	wu.cmds = append(wu.cmds, cmd)
}

func main() {
	var logos = tools.DualStdoutFile("_fs/sandbox.log")
	logos.Logf("we are logging here")

	err := fsx.RandoSpawn("_fs", "sandbox", logos)
	tools.ExitOnErr(err, "sandbox spawn failed")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var wUpper = WindUper{}
	var spine = SpineIntem{ctx: ctx, logos: logos}
	cmdBld := exec.CommandContext(spine.ctx, "make", "rebuild")
	cmdBld.Stderr = os.Stdout
	err = cmdBld.Run()
	tools.ExitOnErr(err, "bins build failed")

	cmdDst := exec.CommandContext(spine.ctx, "bin/dstcli")
	cmdDst.Stdout = os.Stdout
	cmdDst.Stderr = os.Stdout
	wUpper.windUp(cmdDst, logos)

	time.Sleep(time.Millisecond * 1000)

	cmdSrc := exec.CommandContext(spine.ctx, "bin/srccli")
	cmdSrc.Stdout = os.Stdout
	cmdSrc.Stderr = os.Stdout
	wUpper.windUp(cmdSrc, logos)

	time.Sleep(time.Millisecond * 2000)

	cmdSrc1 := exec.CommandContext(spine.ctx, "bin/srccli")
	cmdSrc1.Stdout = os.Stdout
	cmdSrc1.Stderr = os.Stdout
	wUpper.windUp(cmdSrc1, logos)

	time.Sleep(time.Millisecond * 2000)

	var fail = false
	for _, cmd := range wUpper.cmds {
		code := cmd.ProcessState.ExitCode()
		if code >= 0 {
			logos.Logf("+++ INFO: process already exited with %d\n", code)
			continue
		}

		if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
			logos.Logf("!!! ERROR: failed to send SIGINT\n")
			fail = true
		} else {
			fmt.Printf("+++ signal send\n")
		}
	}

	for _, ch := range wUpper.chans {
		<-ch
	}
	logos.Logf("+++ INFO: cmd finished | %v\n", fail)
}
