package main

import (
	"fmt"

	"P3F1/lib"
)

type local struct{ n int }

func show(a lib.Agg) { fmt.Printf("%s %v %s\n", a.Mark(), a, lib.Kind(a)) }

func showT(a lib.Agg) { fmt.Printf("%s %T %v %s\n", a.Mark(), a, a, lib.Kind(a)) }

func ret() lib.Agg { return lib.Any1[bool]{V: true} }

func main() {
	var h lib.Agg = lib.Hist[int64]{Count: 3}
	showT(h)
	_, ok := h.(lib.Hist[int64])
	_, no := h.(lib.Hist[float64])
	fmt.Println(ok, no, h == lib.Agg(lib.Hist[int64]{Count: 3}), h == lib.Agg(lib.Hist[int64]{Count: 4}))
	showT(lib.Any1[string]{V: "s"})
	show(lib.Any1[[]string]{V: []string{"a", "b"}})
	show(lib.Any1[map[string]int]{V: map[string]int{"k": 1}})
	show(lib.Any1[local]{V: local{2}})
	show(lib.Any1[*local]{V: nil})
	show(lib.Any1[func(string) int]{})
	show(lib.Any1[struct{ X string }]{})
	show(lib.Any1[lib.Hist[float64]]{V: lib.Hist[float64]{Count: 1.5}})
	show(lib.Any1[any]{V: 7})
	show(lib.Any1[[2]string]{V: [2]string{"x", "y"}})
	showT(lib.KV[string, int]{Key: "k", Val: 1})
	show(lib.KV[local, []byte]{Key: local{1}})
	show(ret())
	list := []lib.Agg{lib.Hist[float64]{Count: 2.5}, lib.Any1[int]{V: 1}}
	m := map[string]lib.Agg{"a": lib.Any1[uint8]{V: 9}}
	ch := make(chan lib.Agg, 1)
	ch <- lib.Any1[rune]{V: 'x'}
	list = append(list, lib.Any1[float32]{V: 1.5}, <-ch, m["a"])
	for _, a := range list {
		show(a)
	}
	type holder struct{ a lib.Agg }
	hd := holder{lib.Any1[int16]{V: 5}}
	hk := holder{a: lib.Any1[int8]{V: 6}}
	show(hd.a)
	show(hk.a)
	var sw lib.Agg = lib.Any1[string]{V: "sw"}
	switch v := sw.(type) {
	case lib.Any1[int]:
		fmt.Println("int", v.V)
	case lib.Any1[string]:
		fmt.Println("string", v.V)
	}
}
