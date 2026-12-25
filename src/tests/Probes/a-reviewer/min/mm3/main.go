package main

import "fmt"

type reg struct{ byKind map[int]map[string]int }

func main() {
	r := reg{byKind: map[int]map[string]int{1: {}}}
	r.byKind[1]["x"]++
	r.byKind[1]["x"] += 4
	fmt.Println(r.byKind)
}
