package main

import "fmt"

type rec struct {
	nil int
	b   string
}
type list[T any] []T
type dict[K comparable, V any] map[K]V
type arr[T any] [2]T
type nest[T any] []list[T]
type ptrs[T any] []*T
type wrap[T any] struct{ v T }
type both[A, B any] struct {
	nil A
	b   B
}
type swapped[A, B any] []both[B, A]
type T struct{ nil string }
type alias = list[rec]
type deep = dict[string, list[*rec]]

func gen[T any](v T) both[T, int] { return both[T, int]{nil: v, b: 1} }

func genlist[T any](v T) list[both[T, T]] { return list[both[T, T]]{{nil: v}, {b: v}} }

func main() {
	fmt.Println(list[rec]{{nil: 1}, {b: "x"}}, alias{{nil: 2, b: "y"}})
	fmt.Println(dict[string, rec]{"a": {nil: 3}}, dict[rec, rec]{{nil: 4}: {nil: 5}})
	fmt.Println(arr[rec]{{nil: 6}, 1: {nil: 7}}, nest[rec]{{{nil: 8}}, nil, {{b: "z"}}})
	p := ptrs[rec]{{nil: 9}, nil}
	fmt.Println(*p[0], p[1] == nil, len(p))
	fmt.Println(swapped[int, string]{{nil: "s", b: 10}}, list[T]{{nil: "t"}})
	d := deep{"k": {{nil: 11}, nil}}
	fmt.Println(*d["k"][0], d["k"][1] == nil, d["none"] == nil)
	fmt.Println(gen("g"), genlist(12), wrap[rec]{v: rec{nil: 13}}, wrap[list[rec]]{list[rec]{{nil: 14}}})
	fmt.Println([]struct{ nil, c int }{{nil: 15}}, map[string]struct{ nil *int }{"e": {nil: nil}})
	m := dict[any, *rec]{nil: {nil: 16}, 1: nil}
	fmt.Println(m[nil].nil, m[1] == nil, len(m))
	{
		nil := 17
		fmt.Println(list[rec]{{nil: nil}}, dict[int, int]{nil: nil}, list[int]{nil})
	}
}
