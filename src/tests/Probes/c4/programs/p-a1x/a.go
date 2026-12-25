package main

import "fmt"

func main() {
	for _, v := range []any{Mk(), mk(), *P(), V} {
		s, ok := v.(struct {
			A *struct{ X int }
			B map[string]struct{ Y []struct{ Z int } }
			I interface{ Do() struct{ W int } }
			F func(struct{ X int }) struct{ W int }
		})
		fmt.Println(ok, s.A.X, s.B, s.I == nil, s.F(struct{ X int }{5}).W)
	}
	p, ok := any(P()).(*struct {
		A *struct{ X int }
		B map[string]struct{ Y []struct{ Z int } }
		I interface{ Do() struct{ W int } }
		F func(struct{ X int }) struct{ W int }
	})
	_ = p
	_ = ok
}
