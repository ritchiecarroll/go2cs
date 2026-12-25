package main

import "fmt"

func main() {
	b := []byte("k1")
	m := map[string]int{}
	for m[string(b)] = range []int{5, 6} {
	}
	b[1] = '2'
	fmt.Println(m)
}
