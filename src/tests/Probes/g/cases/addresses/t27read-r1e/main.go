package main

type Local struct{ n int }

func (v *Local) Bump(k int) { v.n += k }

func bump(e *[3]Local)     { e[0].Bump(5); e[2].Bump(7) }
func bumpPP(e **[3]Local)  { (*e)[1].Bump(6) }
func bumpRange(e *[3]Local) {
	for i := range e {
		e[i].Bump(100)
	}
}

func main() {
	var a [3]Local
	bump(&a)
	pa := &a
	bumpPP(&pa)
	bumpRange(&a)
	println(a[0].n, a[1].n, a[2].n)
}
