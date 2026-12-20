// Package fsx generates synthetic filesystem trees used as test fixtures
// for gosync: .bin files filled with random data, laid out according to
// fixed specs (varying file count and size).
package fsx

import (
	cryptorand "crypto/rand"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"

	"grzelak.com/gosync/src/internal/tools"
)

//
// 	Fullfile:
//		AI_RW: spawned and modified along
//

type Spec struct {
	Count int
	Size  int
}

func (s Spec) String() string {
	return fmt.Sprintf("%dx%s", s.Count, tools.HumanSize(s.Size))
}

var Specs = []Spec{
	{Count: 4, Size: 16 << 20},  // 16 MB
	{Count: 16, Size: 2 << 20},  // 2 MB
	{Count: 64, Size: 32 << 10}, // 32 KB
	{Count: 256, Size: 4 << 10}, // 4 KB
}

const (
	MaxPerDir = 16
	MaxDirs   = 16
)

var PrefixN int
var PrefixCount = map[string]int{}
var PrefixS = []string{
	"sigma", "spiulkolot", "essa", "szponty", //
	"stopy", "antylopy", "jenoty", "obserwowaly", //
	"koty", "holo", "tu", "zimia",
}

func init() {
	PrefixN = len(PrefixS)
	for _, p := range PrefixS {
		PrefixCount[p] = 0
	}
}

func spawnSpec(root string, spec Spec) error {
	dir := filepath.Join(root, spec.String())

	numDirs := 1
	if spec.Count > MaxPerDir {
		numDirs = (spec.Count + MaxPerDir - 1) / MaxPerDir
		if numDirs > MaxDirs {
			return fmt.Errorf("spec %s needs %d dirs, max %d", spec, numDirs, MaxDirs)
		}
	}
	var nameFn = func() string {
		var idx = rand.IntN(PrefixN)
		key := PrefixS[idx]
		prev := PrefixCount[key]
		PrefixCount[key] = prev + 1
		return fmt.Sprintf("%s_%d.bin", key, prev)
	}

	perDir := (spec.Count + numDirs - 1) / numDirs
	for i := range spec.Count {
		fileDir := dir
		if numDirs > 1 {
			fileDir = filepath.Join(dir, fmt.Sprintf("%02d", i/perDir))
		}
		if err := os.MkdirAll(fileDir, 0o755); err != nil {
			return err
		}
		var newPath = filepath.Join(fileDir, nameFn())
		if err := randomContent(newPath, spec.Size); err != nil {
			return err
		}
	}

	return nil
}

// writes random random data to file
func randomContent(path string, size int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 32<<10)
	for written := 0; written < size; {
		n := min(len(buf), size-written)
		if _, err := cryptorand.Read(buf[:n]); err != nil {
			return err
		}
		if _, err := f.Write(buf[:n]); err != nil {
			return err
		}
		written += n
	}
	return f.Close()
}

// ---- fs spawn zone ---
func RandoSpawn(root string, leaf string, l tools.Logos) (string, error) {
	var dir = filepath.Join(root, leaf)
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	for _, spec := range Specs {
		if err := spawnSpec(dir, spec); err != nil {
			return "", fmt.Errorf("spawn %s: %w", spec.String(), err)
		}
		l.Logf("+++ spawned %s\n", spec.String())
	}
	return dir, nil
}
