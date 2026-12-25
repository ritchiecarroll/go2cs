package main

import "fmt"

func verify() {
	type T struct{ a, b string }
	type S []T
	e := make(S, 2)
	r := append([]T{}, e...)
	r = append(r, e[0:1]...)
	fmt.Println(len(r), len(append(e, e...)), len(append(S{}, e[0:2]...)))
}

func main() {
	verify()
	var x any = true
	switch {
	case x == true:
		fmt.Println("eq")
	}
	switch {
	case x:
		fmt.Println("any case")
	}
	switch x {
	case 1 > 0:
		fmt.Println("bool case")
	}
}
