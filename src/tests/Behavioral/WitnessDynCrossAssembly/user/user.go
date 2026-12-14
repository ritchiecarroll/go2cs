// Package user closes holder's open T twice: over elem's pointer (no pair anywhere) and over decl's own L (pair
// placed in decl).
package user

import (
	"fmt"

	"WitnessDynCrossAssembly/decl"
	"WitnessDynCrossAssembly/elem"
	"WitnessDynCrossAssembly/holder"
)

func Run() string {
	a := "a"
	var c holder.Cache[*elem.Cfg]
	c.Put(&elem.Cfg{Name: &a})
	var d holder.Cache[*decl.L]
	d.Put(&decl.L{N: "L"})
	_, same := d.Store().(decl.Store[*decl.L])
	return fmt.Sprint(c.Names(), " ", d.Names(), " ", same)
}
