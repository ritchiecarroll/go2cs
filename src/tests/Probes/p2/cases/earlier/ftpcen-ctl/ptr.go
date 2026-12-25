package main

import "fmt"

var _ = fmt.Sprint

func viaPtrInt[P ~*int](p P) int { return *p + 1 }

type pair struct{ A int }

func viaPtrStruct[P ~*pair](p P) int { return (*p).A }

func main2() {
	n := 2
	fmt.Println(viaPtrInt(&n), viaPtrStruct(&pair{A: 5}))
}
