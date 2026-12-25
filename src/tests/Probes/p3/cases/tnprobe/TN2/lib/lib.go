package lib

type Item struct{ S string }

func (i *Item) Set(s string) { i.S = s }

type Setter[T any] interface {
	*T
	Set(string)
}

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ V T }

type Box[T any, PT Setter[T]] struct{ Items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.Items = append(b.Items, v)
}

type List[T any, PT Setter[T]] []T

func Made() any { return Box[Item, *Item]{} }
