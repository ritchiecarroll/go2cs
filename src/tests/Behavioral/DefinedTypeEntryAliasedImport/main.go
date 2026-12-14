// DefinedTypeEntryAliasedImport guards the method set entries of a defined type over another package's struct when the
// declaring file imports that package under an alias and calls none of its methods (k8s.io/api/core/v1's
// `type List metav1.List`): the entries call the promoted methods in extension form, which needs the namespace of each
// method's package, the struct's and a third package's alike.
package main

import (
	"fmt"
	"reflect"

	"DefinedTypeEntryAliasedImport/inner"
)

type versioned interface {
	GetResourceVersion() string
	SetResourceVersion(string)
}

type counted interface {
	Inc() int
	Value() int
}

func main() {
	l := List{Items: []string{"a", "b"}}
	l.Counter = &inner.Counter{}

	var v versioned = &l
	v.SetResourceVersion("42")
	fmt.Println(v.GetResourceVersion(), l.Describe(), len(l.Items))

	l.SetKind("PodList")
	fmt.Println(l.GetKind(), l.Bump(), l.Bump())

	var c counted = &l
	c.Inc()
	c.Inc()
	fmt.Println(c.Value(), l.N)

	t := reflect.TypeOf(&l)
	for i := 0; i < t.NumMethod(); i++ {
		fmt.Println(t.Method(i).Name)
	}
}
