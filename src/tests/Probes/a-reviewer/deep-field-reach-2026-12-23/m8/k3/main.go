// Kept: generic interfaces and generic structs on the way.
package main

import (
	"fmt"
	"m8/lib"
)

type Getter[T any] interface {
	Get() T
	Name() string
}
type G[T any] struct{ v T }

func (g G[T]) Get() T       { return g.v }
func (g G[T]) Name() string { return fmt.Sprint("G:", g.v) }

type getWrap[T any] struct{ Getter[T] }
type reachedGeneric struct{ getWrap[int] }
type gen2[T any] struct{ getWrap[T] }
type SB struct{ lib.BoxG[string] }
type SG[T any] struct{ lib.BoxG[T] }

func main() {
	r := reachedGeneric{getWrap[int]{G[int]{5}}}
	var g Getter[int] = r
	fmt.Println("01", r.Get(), r.Name(), g.Get(), g.Name())
	g2 := gen2[string]{getWrap[string]{G[string]{"s"}}}
	var gs Getter[string] = g2
	fmt.Println("02", g2.Get(), g2.Name(), gs.Get(), gs.Name())
	sb := SB{lib.NewBoxG("b", "v")}
	var n lib.Namer = sb
	fmt.Println("03", sb.Name(), sb.V, n.Name())
	sg := SG[int]{lib.NewBoxG("g", 3)}
	n = sg
	fmt.Println("04", sg.Name(), sg.V, n.Name())
}
