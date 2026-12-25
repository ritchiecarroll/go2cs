package main

import (
	"fmt"
	"gpt/hub"
	"gpt/lib"
)

type sealer interface{ seal() string }
type own struct{ lib.Sealed }

func (own) seal() string { return "own" }

type value struct{}

func (value) seal() string { return "value" }

type hv struct{ hub.Own }

type gen[T any] struct{ lib.Sealed }

func (gen[T]) seal() string { return "gen" }

type genPlain[T any] struct{ lib.Sealed }
type genOver[T any] struct{ own }
type genPtr[T any] struct {
	*own
	item T
}
type genDual[T any] struct {
	lib.Sealed
	hub.Sealer
	item T
}
type genBeside[T any] struct {
	value
	lib.Sealed
	item T
}
type genMid[T any] struct {
	hub.Own
	lib.Sealed
	item T
}
type genDeep[T any] struct{ gen[T] }
type overGen struct{ gen[int] }

func ask(value any) string {
	if s, ok := value.(sealer); ok {
		return s.seal()
	}
	return "no"
}
func show(name string, v any) { fmt.Println(name, lib.Ask(v), "|", hub.Ask(v), "|", ask(v)) }

func main() {
	v := lib.V{Name: "v"}
	o := own{v}
	h := hub.Own{Sealed: lib.V{Name: "hub"}}
	a, b, c, d, e, f, g, k, l := gen[int]{v}, genPlain[int]{v}, genOver[int]{o}, genPtr[int]{&o, 2}, genDual[int]{v, h, 3}, genBeside[int]{value{}, v, 4}, genMid[int]{h, v, 5}, genDeep[string]{gen[string]{v}}, overGen{gen[int]{v}}
	show("gen", a)
	show("*gen", &a)
	show("plain", b)
	show("*plain", &b)
	show("over", c)
	show("*over", &c)
	show("ptr", d)
	show("*ptr", &d)
	show("dual", e)
	show("*dual", &e)
	show("beside", f)
	show("*beside", &f)
	show("mid", g)
	show("*mid", &g)
	show("deep", k)
	show("*deep", &k)
	show("overGen", l)
	show("*overGen", &l)
}
