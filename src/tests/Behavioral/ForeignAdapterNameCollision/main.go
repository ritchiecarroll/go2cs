// Foreign-adapter collision guard: objs.Item reaches two interfaces that share the simple name Object (kinds.Object
// and meta.Object), so the package that records both pairs mints its adapters with the interface's package in the
// name, Itemжkinds_Object and Itemжmeta_Object. A cast in THIS package reuses those foreign adapters, and must spell
// them as the defining package minted them; the collision is a fact about that package's records, never about this
// one's, which hold no record for the pair at all. k8s.io/client-go/dynamic is the real case, casting
// *unstructured.Unstructured to runtime.Object and metav1.Object (CS0426 x7 before the cure). objs.Solo is the
// control: it reaches kinds.Object alone, so its adapter keeps the bare name SoloжObject here too.
package main

import (
	"fmt"

	"ForeignAdapterNameCollision/kinds"
	"ForeignAdapterNameCollision/meta"
	"ForeignAdapterNameCollision/objs"
)

func describe(k kinds.Object, m meta.Object) string {
	return k.Kind() + "/" + m.Name()
}

func main() {
	item := objs.New("Pod", "web")

	// The consumer's own casts, through the defining package's adapters.
	var k kinds.Object = item
	var m meta.Object = item
	fmt.Println(describe(k, m))
	fmt.Println(describe(item, item))

	// The defining package's own casts, for comparison.
	fmt.Println(describe(objs.AsKinds(item), objs.AsMeta(item)))

	// The control: a foreign struct cast to one interface only.
	var s kinds.Object = objs.NewSolo("Node")
	fmt.Println(s.Kind(), objs.SoloAsKinds(objs.NewSolo("Service")).Kind())
}
