package main

import "fmt"

type a[V any] struct{ v V }

func (r *a[V]) get() V  { return r.v }
func (r *a[V]) set(v V) { r.v = v }
func (r a[V]) val() []V { return []V{r.v} }

type all interface {
	get() int
	set(int)
	val() []int
}
type vals interface{ val() []int }

type two[K, V any] struct {
	k K
	v V
}

func (t two[K, V]) both() (K, V) { return t.k, t.v }

type kv interface{ both() (string, int) }

func main() {
	x := &a[int]{1}
	var i all = x
	i.set(4)
	fmt.Println(i.get(), i.val(), x.v)
	var v vals = *x
	fmt.Println(v.val())
	var b kv = two[string, int]{"k", 2}
	fmt.Println(b.both())
	b = &two[string, int]{"p", 3}
	fmt.Println(b.both())
}
