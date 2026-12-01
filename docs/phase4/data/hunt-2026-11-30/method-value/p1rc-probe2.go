package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

type arr struct{ a [2]int }

func (x arr) First() int { return x.a[0] }

type wrap struct{ node }
type wrapP struct{ *node }

func apply(f func() int) bool { return f() > 0 }
func lhs(b bool) int          { return 1 }
func g() (int, int)           { return 1, 2 }
func fb(a, b int) int         { return a }
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func withSpread(p *node, ok bool) bool {
	return ok && lhs(apply(p.Val)) == fb(g())
}

func stmtSpread(p *node) bool {
	x := lhs(apply(p.Val)) == fb(g())
	return x
}

func promoted(w *wrap) bool {
	return w != nil && apply(w.Val)
}

func promotedP(w wrapP) bool {
	return w.node != nil && apply(w.Val)
}

func tagSwitch(k int, p *node) string {
	switch k {
	case 0:
		return "zero"
	case btoi(apply(p.Val)):
		return "one"
	}
	return "other"
}

func tagSwitchAnd(k int, p *node) string {
	switch k {
	case 0:
		return "zero"
	case btoi(p != nil && apply(p.Val)):
		return "one"
	}
	return "other"
}

func arrayCopy(p *arr) int {
	f := p.First
	p.a[0] = 9
	return f()
}

func arrayCopyAnd(p *arr) (int, bool) {
	var f func() int
	ok := p != nil && keep(&f, p.First)
	p.a[0] = 9
	return f(), ok
}

func keep(dst *func() int, f func() int) bool { *dst = f; return true }

func escLoop(ps []*node) []func() int {
	var fs []func() int
	var f func() int
	for i := 0; i < len(ps) && keep(&f, ps[i].Val); i++ {
		fs = append(fs, f)
	}
	return fs
}

func main() {
	fmt.Println(withSpread(nil, false), stmtSpread(&node{1}), promoted(nil), promotedP(wrapP{}), tagSwitch(0, nil), tagSwitchAnd(1, nil))
	fmt.Println(arrayCopy(&arr{a: [2]int{1, 2}}))
	fmt.Println(arrayCopyAnd(&arr{a: [2]int{1, 2}}))
	for _, f := range escLoop([]*node{{1}, {2}, {3}}) {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
