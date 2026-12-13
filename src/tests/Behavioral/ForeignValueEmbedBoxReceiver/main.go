package main

import (
	"fmt"

	"ForeignValueEmbedBoxReceiver/api"
	"ForeignValueEmbedBoxReceiver/meta"
)

// Each value below is converted to an interface OUTSIDE the package that declares its struct, and
// each interface method is promoted through a value-embedded struct from a third package.
// GetObjectKind (meta.TypeMeta) and String (bytes.Buffer) have heap-box receivers; Kind has a
// pointer receiver that does not escape; Describe (meta.Label) has a value receiver.

func show(o meta.Object) {
	fmt.Println("kind:", o.GetObjectKind().Kind())
}

func both(o meta.KindedObject) {
	fmt.Println("both:", o.GetObjectKind().Kind(), o.Kind())
}

func describe(d meta.Describer) {
	fmt.Println(d.Describe())
}

func main() {
	p := &api.Pod{TypeMeta: meta.TypeMeta{K: "Pod"}, Name: "web"}
	show(p)
	both(p)

	// The returned ObjectKind is the embedded TypeMeta itself, so a write through it is seen by p.
	p.GetObjectKind().(*meta.TypeMeta).K = "Pod2"
	fmt.Println(p.Kind(), p.Name)

	b := &api.Buf{}
	b.WriteString("hello")
	var s fmt.Stringer = b
	fmt.Println(s.String(), b.Len())

	t := &api.Tagged{Label: meta.Label{Text: "x"}, N: 3}
	describe(t)
	describe(*t)

	// M through the box: the embed's M, never the named field's.
	pr := &api.Pair{X: &meta.X{V: "named"}, E: &meta.E{V: "embed"}}
	var m meta.Mer = pr
	fmt.Println(m.M(), meta.Last == any(pr.E), pr.X.M())
}
