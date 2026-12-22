package main

import "fmt"

type holder struct{ m map[string]int }

// A range clause that assigns to a map element stores the key, so the key is a copy of the bytes it came from.
func main() {
	b := []byte("foo")

	m := map[string]int{}
	for m[string(b)] = range "abc" {
	}
	b[0] = 'b'
	fmt.Println(m, m["foo"])

	for _, m[string(b)] = range []int{4, 5} {
	}
	b[0] = 'z'
	fmt.Println(m, m["boo"])

	i := 0
	for m[string(b[:i+1])], m["last"] = range [3]int{7, 8, 9} {
		i = min(i+1, 2)
	}
	b[0] = 'y'
	fmt.Println(m)

	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	counts := map[string]int{}
	for counts[string(b)] = range ch {
		b[1]++
	}
	b[1] = 'o'
	fmt.Println(counts)

	h := &holder{map[string]int{}}
	for h.m[string(b)] = range 3 {
	}
	arrays := map[string][2]int{}
	for _, arrays[string(b)] = range [][2]int{{1, 2}, {3, 4}} {
	}
	names := map[int]string{}
	for names[0], names[1] = range map[string]string{"key": "value"} {
	}
	list := []int{0, 0, 0}
	for list[1], list[2] = range list {
	}
	for m[string(b)] = range func(yield func(int) bool) { _ = yield(6) && yield(7) } {
	}
	copy(b, "...")
	fmt.Println(*h, arrays, names, list, m["yoo"])
}
