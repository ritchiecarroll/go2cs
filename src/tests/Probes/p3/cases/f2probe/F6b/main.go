package main

import (
	"fmt"

	"P3F6b/lib"
)

func main() {
	var a lib.Conv[int, int] = lib.Fixed[int]{}
	var b lib.Conv[string, int] = lib.Fixed[string]{}
	fmt.Println(a.Do(1), b.Do("x"))
}
