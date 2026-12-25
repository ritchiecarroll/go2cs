package main

import (
	"fmt"
	"os"
	"time"
)

func seq(yield func(int) bool) {
	defer func() { fmt.Print(" deferred") }()
	for i := range 3 {
		if !yield(i) {
			fmt.Print(" after-yield")
			return
		}
	}
}

// commit is the everyday harm: what the iterator does after a yield that says stop.
func rows(yield func(int) bool) {
	ok := false
	defer func() {
		if ok {
			fmt.Print(" commit")
		} else {
			fmt.Print(" rollback")
		}
	}()
	for i := range 3 {
		if !yield(i) {
			break
		}
	}
	ok = true
}

func recovering(yield func(int) bool) {
	defer func() { fmt.Print(" sees ", recover() != nil) }()
	yield(1)
}

func try(name string, f func()) {
	defer func() {
		fmt.Println(" | recovered:", recover())
	}()
	fmt.Print(name, ":")
	f()
}

func main() {
	c := make(chan int, 9)
	for range 9 {
		c <- 1
	}
	try("plain", func() {
		for range seq {
			panic("p")
		}
	})
	try("receive", func() {
		for range seq {
			<-c
			panic("p")
		}
	})
	try("receive, rows", func() {
		for range rows {
			<-c
			panic("p")
		}
	})
	try("plain, rows", func() {
		for range rows {
			panic("p")
		}
	})
	try("sleep", func() {
		for range seq {
			time.Sleep(time.Microsecond)
			panic("p")
		}
	})
	try("select", func() {
		for range seq {
			select {
			case <-c:
			default:
			}
			panic("p")
		}
	})
	try("call that receives", func() {
		get := func() { <-c }
		for range seq {
			get()
			panic("p")
		}
	})
	try("receive before", func() {
		<-c
		for range seq {
			panic("p")
		}
	})
	try("runtime error", func() {
		var m map[string]int
		for range seq {
			<-c
			m["a"] = 1
		}
	})
	try("direct call", func() {
		seq(func(i int) bool {
			<-c
			panic("p")
		})
	})
	if len(os.Args) > 1 {
		try("recovering", func() {
			for range recovering {
				<-c
				panic("p")
			}
		})
	}
	for range seq {
		<-c
		panic("last")
	}
}
