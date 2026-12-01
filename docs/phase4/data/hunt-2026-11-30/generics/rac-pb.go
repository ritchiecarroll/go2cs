package main

import "fmt"

func DeferClose[C ~chan E, E any](c C, v E) {
	defer close(c)
	c <- v
}

func GoClose[C ~chan E, E any](c C) {
	go close(c)
}

func PlainDefer(c chan int) {
	defer close(c)
	c <- 1
}

func NilS[S ~[]E, E any](s S) bool { return s == nil }

func NilM[M ~map[K]V, K comparable, V any](m M) bool { return m == nil }

func NilC[C ~chan E, E any](c C) bool { return c != nil }

func SendRecv[C ~chan E, E any](c C, v E) E {
	c <- v
	x := <-c
	return x
}

func Gen[E any](vs ...E) <-chan E {
	c := make(chan E, len(vs))
	for _, v := range vs {
		c <- v
	}
	close(c)
	return c
}

func Collect[C ~<-chan E, E any](c C) (out []E) {
	for {
		v, ok := <-c
		if !ok {
			return
		}
		out = append(out, v)
	}
}

func main() {
	c := make(chan int, 1)
	DeferClose(c, 4)
	fmt.Println(<-c)
	PlainDefer(make(chan int, 1))
	fmt.Println(NilS([]int(nil)), NilM(map[string]int{}), NilC(c))
	fmt.Println(SendRecv(make(chan string, 1), "x"))
	fmt.Println(Collect(Gen(1, 2, 3)))
}
