# Contributing

Report a bug or an idea in an [issue](https://github.com/igorlino/termtext/issues).
For a character that passes `Line` and that a terminal acts on, or an argument that a shell reads differently, follow [SECURITY.md](SECURITY.md) instead.

## Check a change

```sh
gofmt -l .           # prints nothing
go vet ./...
go test -race ./...
go test -run '^$' -fuzz '^FuzzClean$' -fuzztime 20s .    # also FuzzQuote, FuzzCommand
```

The tests of `Quote` run through each of `sh`, `bash`, `zsh` and `dash` that the machine has.
The module has no dependency outside the standard library, and CI fails when one is added.

## Rules

- The set of replaced characters only grows: see [What stays the same](docs/stability.md).
- `Plain` of `Style.Command(x)` is `Line(x)`.
- The code builds with Go 1.22 and on each system in `.github/workflows/ci.yml`.
  After a change to a `term_*.go` file, run `GOOS=windows go vet .` and `GOOS=linux go vet .`.
- A fix comes with a test that fails without it.

## Where a fact goes

Each fact has one home, and other pages link to it.

When you change one of these, update:

- **What a function does:** its doc comment and its example, then the page in `docs/` that shows it.
- **A function in the "What to call" table:** the README and `doc.go`.
- **A character that is replaced or kept:** `SECURITY.md`.
- **A promise across versions:** `docs/stability.md`.
- **The pitch, the quickstart, the functions or the pages:** the README and the page in `site/`.
- **The demo of the website:** the package `playground` in `internal/`; run its test with `-update`.
- **The look of the website:** `site/`, then build and open it as `scripts/site.sh` says.
- **`examples/untracked`, or the banner:** follow the first lines of `scripts/banner.py`; do not edit the SVG files by hand.
- **Anything a user will notice:** `CHANGELOG.md`, under Unreleased.

Markdown has one sentence per line, so that a changed word is a one-line diff.
A table has two short columns, because more is cut off on a phone.
