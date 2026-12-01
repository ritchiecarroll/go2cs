package main

import (
	"errors"
	"fmt"
	"strconv"
)

var x = "package"

func parse(s string) (n int, err error) {
	if n, err := strconv.Atoi(s); err == nil {
		return n * 2, nil
	}
	n = -1
	err = errors.New("bad: " + s)
	return
}

func named() (v int) {
	v = 1
	{
		v := 2
		v++
		_ = v
	}
	if v := 10; v > 5 {
		return v // returns inner 10
	}
	return
}

func main() {
	fmt.Println(x)
	x := "main"
	fmt.Println(x)
	{
		x := 1
		x++
		fmt.Println(x)
	}
	fmt.Println(x)
	if x := 3.5; x > 3 {
		fmt.Println("if", x)
	} else {
		fmt.Println("else", x)
	}
	switch x := []int{1}; len(x) {
	case 1:
		x := "case"
		fmt.Println(x)
	}
	for x := 0; x < 2; x++ {
		x := x * 10
		fmt.Println("for", x)
	}
	fmt.Println(parse("21"))
	fmt.Println(parse("zz"))
	fmt.Println(named())
	// err shadowing in nested scope leaves outer nil
	var err error
	if true {
		_, err := strconv.Atoi("q")
		_ = err
	}
	fmt.Println("outer err nil:", err == nil)
	// shadow a package name
	fmt := struct{ Println func(...any) }{}
	_ = fmt
	print2("shadowed fmt ok")
	// shadowing builtin
	len := func(s string) int { return 42 }
	print2(strconv.Itoa(len("abc")))
	true := false
	print2(strconv.FormatBool(true))
}

func print2(s string) { fmtPrintln(s) }

var fmtPrintln = func(s string) { fmt.Println(s) }
