package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"time"
)

var c = make(chan int, 9)

func seq(yield func(int) bool) { // comment
	defer fmt.Print("d ")
	_ = yield(1) && yield(2)
} // end of seq

type list[T any] []T

func (l list[T]) all() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i, v := range l {
			if !yield(i, v) {
				return
			}
		}
	}
}

func gen[T any](s iter.Seq[T]) (out []T) {
	for v := range s { // first
		c <- 1
		<-c
		out = append(out, v) // tail
	} // end of loop
	return out
}

func ret(s iter.Seq[int]) int {
	for v := range s {
		c <- v
		if <-c == 2 {
			return v
		}
	}
	panic("none")
}

func assigned() int {
	var n int
	for range seq {
		time.Sleep(1)
		n++
	} /* block */
	var x int
	for x = range seq {
		time.Sleep(1)
	}
	return n + x
}

func swit(k int) {
	switch k {
	case 1:
		for v := range seq {
			time.Sleep(1)
			fmt.Print(v, " ")
		}
	case 2:
		for v := range seq {
			time.Sleep(1)
			if v == 1 {
				goto done
			}
		}
	default:
		if k > 3 {
			for range seq {
				defer fmt.Print("x ")
			}
		} else {
			for v := range seq {
				defer func() { fmt.Print("y", v, " ") }()
			}
		}
	}
	fmt.Print("after ")
done:
	fmt.Println("done", k)
}

func main() {
	fmt.Println(gen(seq), gen(slices.Values([]string{"a", "b"})), gen(maps.Keys(map[int]bool{4: true})))
	fmt.Println(ret(seq), assigned())
	for k := range 5 {
		swit(k)
	}
	fs := []func(){}
L:
	for i, v := range (list[string]{"p", "q", "r"}).all() {
		c <- i
		<-c
		fs = append(fs, func() { fmt.Print(i, v, " "); i++ })
		for range seq {
			c <- 1
			<-c
			if i == 1 {
				break L
			}
			continue L
		}
	}
	for _, f := range fs {
		f()
	}
	go func() {
		for v := range seq {
			c <- v
		}
	}()
	fmt.Println(<-c)
	next, stop := iter.Pull(func(yield func(int) bool) {
		for v := range seq {
			time.Sleep(1)
			if !yield(v * 5) {
				return
			}
		}
	})
	fmt.Println(next())
	stop()
	var arr [3]int
	for arr[1] = range seq {
		time.Sleep(1)
	}
	fmt.Println(arr)
}
