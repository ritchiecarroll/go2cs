package main

import (
	"fmt"
	"testing"

	"example.com/tb3/ext"
)

type named struct{ testing.TB }

func (named) Name() string { return "named" }

type full struct{ ext.FullTB }
type rec2 struct{ ext.Rec }
type ptrRec struct{ *ext.Rec }
type deep struct{ ptrRec }
type overFull full
type two struct {
	ext.Small
	testing.TB
}

func (t two) Name() string { return "two:" + t.TB.Name() }
func (t two) Helper()      {}

type gen[T testing.TB] struct{ In T }

func (g gen[T]) Name() string { return g.In.Name() }

func each[T testing.TB](ts ...T) (s string) {
	for _, t := range ts {
		s += t.Name() + ","
	}
	return
}

type fuzz struct{ *testing.F }
type tt struct {
	*testing.T
	n string
}

func (t *tt) Name() string { return t.n }

func main() {
	n := named{}
	r := &ext.Rec{TB: n}
	fmt.Println(ext.Take(r))
	fmt.Println(ext.Take(full{r}))
	r2 := &rec2{ext.Rec{TB: n}}
	fmt.Println(ext.Take(r2))
	fmt.Println(ext.Take(deep{ptrRec{r}}))
	of := overFull(full{r})
	fmt.Println(ext.Take(of))
	fmt.Println(two{nil, n}.Name(), testing.TB(two{nil, n}).Name())
	fmt.Println(each(n, n), each[testing.TB](r, two{nil, n}), gen[*ext.Rec]{r}.Name())
	fmt.Println(each(&tt{n: "a"}, &tt{n: "b"}), testing.TB(&tt{n: "c"}).Name())
	local := func(tb testing.TB) string {
		type inner struct {
			testing.TB
			k int
		}
		x := &inner{tb, 1}
		var i testing.TB = x
		_, ok := i.(*inner)
		_, ok2 := i.(ext.FullTB)
		return fmt.Sprint(x.Name(), ok, ok2)
	}
	fmt.Println(local(r))
	an := struct {
		testing.TB
		z int
	}{r, 3}
	fmt.Println(an.Name(), testing.TB(an).Name())
	var a any = of
	_, k1 := a.(testing.TB)
	_, k2 := a.(ext.FullTB)
	a = r2
	_, k3 := a.(interface{ Extra() int })
	fmt.Printf("%v %v %v %T\n", k1, k2, k3, fuzz{})
}
