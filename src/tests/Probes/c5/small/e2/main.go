package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type WidthFunc func(string) int
type Fold func(string) string
type T struct{ F Fold }

func own(s string) int { return len(s) }

var A WidthFunc = own
var B WidthFunc = func(s string) int { return 7 }
var C = WidthFunc(utf8.RuneCountInString)
var D Fold = (Fold)(strings.ToUpper)
var E = T{F: strings.ToLower}
var F = []Fold{strings.ToLower, strings.TrimSpace}
var G = map[string]Fold{"u": strings.ToUpper}
var Plain func(string) string = strings.ToUpper

func main() {
	pa, pb, pc, pd, pe, pf, pg, pp := &A, &B, &C, &D, &E, &F, &G, &Plain
	fmt.Println((*pa)("é"), (*pb)(""), (*pc)("é"), (*pd)("d"), pe.F("E"), (*pf)[1](" f "), (*pg)["u"]("g"), (*pp)("p"))
	var l WidthFunc = utf8.RuneCountInString
	pl := &l
	h := new(Fold)
	*h = strings.ToUpper
	fmt.Println((*pl)("éé"), (*h)("h"))
}
