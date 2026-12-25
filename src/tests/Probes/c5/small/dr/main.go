package main

import "fmt"

func Print(v any) (printed any) {
	defer func() any {
		if r := recover(); r != nil {
			return fmt.Sprintf("%v", v)
		}
		printed = "seen"
		return printed
	}()
	printed = 1
	return printed
}

func two() (n int) {
	defer func() (int, error) { n++; return n, nil }()
	defer func(k int) int { n += k; return n }(5)
	return 1
}

func recovers() (s string) {
	defer func() any {
		if r := recover(); r != nil {
			s = fmt.Sprint("got ", r)
			return r
		}
		return nil
	}()
	panic("p")
}

func gos() int {
	c := make(chan int, 2)
	go func() int { c <- 1; return 1 }()
	go func(k int) (int, any) { c <- k; return k, nil }(2)
	return <-c + <-c
}

func main() {
	fmt.Println(Print(3), two(), recovers(), gos())
	var log []string
	func() { defer func() any { return recover() }(); onlyNil(&log) }()
	fmt.Println(log)
	more()
}
