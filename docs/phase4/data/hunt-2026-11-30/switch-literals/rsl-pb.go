package main

import (
	"errors"
	"fmt"
)

type Num interface{ ~int | ~int64 | ~float64 }

type Level int

const (
	Low  Level = 1
	High Level = 2
)

type Shape interface{ Area() float64 }

type Sq struct{ s float64 }

func (q Sq) Area() float64 { return q.s * q.s }

var unit = Sq{1}

var ErrA = errors.New("a")

func gen[T Num](v T) string {
	switch v {
	case 1:
		return "one"
	case 2, 3:
		return "two or three"
	}
	return "other"
}

func genStr[S ~string](s S) string {
	switch s {
	case "a":
		return "is a"
	case "b" + "c":
		return "is bc"
	}
	return "other"
}

func genCmp[T comparable](v, w T) string {
	switch v {
	case w:
		return "same"
	}
	return "diff"
}

func tagless[T Num](v T) string {
	switch {
	case v == 1:
		return "one"
	case v != 2 && v == 3:
		return "three"
	}
	return "other"
}

func named(v any) string {
	switch v {
	case Low:
		return "low"
	case High, 2:
		return "high or int 2"
	case unit:
		return "unit"
	}
	return "none"
}

func iface(s Shape, err error) string {
	switch s {
	case unit:
		return "unit"
	case nil:
		return "nil shape"
	}
	switch err {
	case ErrA:
		return "A"
	case nil:
		return "nil err"
	}
	return "none"
}

func main() {
	fmt.Println(gen(1), gen(int64(2)), gen(3.0), gen(Level(1)), gen(4))
	fmt.Println(genStr("a"), genStr("bc"), genStr("z"), genCmp(1, 1), genCmp("a", "b"))
	fmt.Println(tagless(1), tagless(3.0), tagless(int64(2)))
	fmt.Println(named(Low), named(1), named(High), named(2), named(Level(2)), named(unit), named(Sq{2}))
	fmt.Println(iface(unit, nil), iface(nil, nil), iface(Sq{3}, ErrA), iface(Sq{3}, nil), iface(Sq{3}, errors.New("b")))
}
