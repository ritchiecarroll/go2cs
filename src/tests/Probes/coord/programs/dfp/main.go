package main

import "fmt"

func a(x int) {
	switch {
	case x < 2:
		fmt.Print("A ")
	case x < 4:
		fmt.Print("B ")
		fallthrough
	case x < 6:
		fmt.Print("C ")
	case x < 8:
		fmt.Print("D ")
	}
	fmt.Println(x)
}

func b(x int) {
	switch {
	case x < 2:
		fmt.Print("A ")
	case x < 4:
		fmt.Print("B ")
		fallthrough
	case x < 6:
		fmt.Print("C ")
	case x < 8:
		fmt.Print("D ")
	default:
		fmt.Print("default ")
	}
	fmt.Println(x)
}

func c(x int) {
	switch {
	case x < 2:
		fmt.Print("A ")
		fallthrough
	case x < 4:
		fmt.Print("B ")
	case x < 6:
		fmt.Print("C ")
	case x < 8:
		fmt.Print("D ")
	}
	fmt.Println(x)
}

func d(x int) string {
	switch {
	case x < 2:
		return "A"
	case x < 4:
		fmt.Print("B ")
		fallthrough
	case x < 6:
		return "C"
	case x < 8:
		return "D"
	}
	return "none"
}

func e(s any) {
	switch v := s; {
	case v == nil:
		fmt.Print("nil ")
	case v == 1:
		fmt.Print("one ")
		fallthrough
	case v == 2:
		fmt.Print("two ")
	case v != 3:
		fmt.Print("not three ")
	}
	fmt.Println(s)
}

func main() {
	for x := range 10 {
		a(x)
		b(x)
		c(x)
		fmt.Println(d(x), x)
	}
	for _, s := range []any{nil, 1, 2, 3, 4} {
		e(s)
	}
}
