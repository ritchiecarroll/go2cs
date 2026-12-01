package main

import "fmt"

type T struct{ n int }

func bump(p *int) int { *p += 10; return *p }

func show(vs ...any) { fmt.Println(vs...) }

func pick[E any](a, b E) (E, E) {
	var x, y E = a, b
	var z, w E
	_, _ = z, w
	return y, x
}

func main() {
	x := 1
	var a, b = x, bump(&x)
	var c, d = bump(&x), x
	show(a, b, c, d)

	show("one")
	show("one")
	show("one")
	var e, f any = "lit e", "lit f"
	var g, h any = 1, "lit h"
	show(e, f, g, h)

	var i, j = T{1}, T{2}
	pi := &i
	pi.n = 5
	var k, l *T = &j, pi
	show(i, j, k.n, l.n)

	var m, n = [2]int{1, 2}, [2]int{3, 4}
	var o, p = m, n
	o[0] = 9
	show(m, n, o, p)

	var q, r = pick(1, 2)
	var s, t = pick("s", "t")
	show(q, r, s, t)

outer:
	for u := 0; u < 2; u++ {
		var v, w = u, u + 1
		for {
			var y, z = v + w, v * w
			show(y, z)
			continue outer
		}
	}
	var aa, bb, cc, dd, ee = 1, 2.0, 3, 4.0, 5
	show(aa, bb, cc, dd, ee)
	var ff, gg = func() int { return 1 }(), func() int { return 2 }()
	show(ff, gg)
}
