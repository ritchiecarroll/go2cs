package main

import (
	"fmt"
	"strings"
)

var count = 1

func shadowPkg() {
	strings := []string{"a", "b"}
	fmt.Println(len(strings))
}

func main() {
	fmt.Println(strings.ToUpper("x"))
	shadowPkg()
	count := count + 1
	fmt.Println(count)
	if count := count * 10; count > 5 {
		fmt.Println("if", count)
	} else {
		fmt.Println("else", count)
	}
	fmt.Println(count)
	switch count := "s"; count {
	case "s":
		count := 3.5
		fmt.Println("case", count)
	}
	x, err := 1, error(nil)
	if err == nil {
		x, err := 2, fmt.Errorf("inner")
		fmt.Println(x, err)
	}
	fmt.Println(x, err)
	for count := 0; count < 2; count++ {
		count := count * 100
		fmt.Print(count, " ")
	}
	fmt.Println()
	fmt := "shadowed fmt"
	_ = fmt
	println2(fmt)
}

func println2(s string) { fmt.Println(s) }
