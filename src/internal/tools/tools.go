package tools

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"testing"
)

func HumanSize(size int) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%dMB", size>>20)
	case size >= 1<<10:
		return fmt.Sprintf("%dKB", size>>10)
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func HumanSize2(size int64) string {
	switch {
	case size >= 1<<30:
		return fmt.Sprintf("%.1fGB", float64(size)/(1<<30))
	case size >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.1fKB", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func TestEndOnErr(t *testing.T, err error) {
	if err != nil {
		t.Fatal(err)
	}
}

func ExitOnErr(err error, msg string) {
	if err != nil {
		log.Fatalf("%s | %s", msg, err.Error())
	}
}

func SavePath(root string) error {
	marker := filepath.Join(root, ".gitignore")
	got, err := os.ReadFile(marker)
	if err != nil {
		return fmt.Errorf("read %s: %v", marker, err)
	}
	if string(got) != "*" {
		return fmt.Errorf("%s: content %q, want %q", marker, got, "*")
	}
	return nil
}

type Logos interface {
	Logf(format string, args ...any)
}
type Logable struct{ l *log.Logger }

func (a Logable) Logf(f string, args ...any) { a.l.Printf(f, args...) }

func LFromLog(l *log.Logger) Logos { return &Logable{l} }
func LFromPath(toLog string) (Logos, error) {
	iowr, err := os.Create(toLog)
	if err != nil {
		return nil, fmt.Errorf("%s failed to creat | %w", toLog, err)
	}
	return &Logable{log.New(iowr, "", 0)}, nil
}

//

// also fit interface
func DualTestFile(t *testing.T, rootPath string) *DualLogger {
	toLog := path.Join(rootPath, "test.log")
	writable, err := os.Create(toLog)
	TestEndOnErr(t, err)

	return &DualLogger{
		fl: Logable{log.New(writable, "", 0)},
		t:  t,
	}
}
func DualStdoutFile(toLog string) *DualLogger {
	writable, err := os.Create(toLog)
	ExitOnErr(err, "no log file, sorry")

	return &DualLogger{
		fl: Logable{log.New(writable, "", 0)},
		t:  Logable{log.New(os.Stdout, "", 0)},
	}
}

type DualLogger struct {
	fl Logos
	t  Logos
}

func (nb *DualLogger) Logf(fmt string, args ...any) {
	if nb == nil {
		return
	}
	for _, logr := range []Logos{nb.t, nb.fl} {
		if logr != nil {
			logr.Logf(fmt, args...)
		}
	}
}

//
