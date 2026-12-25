package main

import "fmt"

const (
	bitA uint = 1 << iota
	bitB
	count = iota
)

const (
	optA = 1 << iota
	optB
)

const (
	small int32 = 1
	wide  int64 = 2
)

type esc struct{ name string }

var byUint = [4]esc{0: {"zero"}, bitA: {"a"}, bitB: {"b"}, bitA | bitB: {"ab"}}
var byUntyped = [4]esc{0: {"zero"}, optA: {"a"}, optB: {"b"}, optA | optB: {"ab"}}
var byTyped = [4]esc{0: {"zero"}, small: {"a"}, wide: {"b"}}
var sliceUint = []esc{0: {"zero"}, bitA | bitB: {"ab"}}
var ints = [...]int{bitA: 7, bitA | bitB: 9}

func main() {
	fmt.Println(byUint, byUntyped, byTyped, sliceUint, ints, count)
}
