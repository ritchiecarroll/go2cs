package main

import (
	"fmt"

	"WitnessFuncArgPosition/lib"
)

type pod struct{ name string }

func (p *pod) Kind() string { return "pod:" + p.name }

func mk() (*pod, error) { return &pod{name: "a"}, nil }

func lookup(name string) (*pod, error) { return &pod{name: name}, nil }

func query(name string, limit int) (*pod, error) { return &pod{name: fmt.Sprint(name, limit)}, nil }

func main() {
	fn := lib.ListFunc[*pod](mk)
	fmt.Println(lib.First(fn))
	fmt.Println(lib.First[*pod](mk))
	fmt.Println(lib.Named("named", fn))
	fmt.Println(lib.Twice(fn))
	fmt.Println(lib.First(func() (*pod, error) { return &pod{name: "lit"}, nil }))
	fmt.Println(lib.Lookup(lib.LookupFunc[*pod](lookup)))
	fmt.Println(lib.Query(lib.QueryFunc[*pod](query)))
}
