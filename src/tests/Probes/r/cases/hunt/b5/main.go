package main

import (
	"fmt"
	"go/token"
	std "log/slog"
	"os"

	"example.com/b5/slog"
)

type logger struct {
	h   slog.Handler
	lvl slog.Level
}

func wrap(h slog.Handler, l slog.Level) *logger { return &logger{h, l} }

func main() {
	l := wrap(slog.NewText(os.Stdout), std.LevelWarn)
	std.New(l.h).Log(nil, l.lvl, "hello", "pos", int(token.NoPos))
	fmt.Println(l.lvl)
}
