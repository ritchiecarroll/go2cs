// Package chained: a method promoted through hidden fields of two other packages.
package chained

import (
	"fmt"

	"BoundPastHiddenEmbed/chained/lib"
)

type D interface{ Decode() string }
type own struct{ lib.Chain }

// Run runs it.
func Run() {
	c := lib.New("a")
	fmt.Println(c.Decode())
	var d D = c
	fmt.Println(d.Decode())
	o := own{c}
	fmt.Println(o.Decode())
	d = &o
	fmt.Println(d.Decode())
	f := c.Decode
	fmt.Println(f(), lib.Chain.Decode(c))
	var dc lib.DeepChain
	fmt.Println(dc.Up(), dc.Up(), dc.At())
	var u interface{ Up() int } = &dc
	fmt.Println(u.Up(), dc.At())
	p := lib.NewP(5)
	fmt.Println(p.Up(), p.At())
	u = p
	fmt.Println(u.Up(), p.At())
	var a any = c
	_, ok := a.(D)
	fmt.Println(ok)
}
