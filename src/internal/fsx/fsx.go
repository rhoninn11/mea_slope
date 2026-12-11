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
)

type Spec struct {
	Count int
	Size  int
}

var Specs = []Spec{
	{Count: 4, Size: 16 << 20},  // 16 MB
	{Count: 16, Size: 2 << 20},  // 2 MB
	{Count: 64, Size: 32 << 10}, // 32 KB
	{Count: 256, Size: 4 << 10}, // 4 KB
}

// MaxPerDir is the maximum number of files kept directly in a single
// directory. Larger groups are spread over subdirectories, at most
// MaxDirs of them.
const (
	MaxPerDir = 16
	MaxDirs   = 16
)

// prefixList holds interesting name prefixes.
var prefixList = []string{
	"sigma", "spiulkolot", "essa", "szponty", //
	"stopy", "antylopy", "jenoty", "obserwowaly", //
	"koty", "holo", "tu", "zimia",
}

// Prefixes maps every prefix from prefixList to the counter of names
// already generated from that prefix.
var Prefixes = map[string]int{}

func init() {
	for _, p := range prefixList {
		Prefixes[p] = 0
	}
}

// name returns a unique file name: a random prefix followed by its
// previous counter value, e.g. "quasar_0.bin". The prefix counter is
// then incremented.
func name() string {
	prefix := prefixList[rand.IntN(len(prefixList))]
	prev := Prefixes[prefix]
	Prefixes[prefix] = prev + 1
	return fmt.Sprintf("%s_%d.bin", prefix, prev)
}

// Generate spawns the full Specs tree under root. Each spec gets its own
// named subdirectory; groups larger than MaxPerDir are spread over at
// most MaxDirs numbered subdirectories of at most MaxPerDir files each.
func Generate(root string) error {
	for _, spec := range Specs {
		if err := spawnSpec(root, spec); err != nil {
			return fmt.Errorf("spawn %s: %w", spec.String(), err)
		}
	}
	return nil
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
	perDir := (spec.Count + numDirs - 1) / numDirs

	for i := range spec.Count {
		fileDir := dir
		if numDirs > 1 {
			fileDir = filepath.Join(dir, fmt.Sprintf("%02d", i/perDir))
		}
		if err := os.MkdirAll(fileDir, 0o755); err != nil {
			return err
		}
		if err := writeRandom(filepath.Join(fileDir, name()), spec.Size); err != nil {
			return err
		}
	}
	return nil
}

// writeRandom creates path filled with size bytes of random data,
// written in chunks to keep memory usage bounded.
func writeRandom(path string, size int) error {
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

// String returns a human-readable spec name used as directory name,
// e.g. "4x16MB", "256x4KB".
func (s Spec) String() string {
	return fmt.Sprintf("%dx%s", s.Count, humanSize(s.Size))
}

func humanSize(size int) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%dMB", size>>20)
	case size >= 1<<10:
		return fmt.Sprintf("%dKB", size>>10)
	default:
		return fmt.Sprintf("%dB", size)
	}
}
