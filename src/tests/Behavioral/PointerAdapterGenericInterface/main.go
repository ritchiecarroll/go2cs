// Guards the pointer adapter of a local generic struct for a local generic interface over the struct's own type
// parameter, written inside a generic function (client-go tools/cache's NewTypedSharedIndexInformer).
package main

import (
	"fmt"

	"PointerAdapterGenericInterface/cache"
)

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

type svc struct{ name string }

func (s *svc) GetName() string { return "svc " + s.name }

func main() {
	pods := cache.NewTypedInformer[*pod](cache.NewInformer("pods"))
	pods.AddTyped(&pod{name: "a"})
	pods.AddTyped(&pod{name: "b"})
	fmt.Println(pods.Run(), pods.Names(), pods.First().Key())

	svcs := cache.NewTypedInformer[*svc](cache.NewInformer("svcs"))
	svcs.AddTyped(&svc{name: "s1"})
	fmt.Println(svcs.Run(), svcs.Names(), svcs.First().Key())

	nodes := cache.NewValueTypedInformer[*svc](cache.NewInformer("nodes"))
	nodes.AddTyped(&svc{name: "n1"})
	fmt.Println(nodes.Run(), nodes.Names(), nodes.First().Key())

	var i cache.Informer = pods
	fmt.Println(i.Run())
	_, typed := i.(cache.TypedInformer[*pod])
	_, other := i.(cache.TypedInformer[*svc])
	fmt.Println("typed:", typed, other)
}
