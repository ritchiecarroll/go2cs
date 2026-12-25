package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path"
	"runtime"
)

// A function literal whose one statement returns another: `func(next handler) handler { return func(...) { ... } }`, as every
// middleware written in place is. The outer one is a C# expression, and the lines of the statements in the inner one are Go's all
// the same: for runtime.Caller, for a logger with Lshortfile, for slog's source and for the frames of a panic.
type handler func(n int)

type middleware func(handler) handler

func here(what string) int {
	line := []int{}
	for skip := 1; skip < 3; skip++ {
		_, file, l, _ := runtime.Caller(skip)
		if path.Ext(file) == ".go" {
			line = append(line, l) // not the assembly a goroutine starts in, whose line each processor has its own
		}
	}
	fmt.Println(what, line)
	return len(what)
}

var short = log.New(os.Stdout, "", log.Lshortfile)

var source = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: true, ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
	if s, ok := a.Value.Any().(*slog.Source); ok {
		return slog.String("source", fmt.Sprint(path.Base(s.File), ":", s.Line))
	}
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}}))

func serve(m middleware, last handler) { m(last)(7) }

// In a package variable.
var packaged middleware = func(next handler) handler {
	return func(n int) {
		here("package variable")
		short.Println("package variable")
		next(n)
	}
}

var table = map[string]middleware{
	"in a map": func(next handler) handler {
		return func(n int) {
			source.Info("in a map")
			next(n)
		}
	},
}

func middlewareLines() {
	serve(func(next handler) handler {
		return func(n int) {
			here("before")
			short.Println("before")
			source.Info("before", "n", n)
			if n > 5 {
				here("in a block")
			}
			next(n)
			here("after")
		}
	}, func(n int) { here("last") })

	// The conversion that http.HandlerFunc is, and a deferred call that recovers.
	serve(func(next handler) handler {
		return handler(func(n int) {
			defer func() {
				r := recover()
				here("deferred")
				short.Println("recovered:", r)
				source.Warn("recovered")
			}()
			next(n)
		})
	}, func(n int) {
		panic("from the last")
	})

	// A literal that returns one that returns one.
	outer := func(name string) func(middleware) middleware {
		return func(m middleware) middleware {
			return func(next handler) handler {
				here(name)
				return m(func(n int) {
					short.Println(name)
					next(n)
				})
			}
		}
	}
	serve(outer("nested")(packaged), func(n int) {
		here("last of nested")
	})

	three := func() func() func() int {
		return func() func() int {
			return func() int {
				source.Info("three deep")
				return here("three deep")
			}
		}
	}
	three()()()

	serve(table["in a map"], func(n int) { here("last of the map") })

	pair := func() (int, func()) {
		return 1, func() {
			here("second result")
		}
	}
	_, second := pair()
	second()

	many := func() []func() {
		return []func(){
			func() {
				here("first of a slice")
			},
			func() {
				short.Println("second of a slice")
			},
		}
	}
	for _, f := range many() {
		f()
	}

	done := make(chan bool)
	spawn := func() func() {
		return func() {
			go func() {
				here("spawned")
				done <- true
			}()
		}
	}
	spawn()()
	<-done
}
