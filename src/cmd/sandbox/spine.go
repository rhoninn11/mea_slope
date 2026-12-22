package main

import (
	"context"
	"io"
	"io/fs"
	"os/exec"
	"path/filepath"

	"grzelak.com/gosync/src/internal/tools"
)

type Spine struct {
	ctx   context.Context
	logos tools.Logos
	spin  CmdSpinner
	pathA string
	pathB string
}

func (cs *Spine) spinSomeCmd(stream io.Writer, parts []string) {
	cs.logos.Logf("+++ calling argv: %v\n", parts)
	cmdSrc1 := exec.CommandContext(cs.ctx, parts[0], parts[1:]...)
	cmdSrc1.Stdout = stream
	cmdSrc1.Stderr = stream
	cs.spin.windUp(cmdSrc1, cs.logos)
}

func (s *Spine) sampleFile(src string, dst string) {
	var srcRel string
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(src, p)
		if rerr != nil {
			return rerr
		}
		srcRel = rel
		return filepath.SkipAll
	})
	tools.ExitOnErr(err, "no sample file under "+src)
	s.pathA = filepath.Join(src, srcRel)
	s.pathB = filepath.Join(dst, srcRel)
}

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
