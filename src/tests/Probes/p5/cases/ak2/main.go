package main

import (
	"fmt"

	"ak2/bits"
)

const (
	optA = 1 << iota
	optB
	optC
	all = optA | optB
)

const big = 1 << 2
const letter = 'a'

type esc struct{ name string }

var pkgArr = [32]esc{
	0:                  {"zero"},
	optA:               {"a"},
	optA | optB:        {"ab"},
	optC + 1:           {"c1"},
	optC | optA | optB: {"abc"},
	(optC << 1):        {"c<<1"},
	optC<<1 | optA:     {"c<<1|a"},
	^-(optC*2 + 3):     {"not"},
	bits.X | bits.Y:    {"xy"},
	letter - 'a' + 12:  {"letter"},
	all&^optA + 13:     {"b"},
	big:                {"big"},
}

var nested = map[int][]int{optA | optB: {optA | optB: 4}}
var names = []string{optA | optB: "ab", optC: "c"}
var anys = []any{optA | optB: "ab", optC: optA | optB}
var grid = [4][4]int{optA | optB: {optA | optB: 5}}
var ptrs = []*esc{optA | optB: {"ptr"}}
var ellipsis = [...]bool{optA | optC: true}

func main() {
	const locA = 1 << 1
	const locB = 1
	const locT int = 2
	loc := [8]string{locA | locB: "l", locA | optC: "m", locT | optA | optC: "t"}
	runes := [128]bool{'a': true, 'a' + optA: true, letter + optB: true}
	n := 0
	for _, r := range runes {
		if r {
			n++
		}
	}
	fmt.Printf("%v\n%v\n%q\n%v\n%v\n%v\n%v\n%q\n%d\n", pkgArr, nested, names, anys, grid, *ptrs[3], ellipsis, loc, n)
}
