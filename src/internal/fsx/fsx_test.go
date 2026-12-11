package fsx_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/adam-grzelak/gosync/internal/fsx"
)

// namePattern matches generated file names: <prefix>_<counter>.bin.
var namePattern = regexp.MustCompile(`^[a-z]+_\d+\.bin$`)

// TestGenerate spawns fixtures for both roles under ../../_fs and
// verifies the resulting tree.
func TestGenerate(t *testing.T) {
	root := filepath.Join("..", "..", "_fs")

	for _, role := range []string{"client", "server"} {
		t.Run(role, func(t *testing.T) {
			dir := filepath.Join(root, role)
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := fsx.Generate(dir); err != nil {
				t.Fatalf("generate: %v", err)
			}
			verify(t, dir)
		})
	}
}

// verify checks that dir contains exactly one group per fsx.Specs entry
// with correct file count, sizes, names and directory layout.
func verify(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(fsx.Specs) {
		t.Fatalf("got %d groups, want %d", len(entries), len(fsx.Specs))
	}

	for _, spec := range fsx.Specs {
		t.Run(spec.String(), func(t *testing.T) {
			group := filepath.Join(dir, spec.String())

			var (
				files   int
				names   = map[string]bool{}
				perDirs []int // file count per first-level directory
			)

			err := fs.WalkDir(os.DirFS(group), ".", func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					if path != "." {
						perDirs = append(perDirs, 0)
					}
					return nil
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				if info.Size() != int64(spec.Size) {
					t.Errorf("%s: size %d, want %d", path, info.Size(), spec.Size)
				}
				if !namePattern.MatchString(d.Name()) {
					t.Errorf("%s: bad file name", path)
				}
				key := d.Name() + "@" + path
				if names[key] {
					t.Errorf("duplicate file name: %s", path)
				}
				names[key] = true

				files++
				// Attribute the file to its first-level directory.
				if len(perDirs) > 0 {
					perDirs[len(perDirs)-1]++
				} else {
					perDirs = append(perDirs, 1)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}

			if files != spec.Count {
				t.Errorf("got %d files, want %d", files, spec.Count)
			}
			for _, n := range perDirs {
				if n > fsx.MaxPerDir {
					t.Errorf("directory holds %d files, max %d", n, fsx.MaxPerDir)
				}
			}
			if len(perDirs) > fsx.MaxDirs {
				t.Errorf("got %d directories, max %d", len(perDirs), fsx.MaxDirs)
			}
		})
	}
}
