package lib

type Item struct{ Name string }

func (i *Item) Set(s string)  { i.Name = s }
func (i *Item) Label() string { return i.Name }

type Setter interface{ Set(string) }

type Both interface {
	Setter
	Label() string
}

type Holder[S Setter] struct{ s []S }

// A constructor under a narrower constraint than its type's.
func Hold[S Both](s ...S) *Holder[S] { return &Holder[S]{s: s} }

func (h *Holder[S]) All(s string) int {
	for _, x := range h.s {
		x.Set(s)
	}
	return len(h.s)
}
