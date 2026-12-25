// An assertion and a type switch to a generic alias's instance, inside a generic whose constraint asks for more.
package main

import "fmt"

type Labeler interface{ Label() string }

type Both interface {
	Labeler
	Size() int
}

type Holder[S Labeler] struct{ Items []S }

func (h *Holder[S]) Text() string {
	t := ""
	for _, v := range h.Items {
		t += v.Label()
	}
	return t
}

type Alias[S Labeler] = Holder[S]

func IsAlias[S Both](v any) bool {
	_, ok := v.(*Alias[S])
	return ok
}

func Kind[S Both](v any) string {
	switch v.(type) {
	case *Alias[S]:
		return "holder"
	}
	return "other"
}

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }

func main() {
	h := &Holder[tag]{Items: []tag{"a"}}
	fmt.Println(IsAlias[tag](h), Kind[tag](h), IsAlias[tag](1), h.Text())
}
