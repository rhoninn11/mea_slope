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
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path"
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

// to spin multiple command

type CmdSpinner struct {
	cmds  []*exec.Cmd
	chans []chan struct{}
}

func (cs *CmdSpinner) windUp(cmd *exec.Cmd, l tools.Logos) {
	done := make(chan struct{})
	tools.ExitOnErr(cmd.Start(), "faild to wind up")
	go func() {
		if err := cmd.Wait(); err != nil {
			code := cmd.ProcessState.ExitCode()
			l.Logf("ERROR: cmd wait, code %d | %s", code, err.Error())
		}
		close(done)
	}()

	cs.chans = append(cs.chans, done)
	cs.cmds = append(cs.cmds, cmd)
}

type Spine = struct {
	ctx   context.Context
	logos tools.Logos
}

func main() {
	var logPath = "_fs/sandbox.log"
	var logos = tools.DualStdoutFile(logPath)
	logos.Logf("we are logging here")

	var srcfs, err = fsx.RandoSpawn("_fs", "sandbox", logos)
	tools.ExitOnErr(err, "no sandbox")
	_ = srcfs

	var dstfs = path.Join("_fs", "dstfs")
	err = os.MkdirAll(dstfs, 0o755)
	tools.ExitOnErr(err, "no dstfs")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var spine = Spine{ctx: ctx, logos: logos}
	var cout io.Writer = os.Stdout

	cmdBld := exec.CommandContext(spine.ctx, "make", "rebuild")
	cmdBld.Stderr = cout
	err = cmdBld.Run()
	tools.ExitOnErr(err, "bins build failed")

	var spinner = CmdSpinner{}

	cmdDst := exec.CommandContext(spine.ctx, "bin/dstcli")
	cmdDst.Stdout = cout
	cmdDst.Stderr = cout
	spinner.windUp(cmdDst, logos)

	time.Sleep(time.Millisecond * 1000)

	cmdSrc := exec.CommandContext(spine.ctx, "bin/srccli", "-size", logPath)
	cmdSrc.Stdout = cout
	cmdSrc.Stderr = cout
	spinner.windUp(cmdSrc, logos)

	time.Sleep(time.Millisecond * 2000)

	cmdSrc1 := exec.CommandContext(spine.ctx, "bin/srccli")
	cmdSrc1.Stdout = cout
	cmdSrc1.Stderr = cout
	spinner.windUp(cmdSrc1, logos)

	time.Sleep(time.Millisecond * 1000)

	cmdSrc2 := exec.CommandContext(spine.ctx, "bin/srccli", "-stop")
	cmdSrc2.Stdout = cout
	cmdSrc2.Stderr = cout
	spinner.windUp(cmdSrc2, logos)

	time.Sleep(time.Millisecond * 1000)

	var fail = false
	for _, cmd := range spinner.cmds {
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

	for _, ch := range spinner.chans {
		<-ch
	}
	logos.Logf("+++ INFO: cmd finished | %v\n", fail)
}
