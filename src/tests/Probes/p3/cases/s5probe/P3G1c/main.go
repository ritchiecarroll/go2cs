package main

import (
	"fmt"

	"P3G1c/lib"
)

type Setter interface {
	Set(int)
	Get() int
}
type Valer interface{ Val() int }

type W3 struct{ lib.Box[int] }

func main() {
	w3 := &W3{lib.Box[int]{V: 3}}
	var s3 Setter = w3
	s3.Set(33)
	fmt.Println("w3", s3.Get(), w3.V)
	var v3 Valer = *w3
	fmt.Println("w3 val", v3.Val())
	w3.Set(34)
	fmt.Println("w3 direct", w3.Get(), w3.Self().V)
}
