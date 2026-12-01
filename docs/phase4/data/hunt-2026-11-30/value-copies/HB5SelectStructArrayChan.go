package main

import "fmt"

type S struct{ A [2]int }

func main() {
	ch := make(chan S, 1)
	s := S{[2]int{1, 2}}
	select {
	case ch <- s:
	default:
	}
	s.A[0] = 9
	r := <-ch
	fmt.Println(r, s)
	ca := make(chan [2]int, 2)
	arr := [2]int{3, 4}
	select {
	case ca <- arr:
	}
	arr[1] = 0
	got := <-ca
	got[0] = -1
	fmt.Println(arr, got)
	ca <- got
	select {
	case v, ok := <-ca:
		v[1] = 100
		fmt.Println(v, ok, got)
	}
	cs := make(chan *S, 1)
	cs <- &s
	(<-cs).A[1] = 7
	fmt.Println(s)
}
