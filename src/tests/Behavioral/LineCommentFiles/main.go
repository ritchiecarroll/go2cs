package main

// A `//line gram.y:123` comment, which goyacc and other generators write, renames the lines after it: Go then reports a
// frame there as gram.y:123, with the name as the comment writes it, joined to no directory. Each function below is one
// form of the comment.

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// at is the caller's position. The program's own file is an absolute path or a -trimpath one, so only its last part is
// printed, after `./`; a name a comment gives is printed whole.
func at() string {
	_, file, line, _ := runtime.Caller(1)
	return position(file, line)
}

func position(file string, line int) string {
	if strings.HasSuffix(file, "LineCommentFiles/main.go") {
		file = "./" + filepath.Base(file)
	}
	return fmt.Sprint(file, ":", line)
}

func plain() { fmt.Println("plain", at()) }

//line :60:1
func columnOnly() { fmt.Println("columnOnly", at()) }

//line gram.y:123
func named() { fmt.Println("named", at()) }

//line parts/gram.y:7:1
func below() { fmt.Println("below", at()) }

//line :80:1
func keeps() { fmt.Println("keeps", at()) }

//line ../x/../up.y:8
func above() { fmt.Println("above", at()) }

//line /abs/dir/abs.y:9
func rooted() { fmt.Println("rooted", at()) }

//line :50
func nameless() { fmt.Println("nameless", at()) }

//line a b;c=d,e%3B%.y:70
func odd() { fmt.Println("odd", at()) }

/*line block.y:33*/ func block() { fmt.Println("block", at()) }

//line 12
func number() { fmt.Println("number", at()) }

	//line indented.y:5
func indented() { fmt.Println("indented", at()) }

//line main.go:37
func back() { fmt.Println("back", at()) }

func mixed() {
	fmt.Println("mixed 1", at())
//line gram.y:200
	fmt.Println("mixed 2", at())
	f := func() string { return at() }
	fmt.Println("mixed 3", f())
//line other.y:47
	fmt.Println("mixed 4", at())
}

// Two calls of one statement in two files.
func calls() {
	fmt.Println("calls", at(),
//line early.y:3
		at(),
		at())
}

type parser struct{ depth int }

//line gram.y:400
func (p *parser) parse() {
	if p.depth == 0 {
		var none []int
		_ = none[p.depth]
	}
	p.depth--
//line lexer.l:20
	p.parse()
}

func frames() {
	defer func() {
		fmt.Println(recover())
		pc := make([]uintptr, 16)
		all := runtime.CallersFrames(pc[:runtime.Callers(1, pc)])
		for {
			frame, more := all.Next()
			if strings.HasPrefix(frame.Function, "main.") {
				fmt.Println(frame.Function, position(frame.File, frame.Line))
			}
			if !more {
				break
			}
		}
	}()
	(&parser{depth: 2}).parse()
}

func main() {
	plain()
	columnOnly()
	named()
	below()
	keeps()
	above()
	rooted()
	nameless()
	odd()
	block()
	number()
	indented()
	back()
	mixed()
	calls()
	frames()

	pc, _, _, _ := runtime.Caller(0)
	fmt.Println(position(runtime.FuncForPC(pc).FileLine(pc)))
}
