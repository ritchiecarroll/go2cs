package main

import "fmt"

type s struct{ f int }

// A range clause that assigns writes its target: a buffer read as a string is read again after it.
func view(b []byte) bool {
	s := string(b)
	for _, b[0] = range []byte("xyz") {
	}
	return s == "abc"
}

func hoist(b []byte, more [][]byte) (n int) {
	if string(b) == "abc" {
		n++
	}
	for _, b = range more {
		if string(b) == "def" {
			n += 10
		}
		if string(b) == "abc" {
			n += 100
		}
	}
	return
}

func hoist2(b []byte) (n int) {
	for _, b[0] = range []byte("abz") {
		if string(b) == "abc" {
			n++
		}
		if string(b) == "bbc" {
			n += 10
		}
	}
	return
}

// The variable of an enclosing loop is the target of an inner one.
func main() {
	for i := range 2 {
		for i = range 3 {
		}
		fmt.Println("a", i)
	}
	xs, ys := []int{1, 2}, []int{7, 8, 9}
	for _, n := range xs {
		var x int
		for x, n = range ys {
		}
		fmt.Println("b", x, n)
	}
	for i, n := range xs {
		for i, n = range ys {
			if i == 1 {
				break
			}
		}
		fmt.Println("c", i, n)
	}
	for k, v := range map[string]int{"a": 1} {
		for k, v = range map[string]int{"z": 26} {
		}
		fmt.Println("d", k, v)
	}
	for i, r := range "ab" {
		for i, r = range "xyz" {
		}
		fmt.Println("e", i, r)
	}
	for _, v := range []s{{1}, {2}} {
		for v.f = range 5 {
		}
		fmt.Println("f", v)
	}
	ch := make(chan int, 2)
	ch <- 4
	ch <- 5
	close(ch)
	for v := range xs {
		for v = range ch {
		}
		fmt.Println("g", v)
	}
	seq := func(yield func(int, string) bool) { _ = yield(1, "p") && yield(2, "q") }
	for i, w := range []string{"m"} {
		for i, w = range seq {
		}
		fmt.Println("h", i, w)
	}
	for i := range 2 {
		f := func() int { return i }
		for i = range 3 {
		}
		fmt.Println("i", i, f())
	}
	for _, a := range [2]int{3, 4} {
		for a = range [4]int{} {
		}
		fmt.Println("j", a)
	}
	fmt.Println(view([]byte("abc")))
	fmt.Println(hoist([]byte("abc"), [][]byte{[]byte("def"), []byte("ghi")}))
	fmt.Println(hoist2([]byte("abc")))
}
