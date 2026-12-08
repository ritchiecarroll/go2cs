package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"LiteralInterceptorSameNamedMethods/lib"
)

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
}
