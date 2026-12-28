package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

// A `//line` or `/*line*/` comment, which a generated parser or template is full of, tells Go the file and the line to
// report for the source after it. The line may be a smaller one, and the file another.

func at(tag string) int { return show(tag, 2) }
func by(tag string) int { return show(tag, 2) }
func on(tag string) int { return show(tag, 2) }

func show(tag string, skip int) int {
	pc, file, line, _ := runtime.Caller(skip)
	fmt.Println(tag, "|", place(file), line, "|", runtime.FuncForPC(pc).Name())
	return line
}

// place shortens a file to the part under the program's directory.
func place(file string) string {
	_, here, _, _ := runtime.Caller(0)

	if rest, ok := strings.CutPrefix(file, filepath.ToSlash(filepath.Dir(here))+"/"); ok {
		return "./" + rest
	}

	return file
}

func pair(a, b int) int { return a + b + at("pair") }

func expressions() {
	at("plain")
	_ = 1 + /*line :99:1*/ at("later")
//line main.go:50
	_ = 1 + /*line :9:1*/ at("earlier")
//line main.go:60
	_ = 1 + /*line other.go:99:1*/ at("other file")
//line main.go:70
	_ = 1 + /*line other.go:9:1*/ at("other file, earlier")
//line main.go:80
	_ = pair(at("first") /*line :200:1*/, by("second"))
//line main.go:90
	_ = pair( /*line a.go:7:1*/ at("a") /*line b.go:5:1*/, by("b")) + /*line main.go:91*/ on("back")
//line main.go:120
	if at("condition") > 0 && /*line c.go:4*/ by("second condition") > 0 {
		at("inside")
	}
}

//line sub/gram.y:10
func statements() {
	at("a folder below")
	at("one line down")
//line /usr/share/gram.y:300
	at("an absolute path")
//line :7
	at("no file")
//line ../up/gram.y:8
	at("a folder beside")
//line up the columns, which is no line comment
	at("still beside")
}

// The literals of the next function are on the same lines of two files, and one of them ends above its start.

//line one.y:10
func literals() {
	f := func() {
		at("first literal")
	}
//line two.y:10
	g := func() {
		at("second literal")
//line two.y:3
		at("second literal, above")
	}
//line one.y:11
	h := func() { at("third literal") }
	f()
	g()
	h()
}

type tag string

func (t tag) show() { at(string(t)) }

//line values.y:5
func values() {
	f := tag("a method value").show
//line values.go:5
	defer func() { f() }()
	defer at("deferred")
}

//line fail.y:40
func fail(list []int) int {
	return list[3]
}

//line main.go:200
func panics() {
	defer func() {
		fmt.Println("recovered:", recover())
		pcs := make([]uintptr, 20)
		frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])

		for {
			frame, more := frames.Next()

			if strings.HasPrefix(frame.Function, "main.") {
				fmt.Println("  frame", frame.Function, place(frame.File), frame.Line)
			}

			if !more {
				break
			}
		}
	}()

//line call.y:77
	fail(nil)
}

//line stack.y:12
func stack() {
	for _, line := range strings.Split(string(debug.Stack()), "\n") {
		if file, ok := strings.CutPrefix(line, "\t"); ok && !strings.Contains(file, "/debug/") {
			file, _, _ = strings.Cut(file, " +")
			fmt.Println("  stack", place(file))
		}
	}

	file, line := runtime.FuncForPC(pc()).FileLine(pc())
	fmt.Println("function", place(file), line > 0)
	done := make(chan bool)
//line spawn.y:1
	go func() {
		at("goroutine")
		done <- true
	}()
	<-done
}

func pc() uintptr {
	at, _, _, _ := runtime.Caller(1)
	return at
}

func main() {
	loops()
	expressions()
	statements()
	literals()
	values()
	panics()
	stack()
	/*line last.go:1*/ at("whole statement")
}
