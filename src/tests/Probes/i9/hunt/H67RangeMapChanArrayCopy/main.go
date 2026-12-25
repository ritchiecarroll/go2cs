package main

import (
	"fmt"
	"sort"
)

func main() {
	m := map[string][2]int{"a": {1, 2}, "b": {3, 4}}
	for _, v := range m {
		v[0] = 100
	}
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, m[k])
	}
	ch := make(chan [2]int, 1)
	src := [2]int{5, 6}
	ch <- src
	close(ch)
	for v := range ch {
		v[1] = 0
		fmt.Println(v, src)
	}
	anys := []any{[2]int{7, 8}}
	for _, a := range anys {
		arr := a.([2]int)
		arr[0] = -7
	}
	fmt.Println(anys)
	ma := map[string]any{"k": [1]int{1}}
	x := ma["k"].([1]int)
	x[0] = 2
	fmt.Println(ma)
}
