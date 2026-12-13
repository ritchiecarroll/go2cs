// Package typed instantiates decl's generics with elem's pointer (a typed client or an informer). It sees both.
package typed

import (
	"fmt"

	"WitnessDynCrossAssembly/decl"
	"WitnessDynCrossAssembly/elem"
)

func Run() string {
	a, b := "a", "b"
	var s decl.Store[*elem.Cfg]
	s.Add(&elem.Cfg{Name: &a})
	s.Add(&elem.Cfg{Name: &b})
	var any1 any = s
	_, same := any1.(decl.Store[*elem.Cfg])
	var ap decl.Applier[*elem.Cfg]
	c := &elem.Cfg{Name: &a}
	other := &elem.Cfg{Name: &a}
	return fmt.Sprint(ap.Apply(nil), " ", ap.Apply(c), " ", ap.Same(c), " ", ap.Same(other), " ", s.Names(), " ", same, " ",
		decl.Local())
}
