package main

import "fmt"

type key interface{ Bytes() []byte }
type priv struct{ b []byte }

func (p *priv) Bytes() []byte { return p.b }

type cipher[K key] interface{ Seal(K) string }
type c1 struct{}

func (c1) Seal(p *priv) string { return string(p.Bytes()) }

func zero[T fmt.Stringer](xs []T) any {
	var z T
	return z
}

type s1 struct{}

func (*s1) String() string { return "s1" }

func main() {
	var c cipher[*priv] = c1{}
	fmt.Println(c.Seal(&priv{[]byte("ok")}))
	fmt.Println(zero([]*s1{}) == nil)
}
