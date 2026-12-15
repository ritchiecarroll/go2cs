package main

import (
	"fmt"
	"strings"

	"WitnessForeignCarrierAlias/cache"
	"WitnessForeignCarrierAlias/lib"
)

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

// An alias of another package's witness carrier, as client-go's informers declare one per resource
// (`type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*v1.Pod]`): its C# form names the witness too.
type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*pod]

// An alias that nests another package's generic, instantiated at this package's type, inside a second one.
type PodBoxes = lib.Pair[int, lib.Box[*pod]]

func main() {
	inf := &cache.TypedInformer[*pod]{}

	// The carrier converted to the interface in this package, by value (through the alias) and by pointer.
	inf.AddTypedEventHandler(PodHandlerFuncs{
		AddFunc:    func(obj *pod) { fmt.Println("value add", obj.GetName()) },
		DeleteFunc: func(obj *pod) { fmt.Println("value delete", obj.GetName()) },
	})
	inf.AddTypedEventHandler(&cache.TypedResourceEventHandlerFuncs[*pod]{
		AddFunc: func(obj *pod) { fmt.Println("pointer add", obj.GetName()) },
	})

	inf.Add(&pod{name: "a"})
	fmt.Println("keys", strings.Join(inf.Delete(&pod{name: "b"}), ","))

	boxes := PodBoxes{Key: 1, Value: lib.Box[*pod]{Value: &pod{name: "c"}}}
	fmt.Println("boxes", boxes.Key, boxes.Value.Value.GetName())
}
