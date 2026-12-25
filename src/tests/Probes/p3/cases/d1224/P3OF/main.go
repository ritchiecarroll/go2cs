// Exported declarations and package variables beside an assertion through a pointer.
package main

import "fmt"

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

var Exp = struct{ J int }{1}
var Exp2 struct{ J2 int }
var pv = struct{ N int }{2}
var pm = map[string]struct{ N int }{"a": {3}}
var ps = []*struct{ N int }{{4}}
var pf = func() any { return &struct{ N int }{5} }
var pa = [2]*struct{ N int }{{6}, nil}
var Pp = &pv
var pq any = &struct{ Q int }{7}
var pr, ps2 = &struct{ R int }{8}, struct{ R int }{9}

func Take(p *struct{ T int }) any { return p }

type Gen[E any] struct {
	P    *struct{ N int }
	Rows []struct{ N int }
	E    E
}

type Tree struct{ Kids []*struct{ Name string } }

type I interface{ Get() *struct{ N int } }

type impl struct{}

func (impl) Get() *struct{ N int } { return &struct{ N int }{10} }

func askJ(a any) bool  { _, ok := a.(*struct{ J int }); return ok }
func askJ2(a any) bool { _, ok := a.(*struct{ J2 int }); return ok }
func askN(a any) int {
	if p, ok := a.(*struct{ N int }); ok && p != nil {
		return p.N
	}
	return -1
}
func askQ(a any) bool { _, ok := a.(*struct{ Q int }); return ok }
func askR(a any) bool { _, ok := a.(*struct{ R int }); return ok }
func askT(a any) bool { _, ok := a.(*struct{ T int }); return ok }
func askName(a any) string {
	if p, ok := a.(*struct{ Name string }); ok {
		return p.Name
	}
	return "-"
}

func main() {
	line(1, askJ(&Exp), askJ2(&Exp2), askJ(&Exp2), Exp.J, Exp2.J2)
	m := pm["a"]
	line(2, askN(&pv), askN(&m), askN(ps[0]), askN(pf()), askN(pa[0]), askN(pa[1]), askN(Pp), pv == m)
	line(3, askQ(pq), askR(pr), askR(&ps2), askT(Take(&struct{ T int }{})), askT(Take(nil)))
	g := Gen[string]{P: &struct{ N int }{11}, Rows: []struct{ N int }{{12}}}
	line(4, askN(g.P), askN(&g.Rows[0]), askN(I(impl{}).Get()))
	t := Tree{Kids: []*struct{ Name string }{{"k"}}}
	line(5, askName(t.Kids[0]), askName(&struct{ Name string }{"n"}))
}
