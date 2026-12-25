package main

import (
	"fmt"
	"strings"
)

var tr []string
var total int

func note(s string) { tr = append(tr, s) }

func h(n int) int { note(fmt.Sprint("h", n)); total += n; return n }

func g(n int) (int, int) { note(fmt.Sprint("g", n)); return n, n + 1 }

func f(a, b int) int { note(fmt.Sprint("f", a)); return a + b }

func k(a, b int) int { note(fmt.Sprint("k", a)); return a + b }

func ok(n int) bool { note(fmt.Sprint("ok", n)); return n%2 == 1 }

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

type pair struct{ a, b int }

func (p pair) two() (int, int) { note("two"); return p.a, p.b }

func mk(n int) pair { note(fmt.Sprint("mk", n)); return pair{n, 1} }

func sum(s []int) int {
	t := 0
	for i, v := range s {
		t += (i + 1) * v
	}
	return t
}

func flush(name string, vs ...any) {
	fmt.Println(name, strings.Join(tr, ","), vs)
	tr = nil
	total = 0
}

func t0() {
	a, b := k(k(func(a, b int) int { return a - b }(h(3), 2), h(4)+h(5)), any(f(g(f(g(h(6)))))).(int)), map[int]int{f(g(5)): func(a, b int) int { return a - b }(k(h(7), h(8)), len(append([]int{1}, h(9)))), 100: f(g(b2i(h(1) == f(g(h(2))))))}[100]
	flush("t0 assign2", a, b)
}

func t1() {
	r := fmt.Sprint(len(append([]int{k(f(g(h(3))), h(4))}, []int{f(g(h(5))), f(g(h(6)))}[0])), f(g(h(7))))
	flush("t1 sprint", r)
}

func r2() (int, bool) { return f(mk(f(g(h(8)))).two()), f(g(h(9))) < h(1) }

func t2() {
	a, b := r2()
	flush("t2 ret", a, b)
}

func t3() {
	if f(g(2))+f(g(h(2))) < k(f(mk(h(3)).two()), 5) {
		note("then")
	} else {
		note("else")
	}
	flush("t3 if")
}

func t4() {
	if x := f(g(3)); x < k(b2i(h(5) == f(g(3))), len(append([]int{h(6)}, h(7)))) {
		note("then")
	}
	flush("t4 ifinit")
}

func t5() {
	for i := (f(g(h(8)))) % 2; i < 2 && (f(g(h(9))) == f(g(h(1)))); i += 1 + 0*(int(int64(f(g(h(2)))))) {
		note("it")
	}
	flush("t5 for")
}

func t6() {
	for n := 0; n < 2 && (f(g(h(3))) == h(4) || 4 == 4); n++ {
		note("it")
	}
	flush("t6 forcond")
}

func t7() {
	switch (f(g(5))) % 3 {
	case (f(g(h(1)))) % 3:
		note("c1")
	case (f(g(h(2)))) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t7 switchtag")
}

func t8() {
	switch {
	case f(mk(h(3)).two()) == b2i(f(g(h(4))) == f(g(h(5)))):
		note("c1")
	case h(7) == f(g(h(8))):
		note("c2")
	default:
		note("d")
	}
	flush("t8 switchtrue")
}

func t9() {
	func() {
		defer k(k(h(9), h(1)), b2i(h(9) == f(g(h(1))) || ok(2)))
		note("body")
	}()
	flush("t9 defer")
}

func t10() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(f(g(h(3))), f(g(3))+3)
		note("body")
	}()
	flush("t10 deferlit")
}

func t11() {
	s := make([]int, 8)
	s[(min(h(4), f(mk(2).two())))%8] = min(h(5), f(g(5)))
	flush("t11 idxstore", sum(s))
}

func t12() {
	m := map[int]int{}
	m[len(append([]int{b2i(h(1) == 2)}, k(f(g(h(2))), 1)))] = f(g(1))
	flush("t12 mapstore", m)
}

func t13() {
	x := 1
	x += b2i(h(3) < map[int]int{h(4): h(5), 100: f(mk(3).two())}[100])
	flush("t13 opassign", x)
}

func t14() {
	for _, v := range []int{h(6), k(3, f(g(h(8))))} {
		note(fmt.Sprint("v", v))
	}
	flush("t14 range")
}

func t15() {
	for i := range (k(len(append([]int{b2i(ok(9))}, k(f(g(h(1))), h(2)))), h(3))) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t15 rangeint")
}

func t16() {
	ch := make(chan int, 1)
	ch <- f(g(h(4)))
	flush("t16 send", <-ch)
}

func t17() {
	p := pair{h(5) + f(g(h(6))), k(f(g(h(8))), k(f(g(3)), h(9)))}
	flush("t17 struct", p.a, p.b)
}

func t18() {
	var a, b = h(1) + h(2), f(g(h(4)))
	flush("t18 var2", a, b)
}

func t19() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[any([]int{4, f(g(4))}[0]).(int)]
	flush("t19 commaok", v, found)
}

func t20() {
	a, c, b := h(1), f(g(h(7))) == f(mk(h(8)).two()) || h(9) == f(g(h(1))) || f(g(5)) == 5, k(f(g(h(2))), f(mk(h(3)).two()))
	flush("t20 assign3", a, c, b)
}

func t21() {
	k(func(a, b int) int { return a - b }(f(g(4)), []int{3, h(4)}[0]), map[int]int{f(g(h(6))): h(7), 100: 3}[100])
	flush("t21 exprstmt")
}

func t22() {
	s := make([]int, 8)
	s[(map[int]int{f(g(h(8))): h(9), 100: h(1)}[100])%8]++
	flush("t22 incdec", sum(s))
}

func t23() {
	if f(g(h(2))) == h(3) || h(4) < h(5) {
		note("then")
	} else if func(a, b int) int { return a - b }(any(f(mk(3).two())).(int), map[int]int{h(6): 2, 100: h(7)}[100]) < len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(b2i(h(8) == f(g(h(9)))))%3:5+(k(f(g(h(1))), f(g(h(2)))))%3]) {
		note("elif")
	}
	flush("t23 elseif")
}

func r24() int { return k(b2i(2 == h(3)), k([]int{2, h(4)}[0], k(h(5), f(mk(h(6)).two())))) }

func t24() {
	flush("t24 retcall", r24())
}

func t25() {
	a, b := h(7)+f(g(5)), b2i(f(g(h(8))) == f(g(h(9))))
	flush("t25 assign2", a, b)
}

func t26() {
	r := fmt.Sprint(min(f(g(len(append([]int{5}, h(1))))), k(any(f(g(h(2)))).(int), 3)), any(h(4)+h(5)).(int)+len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(5)%3:5+(f(g(h(6))))%3])+f(g(f(g(h(7))))))
	flush("t26 sprint", r)
}

func r27() (int, bool) { return h(8) + f(g(h(9))), ok(1) }

func t27() {
	a, b := r27()
	flush("t27 ret", a, b)
}

func t28() {
	if f(mk(h(3)).two()) == h(4) || ok(5) {
		note("then")
	} else {
		note("else")
	}
	flush("t28 if")
}

func t29() {
	if x := k(h(6), f(g(h(7)))); x < int(int64([]int{k(f(g(h(8))), f(g(h(9)))), 4 + h(1)}[0])) {
		note("then")
	}
	flush("t29 ifinit")
}

func t30() {
	for i := (b2i(h(2) == 2)) % 2; i < 2 && (f(g(h(3))) == h(4)); i += 1 + 0*(f(g(h(5)))) {
		note("it")
	}
	flush("t30 for")
}

func t31() {
	for n := 0; n < 2 && (h(7) == f(mk(h(8)).two())); n++ {
		note("it")
	}
	flush("t31 forcond")
}

func t32() {
	switch (f(mk(h(9)).two())) % 3 {
	case (len(append([]int{f(g(h(1)))}, h(2)))) % 3:
		note("c1")
	case (f(g(3))) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t32 switchtag")
}

func t33() {
	switch {
	case ok(3) && h(4) == f(g(h(5))) || ok(6):
		note("c1")
	case f(mk(h(7)).two()) == min(h(8), h(9)):
		note("c2")
	default:
		note("d")
	}
	flush("t33 switchtrue")
}

func t34() {
	func() {
		defer k(b2i(ok(1) || f(g(4)) == 5), k(k(h(3), f(g(h(4)))), len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(h(5))))%3:5+([]int{f(mk(5).two()), 4}[0])%3])))
		note("body")
	}()
	flush("t34 defer")
}

func t35() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(k(b2i(f(g(1)) == f(g(h(7)))), k(f(g(h(8))), h(9))), b2i(h(1) == h(2)))
		note("body")
	}()
	flush("t35 deferlit")
}

func t36() {
	s := make([]int, 8)
	s[(h(3)+h(4))%8] = k(int(int64(4)), f(g(h(5))))
	flush("t36 idxstore", sum(s))
}

func t37() {
	m := map[int]int{}
	m[b2i(h(6) == f(g(2)) && h(7) == f(mk(h(8)).two()))] = []int{f(g(4)), h(9)}[0]
	flush("t37 mapstore", m)
}

func t38() {
	x := 1
	x += b2i(b2i(h(1) == h(2)) == f(mk(h(3)).two()))
	flush("t38 opassign", x)
}

func t39() {
	for _, v := range []int{5, int(int64(f(mk(h(4)).two())))} {
		note(fmt.Sprint("v", v))
	}
	flush("t39 range")
}

func t40() {
	for i := range ([]int{f(g(f(g(h(7))))) + k(h(8), f(g(h(9)))), min(f(g(h(1))), h(2))}[0]) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t40 rangeint")
}

func t41() {
	ch := make(chan int, 1)
	ch <- f(g(map[int]int{f(g(f(mk(h(4)).two()))): []int{h(5), f(g(h(6)))}[0], 100: k(h(7), h(8))}[100]))
	flush("t41 send", <-ch)
}

func t42() {
	p := pair{map[int]int{h(9): h(1), 100: f(g(h(2)))}[100], k(f(g(h(5)))+h(6), len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(h(7))%3:5+(f(g(h(8))))%3]))}
	flush("t42 struct", p.a, p.b)
}

func t43() {
	var a, b = min(h(9), f(g(h(1)))), k(len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(h(2))))%3:5+(h(3))%3]), k(h(4), f(g(h(5)))))
	flush("t43 var2", a, b)
}

func t44() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[f(g(h(6)))]
	flush("t44 commaok", v, found)
}

func t45() {
	a, c, b := k(h(7), 2), 5 < h(8) && h(9) == 4 || h(1) == f(mk(h(2)).two()), any(f(g(h(3)))).(int)
	flush("t45 assign3", a, c, b)
}

func t46() {
	k(map[int]int{1: f(g(4)), 100: f(g(h(4)))}[100], f(g(h(8))))
	flush("t46 exprstmt")
}

func t47() {
	s := make([]int, 8)
	s[(h(3)+f(mk(5).two()))%8]++
	flush("t47 incdec", sum(s))
}

func t48() {
	if !(ok(4)) {
		note("then")
	} else if f(g(h(5))) == h(6) && h(7) == h(8) && ok(9) || h(1) == h(2) {
		note("elif")
	}
	flush("t48 elseif")
}

func r49() int { return k(b2i(h(3) == h(4)), len(append([]int{h(5)}, f(mk(h(6)).two())+h(7)))) }

func t49() {
	flush("t49 retcall", r49())
}

func t50() {
	a, b := f(mk(h(8)).two()), min(f(mk(h(9)).two()), h(1)+h(2))
	flush("t50 assign2", a, b)
}

func t51() {
	r := fmt.Sprint(h(3), any(f(g(4))).(int))
	flush("t51 sprint", r)
}

func r52() (int, bool) {
	return min(f(g(h(4))), f(mk(h(5)).two())), b2i(f(g(h(6))) == h(7)) == map[int]int{f(g(5)): f(g(h(8))), 100: h(9)}[100]
}

func t52() {
	a, b := r52()
	flush("t52 ret", a, b)
}

func t53() {
	if f(g(h(4)))+h(5) < 3 {
		note("then")
	} else {
		note("else")
	}
	flush("t53 if")
}

func t54() {
	if x := f(g(h(6))); x < len(append([]int{h(7)}, f(g(h(8))))) {
		note("then")
	}
	flush("t54 ifinit")
}

func t55() {
	for i := (k(f(mk(h(9)).two()), h(1))) % 2; i < 2 && (h(2) == f(mk(h(3)).two())); i += 1 + 0*(f(g(h(4)))) {
		note("it")
	}
	flush("t55 for")
}

func t56() {
	for n := 0; n < 2 && (h(6) == f(g(h(7)))); n++ {
		note("it")
	}
	flush("t56 forcond")
}

func t57() {
	switch (k(h(8), f(g(h(9))))) % 3 {
	case (f(g(h(1)))) % 3:
		note("c1")
	case (min(h(2), h(3))) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t57 switchtag")
}

func t58() {
	switch {
	case ok(4) && !(f(g(4)) == f(g(h(5)))):
		note("c1")
	case h(6) < f(g(h(7))):
		note("c2")
	default:
		note("d")
	}
	flush("t58 switchtrue")
}

func t59() {
	func() {
		defer k(f(mk(h(8)).two()), k(len(append([]int{[]int{h(9), f(g(4))}[0]}, f(mk(h(1)).two()))), k(b2i(ok(2)), h(3)+h(4))))
		note("body")
	}()
	flush("t59 defer")
}

func t60() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(f(g(h(6))), k(f(g(h(7))), h(8)))
		note("body")
	}()
	flush("t60 deferlit")
}

func t61() {
	s := make([]int, 8)
	s[(2)%8] = map[int]int{func(a, b int) int { return a - b }(f(g(h(2))), f(g(h(3)))): map[int]int{h(4): h(5), 100: f(mk(h(6)).two())}[100], 100: k(h(7), h(8))}[100]
	flush("t61 idxstore", sum(s))
}

func t62() {
	m := map[int]int{}
	m[min(f(g(h(9))), len(append([]int{f(mk(h(1)).two())}, f(g(h(2))))))] = int(int64(h(3)))
	flush("t62 mapstore", m)
}

func t63() {
	x := 1
	x += f(g(3))
	flush("t63 opassign", x)
}

func t64() {
	for _, v := range []int{any(h(6)).(int), f(g(h(7)))} {
		note(fmt.Sprint("v", v))
	}
	flush("t64 range")
}

func t65() {
	for i := range (f(g(h(8)))) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t65 rangeint")
}

func t66() {
	ch := make(chan int, 1)
	ch <- b2i(5 == f(mk(h(1)).two()))
	flush("t66 send", <-ch)
}

func t67() {
	p := pair{h(2), f(mk(3).two())}
	flush("t67 struct", p.a, p.b)
}

func t68() {
	var a, b = f(g(f(mk(h(3)).two()))), map[int]int{map[int]int{h(4): h(5), 100: h(6)}[100]: h(7), 100: k(f(g(h(8))), h(9))}[100]
	flush("t68 var2", a, b)
}

func t69() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[[]int{func(a, b int) int { return a - b }(f(g(h(1))), h(2)), h(3) + k(f(g(h(4))), f(g(h(5))))}[0]]
	flush("t69 commaok", v, found)
}

func t70() {
	a, c, b := h(6), f(g(h(8))) < f(g(h(9))), f(g(h(2)))
	flush("t70 assign3", a, c, b)
}

func t71() {
	k(b2i(h(3) == f(g(h(4)))), len(append([]int{h(5)}, len(append([]int{f(mk(h(6)).two())}, 5)))))
	flush("t71 exprstmt")
}

func t72() {
	s := make([]int, 8)
	s[(min(int(int64(f(mk(h(7)).two()))), k(b2i(h(8) == h(9)), b2i(ok(1)))))%8]++
	flush("t72 incdec", sum(s))
}

func t73() {
	if ok(2) && ok(3) {
		note("then")
	} else if f(mk(2).two()) < f(g(1)) && !(h(4) == h(5)) {
		note("elif")
	}
	flush("t73 elseif")
}

func r74() int { return k(k(f(g(h(6))), f(g(h(7)))), f(g(h(8)))) }

func t74() {
	flush("t74 retcall", r74())
}

func t75() {
	a, b := []int{k(h(9), h(1)), h(2)}[0]+b2i(f(g(h(3))) < h(4)), b2i(h(5) == 1 || f(g(h(6))) == f(g(2)) || ok(7))
	flush("t75 assign2", a, b)
}

func t76() {
	r := fmt.Sprint(k(f(g(h(8))), b2i(ok(9))), len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(h(1))%3:5+(h(2))%3])+k(h(3), f(g(h(4)))))
	flush("t76 sprint", r)
}

func r77() (int, bool) { return f(g(h(6) + f(g(h(7))))), ok(8) || h(9) == 3 }

func t77() {
	a, b := r77()
	flush("t77 ret", a, b)
}

func t78() {
	if h(1) == f(g(4)) {
		note("then")
	} else {
		note("else")
	}
	flush("t78 if")
}

func t79() {
	if x := func(a, b int) int { return a - b }(h(2), h(3)); x < min(f(g(1)), func(a, b int) int { return a - b }(h(4), h(5))) {
		note("then")
	}
	flush("t79 ifinit")
}

func t80() {
	for i := (f(g([]int{f(g(h(6))), f(g(h(7)))}[0]))) % 2; i < 2 && (h(7) < k(f(g(4)), h(8))); i += 1 + 0*(len(append([]int{f(g(h(9)))}, k(f(g(h(1))), f(g(h(2))))))) {
		note("it")
	}
	flush("t80 for")
}

func t81() {
	for n := 0; n < 2 && (f(g(h(3))) == 2); n++ {
		note("it")
	}
	flush("t81 forcond")
}

func t82() {
	switch (f(g(h(5)))) % 3 {
	case (f(mk(2).two())) % 3:
		note("c1")
	case (f(g(h(7)))) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t82 switchtag")
}

func t83() {
	switch {
	case f(g(h(1))) == 2:
		note("c1")
	case 4 == f(mk(h(3)).two()):
		note("c2")
	default:
		note("d")
	}
	flush("t83 switchtrue")
}

func t84() {
	func() {
		defer k(b2i(h(4) == h(5)), f(mk(h(7)).two())+3+h(8))
		note("body")
	}()
	flush("t84 defer")
}

func t85() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(f(g(h(9))), 4)
		note("body")
	}()
	flush("t85 deferlit")
}

func t86() {
	s := make([]int, 8)
	s[(map[int]int{int(int64(1)): f(g(h(1))), 100: f(g(h(2)))}[100])%8] = map[int]int{k([]int{f(mk(h(5)).two()), f(g(h(6)))}[0], h(7)+f(g(3))): f(g(f(g(h(8))))), 100: len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(h(9))))%3 : 5+(any(h(1)).(int))%3])}[100]
	flush("t86 idxstore", sum(s))
}

func t87() {
	m := map[int]int{}
	m[f(g(f(g(h(2)))))] = 5
	flush("t87 mapstore", m)
}

func t88() {
	x := 1
	x += f(g(b2i(ok(4))))
	flush("t88 opassign", x)
}

func t89() {
	for _, v := range []int{h(5), h(6) + f(g(h(7)))} {
		note(fmt.Sprint("v", v))
	}
	flush("t89 range")
}

func t90() {
	for i := range (f(mk(h(8)).two())) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t90 rangeint")
}

func t91() {
	ch := make(chan int, 1)
	ch <- h(9) + f(g(h(1))) + min(f(mk(h(2)).two()), h(3))
	flush("t91 send", <-ch)
}

func t92() {
	p := pair{k(h(4), f(g(h(5)))), func(a, b int) int { return a - b }([]int{f(g(h(1))), f(mk(h(2)).two())}[0], f(g(h(3))))}
	flush("t92 struct", p.a, p.b)
}

func t93() {
	var a, b = f(g(h(4))), f(g(5))
	flush("t93 var2", a, b)
}

func t94() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[b2i(ok(5))+f(g(h(6)))+3]
	flush("t94 commaok", v, found)
}

func t95() {
	a, c, b := any(h(7)).(int), h(8) == f(g(h(9))) && 1 == h(1) || f(g(5)) == h(2), f(g(h(3)))
	flush("t95 assign3", a, c, b)
}

func t96() {
	k(func(a, b int) int { return a - b }(min(f(mk(h(4)).two()), h(5)), []int{h(6), h(7)}[0]), b2i(f(g(h(9))) == h(1)))
	flush("t96 exprstmt")
}

func t97() {
	s := make([]int, 8)
	s[(b2i(f(g(h(2))) == h(3)))%8]++
	flush("t97 incdec", sum(s))
}

func t98() {
	if ok(4) {
		note("then")
	} else if h(5) < f(g(2)) {
		note("elif")
	}
	flush("t98 elseif")
}

func r99() int { return k(int(int64(h(6))), len(append([]int{min(f(g(1)), f(g(2)))}, f(g(h(3)))))) }

func t99() {
	flush("t99 retcall", r99())
}

func main() {
	t0()
	t1()
	t2()
	t3()
	t4()
	t5()
	t6()
	t7()
	t8()
	t9()
	t10()
	t11()
	t12()
	t13()
	t14()
	t15()
	t16()
	t17()
	t18()
	t19()
	t20()
	t21()
	t22()
	t23()
	t24()
	t25()
	t26()
	t27()
	t28()
	t29()
	t30()
	t31()
	t32()
	t33()
	t34()
	t35()
	t36()
	t37()
	t38()
	t39()
	t40()
	t41()
	t42()
	t43()
	t44()
	t45()
	t46()
	t47()
	t48()
	t49()
	t50()
	t51()
	t52()
	t53()
	t54()
	t55()
	t56()
	t57()
	t58()
	t59()
	t60()
	t61()
	t62()
	t63()
	t64()
	t65()
	t66()
	t67()
	t68()
	t69()
	t70()
	t71()
	t72()
	t73()
	t74()
	t75()
	t76()
	t77()
	t78()
	t79()
	t80()
	t81()
	t82()
	t83()
	t84()
	t85()
	t86()
	t87()
	t88()
	t89()
	t90()
	t91()
	t92()
	t93()
	t94()
	t95()
	t96()
	t97()
	t98()
	t99()
}
