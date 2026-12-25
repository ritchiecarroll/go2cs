package main

import "fmt"

func h(n int) int { return n }

func s(x string) string { return x }

func main() {
	fmt.Println(map[int]int{h(2): 3, 2: 6}[2])
	fmt.Println(map[int]int{h(2): h(3), 2: 6}[2])
	fmt.Println(map[int]int{2: h(3), h(2): 5, 7: 1}[2])
	fmt.Println(map[int]int{2: 6, h(2): 3}[2])
	fmt.Println(map[string]string{s("a"): "x", "a": "y"}["a"])
	k := 2
	m := map[int]string{k: "var", 2: "const"}
	fmt.Println(m, len(m))
	fmt.Println(map[any]int{h(1): 1, 1: 2}[1])
	n := map[int][]int{k: {1}, 2: {2}}
	fmt.Println(n)
	p := map[int]*int{k: &k, 2: nil}
	fmt.Println(p[2] == nil)
	fmt.Println(map[int]int{h(2): 3, 2: h(6)}[2])
}
