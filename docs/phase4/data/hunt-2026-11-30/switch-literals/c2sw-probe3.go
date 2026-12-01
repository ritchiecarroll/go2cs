package main

import (
	"errors"
	"fmt"
)

type Color int

const (
	Red   Color = 3
	Green Color = 4
)

const big = 3

type Stringer interface{ String() string }

type Name string

func (n Name) String() string { return string(n) }

func classify(v any) string {
	switch v {
	case 3:
		return "int 3"
	case 'a':
		return "rune a"
	case 2.5:
		return "float 2.5"
	case true:
		return "true"
	case "s":
		return "string s"
	case nil:
		return "nil"
	}
	return "other"
}

func ints(v any) string {
	switch v {
	case 1, 2:
		return "one or two"
	case big:
		return "big"
	case int64(7):
		return "int64 seven"
	case uint8(9):
		return "uint8 nine"
	}
	return "other"
}

func colors(v any) string {
	switch v {
	case Red:
		return "red"
	case Green:
		return "green"
	}
	return "other"
}

func named(s Stringer) string {
	switch s {
	case Name("x"):
		return "name x"
	}
	return "other"
}

var errA = errors.New("a")

func errs(err error) string {
	switch err {
	case nil:
		return "nil"
	case errA:
		return "a"
	}
	return "other"
}

func main() {
	fmt.Println(classify(3), classify(int64(3)), classify('a'), classify(2.5), classify(true), classify("s"), classify(nil), classify(uint(3)))
	fmt.Println(ints(1), ints(2), ints(3), ints(int64(7)), ints(7), ints(uint8(9)), ints(9))
	fmt.Println(colors(Red), colors(Green), colors(3), colors(Color(4)))
	fmt.Println(named(Name("x")), named(Name("y")))
	fmt.Println(errs(nil), errs(errA), errs(errors.New("a")))
}
