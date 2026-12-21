package main

import (
	"fmt"

	"ForeignAliasPointerEmbed/impl"
)

// An embedded field takes the ALIAS name when its type is spelled through an alias: W's field is IB, not
// Box. The promoted pointer methods still come from impl.Box[int].
type IB = impl.Box[int]

type IP = impl.Plain

type Getter interface{ Get() int }

type Setter interface{ Set(int) }

type Valer interface{ Val() int }

// Pointer embeds through an alias of a generic and of a non-generic foreign struct.
type W struct{ *IB }

type WP struct{ *IP }

// Value embeds through the same aliases.
type WV struct{ IB }

type WPV struct{ IP }

// Controls: the same embeds spelled without an alias.
type WV0 struct{ impl.Box[int] }

type WPV0 struct{ impl.Plain }

func main() {
	w := W{&IB{V: 2}}
	var g Getter = w
	var s Setter = w
	s.Set(6)
	fmt.Println(g.Get(), w.Get(), w.Self().V, w.V, w.Val(), w.IB.V)

	wp := WP{&IP{N: 3}}
	var gp Getter = wp
	var sp Setter = wp
	var vp Valer = wp
	sp.Set(7)
	fmt.Println(gp.Get(), vp.Val(), wp.N)

	wv := &WV{}
	var sv Setter = wv
	var gv Getter = wv
	sv.Set(9)
	fmt.Println(gv.Get(), wv.Val(), wv.V)

	wpv := &WPV{}
	var spv Setter = wpv
	var vpv Valer = *wpv
	spv.Set(4)
	fmt.Println(wpv.Get(), vpv.Val(), wpv.N)

	wv0 := &WV0{}
	var sv0 Setter = wv0
	var vv0 Valer = wv0
	sv0.Set(5)
	wpv0 := &WPV0{}
	var spv0 Setter = wpv0
	var vpv0 Valer = wpv0
	spv0.Set(8)
	fmt.Println(vv0.Val(), wv0.Get(), vpv0.Val(), wpv0.Get())

	reexportArm()
}
