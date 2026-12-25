package main

import (
	"fmt"
	"u10conv/lib"
)

func main() {
	var a lib.Conv[int, int] = lib.Fixed[int]{1}
	var b lib.Conv[string, int] = lib.Fixed[string]{2}
	fmt.Println(a.Do(1), b.Do("x"))
}
