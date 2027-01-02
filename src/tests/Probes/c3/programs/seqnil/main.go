package main

import (
	"fmt"
	"iter"
	"slices"
)

func upTo(n int) iter.Seq[int] {
	if n < 0 {
		return nil
	}
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	try("range", func() {
		for x := range upTo(-1) {
			fmt.Println(x)
		}
	})
	try("variable", func() {
		s := upTo(-1)
		for x := range s {
			fmt.Println(x)
		}
	})
	try("collect", func() { fmt.Println(slices.Collect(upTo(-1))) })
	try("call", func() { upTo(-1)(func(int) bool { return true }) })
	try("pull", func() {
		next, stop := iter.Pull(upTo(-1))
		defer stop()
		fmt.Println(next())
	})
}
