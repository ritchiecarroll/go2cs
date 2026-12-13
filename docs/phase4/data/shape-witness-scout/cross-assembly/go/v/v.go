// Package v closes w's open T twice: over z's pointer (no pair anywhere) and over x's own L (pair placed in x).
package v

import (
	"fmt"

	"WitnessCrossModule/w"
	"WitnessCrossModule/x"
	"WitnessCrossModule/z"
)

func Run() string {
	a := "a"
	var c w.Cache[*z.Cfg]
	c.Put(&z.Cfg{Name: &a})
	var d w.Cache[*x.L]
	d.Put(&x.L{N: "L"})
	_, same := d.Store().(x.Store[*x.L])
	return fmt.Sprint(c.Names(), " ", d.Names(), " ", same)
}
