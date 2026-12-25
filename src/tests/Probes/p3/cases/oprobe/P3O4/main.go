// Review probe: a struct field named nil set by key where a local is named nil too.
package main

import "fmt"

type rec struct {
	nil  int
	true bool
	v    string
}

type wrap struct {
	rec
	inner rec
	list  []rec
	byKey map[string]rec
}

func keys() string {
	nil := 3
	r := rec{nil: nil, true: true, v: "k"}
	p := &rec{nil: nil + 1}
	w := wrap{rec: rec{nil: 1}, inner: rec{nil: nil}, list: []rec{{nil: 5}, {nil: nil}}, byKey: map[string]rec{"k": {nil: 6}}}
	anon := struct{ nil, other int }{nil: nil, other: 1}
	return fmt.Sprint(r.nil, r.true, r.v, p.nil, w.nil, w.inner.nil, w.list[0].nil, w.list[1].nil, w.byKey["k"].nil, anon.nil)
}

func param(nil int) rec { return rec{nil: nil} }

func main() {
	fmt.Println(keys(), param(8).nil)
}
