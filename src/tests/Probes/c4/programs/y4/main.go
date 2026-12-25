package main

import "fmt"

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

type NumStr interface {
	~int | ~int64 | ~float64
	fmt.Stringer
}
type narrow interface{ String() string }
type pile[S narrow] struct{ items []S }

func (p pile[S]) text() (r string) {
	for _, x := range p.items {
		r += x.String() + ";"
	}
	return
}
func Texts[N NumStr](ns ...N) any { return pile[N]{ns} }

func main() {
	_, ok := Texts(id(1)).(pile[id])
	fmt.Println(ok)
}
