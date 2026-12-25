package main

import (
	"fmt"
	"runtime"
)

type CA chan [3]int
type PA *[3]int
type SP []*[3]int
type SA [][3]int
type MA map[string][3]int
type MK map[[3]int]bool
type AA [3]int
type ST struct{ A [3]int }
type SM []map[[3]int]bool
type FA func([3]int)
type PM *map[[3]int]bool
type CC chan chan [3]int
type SC []chan [3]int

func must[T any](v any) (s string) {
	defer func() {
		r := recover()
		_, rt := r.(runtime.Error)
		_, ta := r.(*runtime.TypeAssertionError)
		s = fmt.Sprint(r, " | ", rt, ta)
	}()
	return fmt.Sprint(v.(T))
}

func get[T any](m map[string]any, k string) (out T, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	return m[k].(T), nil
}

type Reg[T any] struct{ v any }

func (r Reg[T]) Get() (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	return fmt.Sprint(r.v.(T))
}

func Must[T any](v any) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	return fmt.Sprint(v.(T))
}

func main() {
	var err error
	for _, v := range []any{5, nil, "x", CA(nil)} {
		if _, ok := v.(CA); !ok {
			fmt.Println("CA", must[CA](v), Must[CA](v), Reg[CA]{v}.Get())
		}
		fmt.Println("PA", must[PA](v), Must[PA](v), Reg[PA]{v}.Get())
		fmt.Println("SP", must[SP](v), Must[SP](v), Reg[SP]{v}.Get())
		fmt.Println("SA", must[SA](v))
		fmt.Println("MA", must[MA](v))
		fmt.Println("MK", must[MK](v))
		fmt.Println("AA", must[AA](v))
		fmt.Println("ST", must[ST](v))
		fmt.Println("SM", must[SM](v))
		fmt.Println("FA", must[FA](v))
		fmt.Println("PM", must[PM](v))
		fmt.Println("CC", must[CC](v))
		fmt.Println("SC", must[SC](v))
	}
	fmt.Println(must[[2]int]([2]int{1, 2}), Must[[2]int]([2]int{1, 2}))
	_, err = get[[2]int](map[string]any{"a": [2]int{}}, "a")
	fmt.Println(err)
	_, err = get[CA](map[string]any{"a": 1}, "a")
	fmt.Println(err)
}
