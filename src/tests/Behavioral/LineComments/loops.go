// A range-over-func loop that stays a foreach (a defer in its body), beside line comments: Go names its body after the function
// and the loop, and the line comments say which file and line it reports.
package main

import (
	"fmt"
	"runtime"
	"strings"
)

func whereAt(tag string) {
	pc, file, line, _ := runtime.Caller(1)
	fmt.Println(tag, runtime.FuncForPC(pc).Name(), file[strings.LastIndexByte(file, '/')+1:], line)
}

func twice(yield func(int) bool) {
	for i := range 2 {
		if !yield(i) {
			return
		}
	}
}

func plainLoop() {
	for i := range twice {
		defer fmt.Println("end", i)
		whereAt("plain")
	}
}

func namedLoops() {
	whereAt("before")
//line grammar.y:7
	for i := range twice {
		defer fmt.Println("end", i)
		whereAt("in the grammar")
//line other.y:2000
		whereAt("further")
	}
	whereAt("behind the loop")
//line grammar.y:3
	for range twice {
		defer fmt.Println("back")
		func() {
			for range twice {
				defer whereAt("deferred")
				whereAt("nested")
			}
		}()
	}
}

func loopInThisFile() {
//line main.go:900
	for range twice {
		defer func() {}()
		whereAt("after")
	}
}

func loops() {
	plainLoop()
	namedLoops()
	loopInThisFile()
}
