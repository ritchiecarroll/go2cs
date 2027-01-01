package whose

import (
	"fmt"

	"ForeignPromotionAtRunTime/whose/a"
	"ForeignPromotionAtRunTime/whose/b"
	"ForeignPromotionAtRunTime/whose/c"
)

// Below a struct of a third package that has both methods v, and that package's own values.
type OverU struct{ c.U }
type OverUP struct{ *c.U }
type OverH struct{ c.H }
type OverOver struct{ OverU }
type Beside struct {
	a.T
	b.W
}

func askV(n string, v any) {
	for _, f := range []func(any) string{a.Variadic, b.Variadic} {
		func() {
			defer func() {
				if recover() != nil {
					fmt.Println(n, "panic")
				}
			}()
			fmt.Println(n, "-", f(v))
		}()
	}
}

func variadic() {
	i, p := b.T{}, &b.P{}
	u := c.U{I: i, W: i}
	askV("c.U", u)
	askV("&c.U", &c.U{I: p, W: p})
	askV("OverU", OverU{u})
	askV("&OverU", &OverU{c.U{I: p, W: p}})
	askV("OverU nil", OverU{})
	askV("OverUP", OverUP{&u})
	askV("&OverUP", &OverUP{&u})
	askV("OverUP nil", OverUP{})
	askV("OverOver", OverOver{OverU{u}})
	askV("&OverOver", &OverOver{OverU{u}})
	askV("c.H", c.H{i})
	askV("&c.H", &c.H{p})
	askV("OverH", OverH{c.H{p}})
	askV("&OverH", &OverH{c.H{i}})
	askV("OverH nil", &OverH{})
	askV("Beside", Beside{W: i})
	askV("&Beside", &Beside{W: p})
	askV("no name", struct{ c.U }{u})
	askV("&no name", &struct{ *c.U }{&u})
}
