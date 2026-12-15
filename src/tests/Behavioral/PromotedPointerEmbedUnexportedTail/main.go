package main

import (
	"fmt"

	"PromotedPointerEmbedUnexportedTail/lib"
)

// events is client-go's typed/core/v1 events: a local struct embedding the foreign generic client by POINTER, whose
// List is promoted from the foreign UNEXPORTED value embed.
type events struct{ *lib.Client[string] }

func (e *events) search(prefix string) []string {
	var out []string

	for _, s := range e.List() {
		if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
			out = append(out, s)
		}
	}

	return out
}

type plainHolder struct{ *lib.Plain }

type deepHolder struct{ *lib.Deep }

type openHolder struct{ *lib.Open }

func main() {
	e := events{lib.NewClient[string]("events")}
	e.Add("pod-a")
	e.Add("node-b")
	e.Add("pod-c")
	// The field is read through the embed by name: a promoted FIELD of a generic cross-package embed (`e.Name`) is the
	// generator's, rowed in EmbeddedGenericPromotion.
	fmt.Println(e.Client.Name, e.Count(), e.List(), e.search("pod"))

	// The write went through the pointer: a second holder of the same client sees it.
	other := events{e.Client}
	other.Add("pod-d")
	fmt.Println(e.Count(), other.Count(), e.search("pod"))

	pe := &e
	pe.Add("svc-e")
	fmt.Println(pe.Count(), len(pe.List()))

	p := plainHolder{&lib.Plain{}}
	p.Bump()
	fmt.Println(p.Bump())

	d := deepHolder{&lib.Deep{}}
	d.Bump()
	d.Bump()
	fmt.Println(d.Bump())

	o := openHolder{&lib.Open{}}
	o.Plus(2)
	fmt.Println(o.Plus(3))
}
