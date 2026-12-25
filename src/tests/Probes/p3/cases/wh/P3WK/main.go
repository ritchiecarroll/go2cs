package main

import (
	"fmt"

	"P3WK/lib"
)

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
}
