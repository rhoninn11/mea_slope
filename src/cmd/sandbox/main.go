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
			l.Logf("ERROR: error on cmd wait | %s", err.Error())
		}
		close(done)
	}()
	return done
}

func main() {
	var logos = tools.DualStdoutFile("_fs/sandbox.log")
	logos.Logf("we are logging here")

	err := fsx.RandoSpawn("_fs", "sandbox", logos)
	tools.ExitOnErr(err, "sandbox spawn failed")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var spine = SpineIntem{ctx: ctx, logos: logos}
	cmdBld := exec.CommandContext(spine.ctx, "make", "rebuild")
	cmdBld.Stderr = os.Stdout
	err = cmdBld.Run()
	tools.ExitOnErr(err, "bins build failed")

	cmdDst := exec.CommandContext(spine.ctx, "bin/dstcli")
	cmdDst.Stdout = os.Stdout
	cmdDst.Stderr = os.Stdout
	finishedDst := windUp(cmdDst, logos)

	time.Sleep(time.Millisecond * 3000)

	cmdSrc := exec.CommandContext(spine.ctx, "bin/srccli")
	cmdSrc.Stdout = os.Stdout
	cmdSrc.Stderr = os.Stdout
	finishedSrc := windUp(cmdSrc, logos)

	time.Sleep(time.Millisecond * 2000)

	var fail = false
	for _, cmd := range []*exec.Cmd{cmdSrc, cmdDst} {
		if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
			logos.Logf("!!! ERROR: failed to send SIGINT\n")
			fail = true
		} else {
			fmt.Printf("+++ signal send\n")
		}
	}

	<-finishedDst
	<-finishedSrc
	logos.Logf("+++ INFO: cmd finished | %v\n", fail)
}
