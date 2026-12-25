package main

import "fmt"

type grid [2]int
type list []int
type table map[string]int

func main() {
	g := grid{0, 9}
	a := [2]int{0, 9}
	fmt.Println(g == a, a != g, g == [2]int{0, 9}, [2]int{} == g)
	switch g {
	case a:
		fmt.Println("a")
	}
}
