package main

import (
	"log/slog"
	"os"

	"repro/lib"
)

// logr's examples/slog/main.go: logr.Logger.Info (a value receiver in another package) and slog.Logger.Info (a
// pointer receiver in the standard library), called with the same literals in one file.
func main() {
	a := lib.A{Name: "a"}
	a.Info("hello", "k", 1)
	s := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(_ []string, at slog.Attr) slog.Attr {
		if at.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return at
	}}))
	s.Info("hello", "k", 1)
}
