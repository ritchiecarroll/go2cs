package main

import (
	"fmt"
	"time"
)

type stringer interface{ String() string }

type wide struct {
	A, B, C, D, E, F, G, H int
	X                      any
}

func main() {
	var s stringer = time.Duration(5)
	mw := map[wide]int{}
	mw[wide{X: s}] = 1
	fmt.Println(mw[wide{X: time.Duration(5)}], len(mw))
	defer func() { fmt.Println(recover()) }()
	mw[wide{X: []int{1}}] = 2
}
