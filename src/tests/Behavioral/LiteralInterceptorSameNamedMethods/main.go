package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"LiteralInterceptorSameNamedMethods/lib"
)

// app holds its loggers in fields, as programs do: hugo's `logger := h.Log`.
type app struct {
	Log  lib.Logger
	std  *log.Logger
	logs []lib.Logger
}

type wrapped struct{ app }

func (a *app) logger() lib.Logger { return a.Log }

func same[T any](v T) T { return v }

// fieldReceivers calls through variables whose C# type comes from a field read through a pointer or from a promoted
// field. go2cs-gen generates those members, so its interceptor generator cannot see the type: these literals are not
// left bare. The first three have a type it can see.
func fieldReceivers(l lib.Logger) {
	a := &app{Log: l, std: log.New(os.Stdout, "std: ", 0), logs: []lib.Logger{l}}

	l.Print("parameter", 1)
	var typed lib.Logger = a.Log
	typed.Print("typed", 1)
	method := a.logger()
	method.Print("method", 1)

	a.Log.Print("direct", 1)
	field := a.Log
	field.Print("field", 1)
	func() { field.Print("captured", 1) }()
	again := field
	again.Print("copied", 1)
	element := a.logs[0]
	element.Print("element", 1)
	for _, ranged := range a.logs {
		ranged.Print("ranged", 1)
	}
	w := wrapped{*a}
	promoted := w.Log
	promoted.Print("promoted", 1)
	generic := same(a.Log)
	generic.Print("generic", 1)
	std := a.std
	std.Println("std", 1)
	if inner := a.Log; inner != nil {
		inner.Print("inner", 1)
	}
}

// logr's examples/slog/main.go calls logr.Logger.Info and slog.Logger.Info with the same literal arguments in one
// file. Each call must reach its own receiver's method.
func main() {
	v := lib.Value{Name: "v"}
	p := &lib.Pointer{Name: "p"}

	v.Info("hello", "k", 1)
	p.Info("hello", "k", 1)
	p.Info("hello", "k", 1)

	s := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}))
	s.Info("hello", "k", 1)

	// Two package functions with one name and one parameter list: each call must reach its own package.
	log.SetFlags(0)
	log.SetOutput(os.Stdout)
	log.SetPrefix("log: ")
	fmt.Println("hello", "k")
	log.Println("hello", "k")

	lib.Show("hello", "k", 1)

	fieldReceivers(lib.Printer{})
}
