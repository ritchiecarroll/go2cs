// Package y instantiates x's generics with z's pointer (a typed client or an informer). It sees both.
package y

import (
	"fmt"

	"WitnessCrossModule/x"
	"WitnessCrossModule/z"
)

func Run() string {
	a, b := "a", "b"
	var s x.Store[*z.Cfg]
	s.Add(&z.Cfg{Name: &a})
	s.Add(&z.Cfg{Name: &b})
	var any1 any = s
	_, same := any1.(x.Store[*z.Cfg])
	var ap x.Applier[*z.Cfg]
	c := &z.Cfg{Name: &a}
	return fmt.Sprint(ap.Apply(nil), " ", ap.Apply(c), " ", ap.Same(c), " ", ap.Same(&z.Cfg{Name: &a}), " ", s.Names(), " ", same, " ", x.Local())
}
