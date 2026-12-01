package main

import "fmt"

type pt struct{ x [2]int }

func main() {
	arrs := map[int][2]int{}
	pts := map[int]pt{}
	ac := make(chan [2]int, 1)
	pc := make(chan pt, 1)
	v := [2]int{1, 2}
	arrs[0] = v
	ac <- [2]int{8, 9}
	select {
	case arrs[1] = <-ac:
	}
	pc <- pt{[2]int{3, 4}}
	select {
	case pts[1] = <-pc:
	}
	fmt.Println(arrs, pts)
}
