package main

import (
	"fmt"
	"slices"
)

func has[T string | []rune](r rune, s T) bool { return slices.Contains([]rune(s), r) }

func main() { fmt.Println(has('é', "caf\u00e9"), has('x', []rune("abc"))) }
