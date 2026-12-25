package main

import (
	"fmt"
	"u6wk/lib"
)

type DF func(int) bool
type A = func(int) bool
type DA A
type DSL lib.SL
type DMP lib.MP
type DAR lib.AR
type DPT lib.PT

func main() {
	fmt.Println(DF(func(int) bool { return true })(1), DA(func(int) bool { return false })(1), DSL{1}, DMP{"a": 1}, DAR{1, 2})
	var p DPT
	fmt.Println(p == nil)
}
