package main

type Local struct{ n int }

func (v *Local) Set(n int) *Local { v.n = n; return v }

func viaExplicit(e *[6]Local) { (*e)[1].Set(11) }
func viaParen(e *[6]Local)    { (&(*e)[2]).Set(12) }
func viaAddr(e *[6]Local)     { p := &e[3]; p.Set(13) }

func main() {
	var a [6]Local
	viaExplicit(&a)
	viaParen(&a)
	viaAddr(&a)
	println(a[0].n, a[1].n, a[2].n, a[3].n, a[4].n, a[5].n)
}
