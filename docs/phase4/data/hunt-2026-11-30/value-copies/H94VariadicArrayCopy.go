package main

import "fmt"

type S struct{ A [2]int }

func modArr(xs ...[2]int) { xs[0][0] = -1 }
func modS(xs ...S)        { xs[0].A[0] = -2 }
func anyArgs(xs ...any)   { _ = xs }

func main() {
	a := [2]int{1, 2}
	modArr(a)
	fmt.Println(a)
	s := S{[2]int{1, 2}}
	modS(s)
	fmt.Println(s)
	modS(s, s)
	fmt.Println(s)
	sl := [][2]int{{5, 6}}
	modArr(sl...)
	fmt.Println(sl)
	anyArgs(a)
	fmt.Println(a)
}
