package main

import (
	"os"
	"runtime"
)

func main() {
	done := make(chan bool)
	go func() {
		defer close(done)
		switch os.Args[1] {
		case "goexit-then-panic":
			defer func() { panic("B") }()
			runtime.Goexit()
		case "panic-goexit-panic":
			defer func() { panic("B") }()
			defer func() { runtime.Goexit() }()
			panic("A")
		}
	}()
	<-done
	select {}
}
