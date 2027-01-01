package playground

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/igorlino/termtext"
)

var update = flag.Bool("update", false, "write site/presets.js")

var root = filepath.Join("..", "..")

func TestPresetsOfTheWebsiteAreCurrent(t *testing.T) {
	data, err := json.MarshalIndent(Presets(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want := "// Written by: go test ./internal/playground -update\nwindow.PRESETS = " + ascii(string(data)) + ";\n"
	path := filepath.Join(root, "site", "presets.js")
	if *update {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if read(t, path) != want {
		t.Error("site/presets.js is not current: run go test ./internal/playground -update")
	}
}

// The website and the README are two front pages with one quickstart and one
// list of functions.
func TestWebsiteAgreesWithTheReadme(t *testing.T) {
	readme := read(t, filepath.Join(root, "README.md"))
	page := read(t, filepath.Join(root, "site", "index.html"))
	text := html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(page, ""))

	for _, language := range []string{"go", "text"} {
		block := regexp.MustCompile("(?s)```" + language + "\n(.*?)```").FindStringSubmatch(readme)
		if block == nil || !strings.Contains(text, strings.TrimSpace(block[1])) {
			t.Errorf("site/index.html does not have the first %s block of the README", language)
		}
	}
	table := strings.Split(strings.Split(readme, "## What to call")[1], "\n## ")[0]
	for _, row := range regexp.MustCompile(`(?m)^\| .*$`).FindAllString(table, -1)[2:] {
		for _, name := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(row, -1) {
			if !strings.Contains(page, "<code>"+html.EscapeString(name[1])+"</code>") {
				t.Errorf("site/index.html does not name %s, which is in the README", name[1])
			}
		}
	}
}

func TestRun(t *testing.T) {
	got, err := Run(`a"b\"c\x1b[2J`)
	if err != nil || got.Exact != `a"b"c\x1b[2J` || got.Clean || !strings.Contains(got.Raw, "a\"b\"c\x1b[2J") {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, bad := range []string{`a\`, `\x1`, `\q`} {
		if _, err := Run(bad); err == nil {
			t.Errorf("Run(%q) has no error", bad)
		}
	}
	for _, p := range Presets() {
		for _, line := range strings.Split(strings.TrimSuffix(p.Safe, "\n"), "\n") {
			if !termtext.IsClean(termtext.Plain(line)) {
				t.Errorf("%s: the safe output is not clean: %+q", p.Label, line)
			}
		}
	}
}

// ascii writes each other character as an escape of JavaScript, so that the
// file has no hidden character itself.
func ascii(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x7f {
			b.WriteRune(r)
			continue
		}
		for _, u := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&b, `\u%04x`, u)
		}
	}
	return b.String()
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}
