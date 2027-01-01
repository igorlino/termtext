package main

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/igorlino/termtext"
)

var update = flag.Bool("update", false, "write docs/assets/banner.ansi")

// The terminal in the banner of the README is the output of this program.
// After a change here, follow the first lines of scripts/banner.py.
func TestBannerShowsTheRealOutput(t *testing.T) {
	assets := filepath.Join("..", "..", "docs", "assets")
	var got bytes.Buffer
	got.WriteString("$ go run ./examples/untracked\n")
	list(&got, termtext.NewStyle(true), files)

	if *update {
		if err := os.WriteFile(filepath.Join(assets, "banner.ansi"), got.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	transcript := read(t, filepath.Join(assets, "banner.ansi"))
	if got.String() != transcript {
		t.Errorf("docs/assets/banner.ansi is not the output of this program:\n got %q\nwant %q", transcript, got.String())
	}
	mark := fmt.Sprintf("banner.ansi sha256:%x", sha256.Sum256([]byte(transcript)))
	if !strings.Contains(read(t, filepath.Join(assets, "banner.svg")), mark) {
		t.Error("docs/assets/banner.svg was not made from the current banner.ansi: run scripts/banner.py")
	}
}

// read returns the file with the line ends that git stores, also on a Windows
// checkout that changes them.
func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}
