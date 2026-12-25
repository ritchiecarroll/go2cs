package main

import "fmt"

type grid [2]int
type board grid

func main() {
	b := board{1, 2}
	fmt.Println(grid(b), board(grid{3, 4}), [2]int(b), board([2]int{5, 6}))
	fmt.Println([]board{{1, 2}, {}}, map[string]board{"a": {1}}, [1]board{{7, 8}}, []*board{{1, 1}}[0][1])
}
