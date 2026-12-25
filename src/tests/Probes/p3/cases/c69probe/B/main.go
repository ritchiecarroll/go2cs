package main

import (
	"fmt"

	"P3C69B/lib"
)

type Tally struct {
	n int
	s string
}

func (t *Tally) Set(s string) { t.s = s; t.n++ }
func (t *Tally) Get() string  { return fmt.Sprint(t.s, ":", t.n) }

func main() {
	fmt.Println(lib.Cover[Tally]("a"), lib.Low[Tally]("b"), lib.Mixed[Tally]("c"))
	b := lib.Make[Tally]("x", "y")
	b.Put("z")
	fmt.Println(len(b.Items), b.Items[2].Get(), fmt.Sprintf("%T", b))
	var sh lib.Shelf[Tally, *Tally]
	sh.Add("p")
	sh.Add("q")
	fmt.Println(sh.Last, len(sh.Inner.Items))
}
