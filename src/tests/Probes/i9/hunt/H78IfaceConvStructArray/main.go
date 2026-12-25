package main

import "fmt"

type A struct{ Arr [2]int }

func (a A) First() int { return a.Arr[0] }

type F interface{ First() int }

func take(f F) F { return f }

func main() {
	a := A{[2]int{1, 2}}
	var f F = a
	a.Arr[0] = 10
	fmt.Println("var", f.First())
	b := A{[2]int{1, 2}}
	g := take(b)
	b.Arr[0] = 20
	fmt.Println("arg", g.First())
	c := A{[2]int{1, 2}}
	var e any = c
	c.Arr[0] = 30
	fmt.Println("any", e.(A).Arr[0])
	d := A{[2]int{1, 2}}
	fs := []F{d}
	d.Arr[0] = 40
	fmt.Println("slice", fs[0].First())
	arr := [2]int{1, 2}
	var ea any = arr
	arr[0] = 50
	fmt.Println("array-any", ea)
}
