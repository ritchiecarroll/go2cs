package main

func Rows(t []struct {
	P pt
	K kind
}) int {
	return len(t)
}

func Use(h interface {
	At() pt
	Do(kind) error
}) error {
	return h.Do(1)
}

type Holder struct{ R interface{ At() pt } }

func Spell(v struct {
	B byte
	A any
}) {
}
