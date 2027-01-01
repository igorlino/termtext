//go:build js && wasm

// Command wasm gives the website the function termtextRun, which runs the
// playground on what a visitor types. scripts/site.sh builds it.
package main

import (
	"syscall/js"

	"github.com/igorlino/termtext/internal/playground"
)

func main() {
	js.Global().Set("termtextRun", js.FuncOf(func(_ js.Value, args []js.Value) any {
		r, err := playground.Run(args[0].String())
		if err != nil {
			return nil
		}
		return map[string]any{"exact": r.Exact, "raw": r.Raw, "safe": r.Safe, "clean": r.Clean}
	}))
	select {}
}
