package main

import (
	"fmt"
	"t22/lib2"
	"t22/lib3"
)

type T17 struct {
	lib3.S3
	lib3.MidP
}
type T22 struct {
	*lib2.HoldP
	T17
	lib2.A
}
type Own struct {
	*lib2.HoldP
	lib2.A
}

func (Own) seal() string { return "own" }

type Named struct{ seals }
type seals struct{}

func (seals) seal() string { return "seals" }

type Two struct {
	*lib2.HoldP
	seals
	lib2.A
}
type sealer interface{ seal() string }
func ask(name string, v any) {
	fmt.Println(name, lib2.Show(v))
	if s, ok := v.(sealer); ok {
		fmt.Println(name, s.seal())
	}
	_, ok := v.(interface{ seal() string })
	fmt.Println(name, ok)
}

type Less struct {
	lib3.S3
	lib2.A
}

func main() {
	v := lib2.V1{N: "v"}
	t := T22{&lib2.HoldP{}, T17{}, v}
	fmt.Println("T22", lib2.Show(t))
	fmt.Println("*T22", lib2.Show(&t))
	o := Own{&lib2.HoldP{}, v}
	ask("Own", o)
	ask("*Own", &o)
	w := Two{&lib2.HoldP{}, seals{}, v}
	ask("Two", w)
	ask("*Two", &w)
	ask("Named", Named{})
	ask("T22", t)
	fmt.Println(o.seal(), w.seal(), o.Dec(), w.Dec())
	l := Less{lib3.S3{}, v}
	fmt.Println("Less", lib2.Show(l))
	fmt.Println("*Less", lib2.Show(&l))
}
