package lib

type Item struct{ Name string }

func (i *Item) Set(s string) { i.Name = s }

type Getter interface{ Get() string }

// A plain constraint, written in place twice.
type Holder[S interface{ Set(string) }] struct{ s []S }

func Hold[S interface{ Set(string) }](s ...S) *Holder[S] { return &Holder[S]{s: s} }

func (h *Holder[S]) All(s string) int {
	for _, x := range h.s {
		x.Set(s)
	}
	return len(h.s)
}
