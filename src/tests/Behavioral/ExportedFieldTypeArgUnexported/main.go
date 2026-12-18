package main

import (
	"fmt"

	"ExportedFieldTypeArgUnexported/lib"
)

// pod and kind are unexported; every exported declaration below names them only as a TYPE ARGUMENT.
type pod struct{ name string }

type kind int

// item is reached only through an exported function's signature, which was already served: the control.
type item struct{ name string }

// pair is this package's own generic struct.
type pair[K, V any] struct {
	Key K
	Val V
}

// Outer is exported and EMBEDS another package's generic struct at a pointer to an unexported type
// (client-go's shape: an exported lister embedding a generic indexer over its own resource).
type Outer struct{ lib.Box[*pod] }

// Fields names the unexported types as type arguments of exported fields, directly and inside composites.
type Fields struct {
	Pods  lib.Box[*pod]
	Kinds []lib.Box[kind]
	ByKey map[string]pair[kind, *pod]
	Local pair[pod, kind]
}

// Default is an exported variable of such an instantiation.
var Default lib.Box[kind]

// Make is an exported function returning one.
func Make() lib.Box[item] { return lib.Box[item]{Tag: "made"} }

func main() {
	var o Outer
	o.Put(&pod{"a"})
	o.Put(&pod{"b"})
	// The field is read through the embed by name: a promoted FIELD of a cross-package generic embed (`o.Tag`) is
	// the generator's, rowed in EmbeddedGenericPromotion.
	fmt.Println(o.Len(), o.At(1).name, o.Box.Tag == "")

	f := Fields{ByKey: map[string]pair[kind, *pod]{}}
	f.Pods.Put(&pod{"c"})
	f.Kinds = append(f.Kinds, lib.Box[kind]{Tag: "k"})
	f.Kinds[0].Put(kind(7))
	f.ByKey["x"] = pair[kind, *pod]{Key: 3, Val: &pod{"d"}}
	f.Local = pair[pod, kind]{Key: pod{"e"}, Val: 9}
	fmt.Println(f.Pods.At(0).name, f.Kinds[0].At(0), f.ByKey["x"].Val.name, f.Local.Key.name, f.Local.Val)

	Default.Put(kind(4))
	m := Make()
	m.Put(item{"f"})
	fmt.Println(Default.Len(), m.Tag, m.At(0).name)
}
