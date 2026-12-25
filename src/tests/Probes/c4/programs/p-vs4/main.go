package main

import "fmt"

type Log []func(format string, args ...any)

func main() {
	l := Log{func(format string, args ...any) { fmt.Printf(format+"\n", args...) }}
	for _, f := range l {
		f("%d %s", 1, "x")
	}
}
