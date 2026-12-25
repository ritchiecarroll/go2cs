// A generic type that only stores its T, over one constraint, built by a function whose constraint has the same method and does not embed it.
package main

import "fmt"

type narrow interface{ Label() string }

type local interface {
	Label() string
	Size() int
}

type MPile[S narrow] struct{ Items []S }

func MTotal[S local](s ...S) *MPile[S] { return &MPile[S]{s} }

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }

func main() {
	p := MTotal(tag("b"), tag("c"))
	var x any = p
	_, ok := x.(*MPile[tag])
	fmt.Println(ok, len(p.Items))
}
