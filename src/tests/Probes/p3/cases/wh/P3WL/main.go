package main

import (
	"fmt"

	"P3WL/lib"
)

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
}
