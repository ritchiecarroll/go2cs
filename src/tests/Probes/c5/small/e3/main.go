package main

import (
	"fmt"
	"strings"
)

type Fold func(string) string

var X, Y Fold = strings.ToUpper, strings.ToLower
var N Fold
var Up = strings.ToUpper

type S struct{ v string }

func (s S) Get(p string) string { return p + s.v }

var M Fold = S{"m"}.Get
var Z Fold = Up

func call(f *Fold, s string) string { return (*f)(s) }

func main() {
	N = strings.TrimSpace
	fmt.Println(call(&X, "x"), call(&Y, "Y"), call(&N, " n "), call(&M, "p"), call(&Z, "z"))
}
