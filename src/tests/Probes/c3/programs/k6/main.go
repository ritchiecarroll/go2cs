package main

import "fmt"

func seq(yield func(int) bool) { yield(1) }

func a() {
	for range seq {
		defer fmt.Println("deferred a")
	}
	fmt.Println("end a")
}

func b() {
	for x := range seq {
		defer fmt.Println("deferred b", x)
	}
	fmt.Println("end b")
}

func c() (n int) {
	for range seq {
		defer func() { n++ }()
		return 5
	}
	return 1
}

func d() int {
	for range seq {
		return 5
	}
	return 1
}

func main() {
	a()
	b()
	fmt.Println(c(), d())
}
