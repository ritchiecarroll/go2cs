// A type over another package's struct that holds arrays and exports no field (circl's kyber768.PublicKey): it is copied, assigned
// and made as a zero value with the storage of its arrays.
package main

import (
	"fmt"
	"reflect"

	"ForeignUnexportedArrayWrapper/lib"
)

type Key lib.Key

type Pub lib.Pub

type Mid lib.Mid

type Emb lib.Emb

type Gen lib.Gen[string]

type over Pub

type holder struct {
	k   Key
	p   *Pub
	arr [2]Pub
	m   map[string]Pub
}

func more() {
	var m Mid
	fmt.Println((*lib.Mid)(&m).First())
	var e, e2 Emb
	(*lib.Emb)(&e).Set(3)
	e2 = e
	(*lib.Emb)(&e2).Set(4)
	fmt.Println(lib.Emb(e).Sum(), lib.Emb(e2).Sum(), e == e2)
	var g Gen
	(*lib.Gen[string])(&g).Set("s")
	fmt.Println(lib.Gen[string](g).Get())
	n := new(Pub)
	(*lib.Pub)(n).Set(2)
	h := holder{p: n, m: map[string]Pub{"a": {}}}
	(*lib.Pub)(&h.arr[1]).Set(3)
	h2 := h
	(*lib.Pub)(&h2.arr[1]).Set(4)
	(*lib.Key)(&h2.k).Set(9)
	z := h.m["none"]
	(*lib.Pub)(&z).Set(5)
	fmt.Println((*lib.Pub)(h.p).Sum(), (*lib.Pub)(&h.arr[1]).Sum(), (*lib.Pub)(&h2.arr[1]).Sum(), h.k == h2.k, (*lib.Pub)(&z).Sum(), h.m["a"] == Pub{})
	var o over
	(*lib.Pub)(&o).Set(1)
	fmt.Println((*lib.Pub)(&o).Sum(), Pub(o) == over2(o))
	r := reflect.New(reflect.TypeFor[Pub]()).Interface().(*Pub)
	(*lib.Pub)(r).Set(6)
	fmt.Println((*lib.Pub)(r).Sum())
	fmt.Printf("%T %v\n", z, lib.Key{} == lib.Key(h.k))
}

func over2(o over) Pub { return Pub(o) }

func main() {
	var k Key
	(*lib.Key)(&k).Set(4)
	c := k
	(*lib.Key)(&c).Set(5)
	var p Pub
	(*lib.Pub)(&p).Set(6)
	q := p
	(*lib.Pub)(&q).Set(7)
	fmt.Println((*lib.Key)(&k).Sum(), (*lib.Key)(&c).Sum(), k == c, (*lib.Pub)(&p).Sum(), (*lib.Pub)(&q).Sum(), p == q)
	v := lib.Pub(p)
	(&v).Set(8)
	more()
	fmt.Println(v.Sum(), (*lib.Pub)(&p).Sum(), Pub(v) == p)
}
