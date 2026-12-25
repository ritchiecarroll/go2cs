package main

import (
	"fmt"
	"math"
	"time"
)

type W uint8

func big() {
	const (
		_  = iota
		KB = 1 << (10 * iota)
		MB
		GB
		TB
		PB
		EB
		ZB
	)
	iota := 2
	fmt.Println(KB, MB, ZB/EB, iota)
}
func misc() {
	const (
		A W             = W(iota) + 1
		B time.Duration = time.Second * iota
		C               = string(rune('a' + iota))
		D               = iota + 0.5
		E               = complex(iota, 1)
		F               = math.Pi * iota
		G               = len([iota + 1]int{})
		H               = iota == 7
	)
	var iota []int
	iota = append(iota, 1)
	fmt.Println(A, B, C, D, E, F, G, H, iota)
}
func arr() {
	const (
		x = iota
		y
	)
	a := [...]string{x: "a", y: "b"}
	for _, iota := range a {
		fmt.Println(iota)
	}
	switch iota := any(3).(type) {
	case int:
		fmt.Println(iota)
	}
	if iota := 4; iota > y {
		fmt.Println(iota, func(iota string) string { return iota }("p"))
	}
}
func main() { big(); misc(); arr() }
