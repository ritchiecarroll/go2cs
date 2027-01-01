package main

import (
	"fmt"

	"SealedInterfaceThroughEmbed/lib"
	"SealedInterfaceThroughEmbed/mid"
)

// A struct with no name meets the interfaces of the types it embeds as a named one does.
var packaged = struct {
	lib.V
	size int
}{lib.V{Name: "packaged"}, 1}

// A second name for a struct with none.
type aliased = struct {
	*lib.V
	key string
}

type holdsUnnamed struct {
	Field struct{ lib.V }
	List  []struct{ *lib.Counter }
}

func unnamed(v lib.V) {
	show("struct{ V }", struct{ lib.V }{v})
	show("*struct{ V }", &struct{ lib.V }{v})
	show("struct{ *V }", struct{ *lib.V }{&v})
	show("struct{ M; V }", struct {
		lib.M
		lib.V
	}{V: v})
	show("struct{ M }", struct{ lib.M }{})
	show("struct{ byValue }", struct{ byValue }{byValue{v}})
	show("struct{ mid.Mid }", &struct{ mid.Mid }{mid.Mid{V: v}})

	// Counter's methods are by pointer.
	show("struct{ Counter }", struct{ lib.Counter }{})
	counted := &struct{ lib.Counter }{}
	show("*struct{ Counter }", counted)
	fmt.Println(counted.Count)

	show("packaged", packaged)
	show("*packaged", &packaged)
	h := holdsUnnamed{List: []struct{ *lib.Counter }{{&lib.Counter{Count: 5}}}}
	h.Field.Name = "field"
	show("field", h.Field)
	show("*field", &h.Field)
	show("element", h.List[0])
	fmt.Println(h.List[0].Count)

	local := struct {
		extra
		n int
	}{extra{v}, 1}
	show("local", local)
	show("*local", &local)
	show("aliased", aliased{&v, "k"})
	show("*aliased", &aliased{&v, "k"})
	show("nothing", struct{ n int }{1})
	unnamedOver("text", v)
	unnamedOver([]int{1}, v)
}

// unnamedOver writes such a struct over its type parameter.
func unnamedOver[E any](e E, v lib.V) {
	show("struct{ V; E }", struct {
		lib.V
		e E
	}{v, e})
	counted := &struct {
		lib.Counter
		e []E
	}{e: []E{e}}
	show("*struct{ Counter; []E }", counted)
	fmt.Println(counted.Count)
	show("no embed", struct {
		v lib.V
		e E
	}{v, e})
}
