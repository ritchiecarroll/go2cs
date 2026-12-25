package main

import (
	"fmt"

	"P3WJ/lib"
)

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
}
