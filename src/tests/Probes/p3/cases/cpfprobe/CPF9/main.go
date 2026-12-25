package main

import "fmt"

func rs[S ~[]int](s S) (n int) {
	for _, v := range s {
		n += v
	}
	return
}

func ra[A ~[3]int](a A) (n int) {
	for _, v := range a {
		n += v
	}
	return
}

func rm[M ~map[string]int](m M) (n int) {
	for _, v := range m {
		n += v
	}
	return
}

func rc[C ~chan int](c C) (n int) {
	for v := range c {
		n += v
	}
	return
}

func rt[T ~string](t T) (n int) {
	for range t {
		n++
	}
	return
}

func ri[N ~int](k N) (n int) {
	for i := range k {
		n += int(i)
	}
	return
}

func main() {
	c := make(chan int, 2)
	c <- 4
	c <- 5
	close(c)
	fmt.Println(rs([]int{1, 2}), ra([3]int{1, 2, 3}), rm(map[string]int{"a": 7}), rc(c), rt("abc"), ri(4))
}
