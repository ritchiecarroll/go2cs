package main

import "fmt"

type labeler interface{ Label() string }
type both interface {
	labeler
	Size() int
}
type narrow interface {
	both
	Label() string
}
type arr [2]int

func (t arr) Label() string { return fmt.Sprint("a", t[0], t[1]) }
func (t arr) Size() int     { return t[0] }

func keep[S narrow](v S, change func(*S)) string {
	w := v
	change(&w)
	return v.Label() + w.Label()
}

func main() {
	fmt.Println(keep(arr{4, 5}, func(p *arr) { p[0] = 9 }))
}
