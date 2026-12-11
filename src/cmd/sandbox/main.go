package main

import (
	"grzelak.com/gosync/src/internal/fsx"
	"grzelak.com/gosync/src/internal/tools"
)

func main() {
	l, err := tools.LFromPath("_fs/sanbox.log")
	tools.ExitOnErr(err, "get logger failed")

	l.Logf("we are logging here")

	err = fsx.RandoSpawn("_fs", "sandbox", l)
	tools.ExitOnErr(err, "sandbox spawn failed")
}
