package main

import "fmt"

type T struct{ n int }

func (t T) sum(arr [2]int) int   { arr[0] = 9; return arr[0] + t.n }
func (t *T) fill(arr [2]int) int { arr[1] = 7; return arr[1] }

func main() {
	arr := [2]int{1, 2}
	fmt.Println(T.sum(T{1}, arr), arr)
	fmt.Println((*T).fill(&T{1}, arr), arr)
	f := T.sum
	fmt.Println(f(T{1}, arr), arr)
}
