// P3I6: a function that is selected from its own source (E inside a map parameter, and a method called through E) and
// also names the generic interface in its own type parameter list. The holder is a value type at a pointer element.
package main

import "fmt"

type key interface{ Bytes() []byte }

type holder[E key] interface {
	Key() E
}

type smallKey struct{ b []byte }

func (k *smallKey) Bytes() []byte { return k.b }

type vhold struct{ k *smallKey }

func (h vhold) Key() *smallKey { return h.k }

func fill[E key, D holder[E]](dst map[string]E, name string, d D) {
	dst[name] = d.Key()
	fmt.Println(name, dst[name].Bytes(), len(dst))
}

func main() {
	m := map[string]*smallKey{}
	k := &smallKey{b: []byte{1, 2}}
	fill(m, "value holder", vhold{k})
	fmt.Println(m["value holder"] == k)
}
