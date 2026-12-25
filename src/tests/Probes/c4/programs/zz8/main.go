package main

import "fmt"

type base interface{ Size() int }
type narrow interface {
	base
	Label() string
	comparable
}
type obj struct{ n int }

func (t *obj) Label() string { return fmt.Sprint("o", t.n) }
func (t *obj) Size() int     { return t.n }

type holder[S narrow] struct{ v S }

func (g holder[S]) Say() string { v := g.v; return v.Label() }

func kind[S interface { Label() string; Size() int; comparable }](v any) string {
	switch x := v.(type) {
	case holder[S]:
		return "h " + x.Say()
	}
	return "no"
}

func main() { fmt.Println(kind[*obj](holder[*obj]{&obj{4}}), kind[*obj](1)) }
