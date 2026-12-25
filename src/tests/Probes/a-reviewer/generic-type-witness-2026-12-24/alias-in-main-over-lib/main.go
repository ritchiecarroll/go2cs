// Package main builds another package's generic type inside its own generic, by its name and through its own alias.
package main

import (
	"fmt"

	"wa5/lib"
)

type tag string

func (t tag) Label() string { return string(t) }
func (t tag) Size() int     { return len(t) }

type mine[S lib.Labeler] = lib.Holder[S]

func direct[S lib.Both](x S) any { return &lib.Holder[S]{Items: []S{x}} }
func via[S lib.Both](x S) any    { return &mine[S]{Items: []S{x}} }

func main() {
	d, v := direct(tag("d")), via(tag("v"))
	_, okD := d.(*lib.Holder[tag])
	_, okV := v.(*lib.Holder[tag])
	fmt.Println(okD, okV, d.(*lib.Holder[tag]).Text(), v.(*lib.Holder[tag]).Text())
}
