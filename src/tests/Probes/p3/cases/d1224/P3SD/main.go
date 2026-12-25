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
	a, b := b2i(f(g(h(2))) == f(g(h(3)))), len(append([]int{3}, f(g(3))))
	flush("t0 assign2", a, b)
}

func t1() {
	r := fmt.Sprint(map[int]int{b2i(total == total): total, 100: f(g(4))}[100], f(g(len(append([]int{h(4)}, 4)))))
	flush("t1 sprint", r)
}

func r2() (int, bool) { return k(h(6), f(g(f(mk(total).two())))), ok(7) && ok(8) }

func t2() {
	a, b := r2()
	flush("t2 ret", a, b)
}

func t3() {
	if k(k(total, total), len(append([]int{total}, f(g(h(9)))))) < f(g(int(int64(h(1))))) {
		note("then")
	} else {
		note("else")
	}
	flush("t3 if")
}

func t4() {
	if x := h(2); x < f(g(k(h(3), f(g(5))))) {
		note("then")
	}
	flush("t4 ifinit")
}

func t5() {
	for i := (func(a, b int) int { return a - b }(f(mk(2).two()), f(mk(h(4)).two()))) % 2; i < 2 && (f(g(h(5))) == f(g(2))); i += 1 + 0*(f(g(f(g(h(1)))))) {
		note("it")
	}
	flush("t5 for")
}

func t6() {
	for n := 0; n < 2 && (k(total, total) < f(g(3)) && 3 == 1 || 1 == 1 && ok(3) || ok(4)); n++ {
		note("it")
	}
	flush("t6 forcond")
}

func t7() {
	switch (len(append([]int{total}, f(g(h(6)))))) % 3 {
	case (f(mk(total).two())) % 3:
		note("c1")
	case (k(f(g(h(9))), f(g(h(1))))) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t7 switchtag")
}

func t8() {
	switch {
	case !(f(g(1)) == f(mk(5).two())) || h(5) == h(6):
		note("c1")
	case ok(7) || total == f(g(h(8))):
		note("c2")
	default:
		note("d")
	}
	flush("t8 switchtrue")
}

func t9() {
	func() {
		defer k(h(9), func(a, b int) int { return a - b }(f(g(3)), total))
		note("body")
	}()
	flush("t9 defer")
}

func t10() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(1)))%3 : 5+(5)%3]), f(g(4)))
		note("body")
	}()
	flush("t10 deferlit")
}

func t11() {
	s := make([]int, 8)
	s[(f(g(3)))%8] = len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(total)))%3 : 5+(f(g(h(3))))%3]) + f(g(h(4)))
	flush("t11 idxstore", sum(s))
}

func t12() {
	m := map[int]int{}
	m[f(g(1)) + total + h(5)] = func(a, b int) int { return a - b }(total, f(g(h(6))))
	flush("t12 mapstore", m)
}

func t13() {
	x := 1
	x += map[int]int{f(mk(f(g(total))).two()): k(k(total, 3), f(g(2))), 100: len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[([]int{total, total}[0])%3 : 5+(f(mk(total).two()))%3])}[100]
	flush("t13 opassign", x)
}

func t14() {
	for _, v := range []int{any(total).(int), len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(k(f(g(5)), 4))%3 : 5+(f(g(h(7))))%3])} {
		note(fmt.Sprint("v", v))
	}
	flush("t14 range")
}

func t15() {
	for i := range (map[int]int{f(g(h(8))): f(mk(h(9)).two()), 100: total}[100]) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t15 rangeint")
}

func t16() {
	ch := make(chan int, 1)
	ch <- f(g(total))
	flush("t16 send", <-ch)
}

func t17() {
	p := pair{2, f(g(k(4, h(1))))}
	flush("t17 struct", p.a, p.b)
}

func t18() {
	var a, b = k(min(2, 3), int(int64(h(2)))), k(h(3) + 1, map[int]int{f(g(h(4))): h(5), 100: 4}[100])
	flush("t18 var2", a, b)
}

func t19() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[f(g(1))]
	flush("t19 commaok", v, found)
}

func t20() {
	a, c, b := []int{h(6), 4}[0], 4 < h(7) && f(g(total)) == f(g(4)), f(g(total))
	flush("t20 assign3", a, c, b)
}

func t21() {
	k(k(f(g(3)), f(g(1)) + 2), f(g(total)) + h(8))
	flush("t21 exprstmt")
}

func t22() {
	s := make([]int, 8)
	s[(map[int]int{f(g(total)): f(g(h(9))), 100: f(g(f(g(total))))}[100])%8]++
	flush("t22 incdec", sum(s))
}

func t23() {
	if ok(1) {
		note("then")
	} else if int(int64(total)) == k(total, f(g(h(2)))) {
		note("elif")
	}
	flush("t23 elseif")
}

func r24() int { return k(f(g(h(3))), f(g(h(4)))) }

func t24() {
	flush("t24 retcall", r24())
}

func t25() {
	a, b := k(f(g(h(5))) + 1, h(6) + 2), []int{b2i(ok(7)), f(g(total))}[0]
	flush("t25 assign2", a, b)
}

func t26() {
	r := fmt.Sprint(k(f(g(3)), b2i(2 == f(g(h(8)))) + k(total, total)), int(int64(f(g(h(2))))))
	flush("t26 sprint", r)
}

func r27() (int, bool) { return k(len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(h(3))%3 : 5+(total)%3]), k(h(4), f(g(4)))), total == f(g(h(5))) }

func t27() {
	a, b := r27()
	flush("t27 ret", a, b)
}

func t28() {
	if !(4 == f(g(h(6))) || total == total) {
		note("then")
	} else {
		note("else")
	}
	flush("t28 if")
}

func t29() {
	if x := k(int(int64(h(7))), b2i(h(8) == f(g(h(9))))); x < map[int]int{k(4, k(h(2), h(3))): int(int64(f(mk(total).two()))), 100: f(g(f(g(1))))}[100] {
		note("then")
	}
	flush("t29 ifinit")
}

func t30() {
	for i := (h(4)) % 2; i < 2 && (h(8) == f(mk(h(9)).two())); i += 1 + 0*(f(g(h(3)))) {
		note("it")
	}
	flush("t30 for")
}

func t31() {
	for n := 0; n < 2 && (f(g(total)) == k(f(g(total)), f(g(3)))); n++ {
		note("it")
	}
	flush("t31 forcond")
}

func t32() {
	switch (f(g(h(4)))) % 3 {
	case (f(g(5))) % 3:
		note("c1")
	case (f(mk(3).two())) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t32 switchtag")
}

func t33() {
	switch {
	case h(7) == 1 || h(8) == f(g(1)):
		note("c1")
	case h(4) == f(g(h(5))):
		note("c2")
	default:
		note("d")
	}
	flush("t33 switchtrue")
}

func t34() {
	func() {
		defer k(2, h(6) + f(mk(3).two()))
		note("body")
	}()
	flush("t34 defer")
}

func t35() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(f(g(f(g(total)))) + f(g(f(g(1)))), h(7))
		note("body")
	}()
	flush("t35 deferlit")
}

func t36() {
	s := make([]int, 8)
	s[(b2i(h(8) == total))%8] = min(k(f(mk(h(9)).two()), total), k(f(g(h(1))), 2))
	flush("t36 idxstore", sum(s))
}

func t37() {
	m := map[int]int{}
	m[k(k(f(g(h(3))) + 1, min(h(4), f(g(4)))), h(5) + 3 + func(a, b int) int { return a - b }(h(6), 5))] = f(g(h(7)))
	flush("t37 mapstore", m)
}

func t38() {
	x := 1
	x += f(g(h(8)))
	flush("t38 opassign", x)
}

func t39() {
	for _, v := range []int{map[int]int{map[int]int{f(g(total)): h(9), 100: h(1)}[100]: f(g(h(2))), 100: f(mk(h(3)).two()) + 4}[100], len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(min(k(h(4), h(5)), k(h(6), f(g(h(7))))))%3 : 5+(total)%3])} {
		note(fmt.Sprint("v", v))
	}
	flush("t39 range")
}

func t40() {
	for i := range (min(map[int]int{h(8): h(9), 100: total}[100], func(a, b int) int { return a - b }(f(g(h(1))), 3))) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t40 rangeint")
}

func t41() {
	ch := make(chan int, 1)
	ch <- f(g(2)) + k(b2i(ok(2)), b2i(ok(3)))
	flush("t41 send", <-ch)
}

func t42() {
	p := pair{map[int]int{f(mk(h(4)).two()): f(mk(h(5)).two()), 100: 3}[100], b2i(f(mk(h(6)).two()) == f(g(4)) || ok(7))}
	flush("t42 struct", p.a, p.b)
}

func t43() {
	var a, b = b2i(1 == h(8) || 2 == total), len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[([]int{h(9), f(g(total))}[0])%3 : 5+(h(1))%3])
	flush("t43 var2", a, b)
}

func t44() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[h(3) + []int{[]int{f(mk(h(4)).two()), h(5)}[0], f(g(3))}[0]]
	flush("t44 commaok", v, found)
}

func t45() {
	a, c, b := []int{[]int{f(mk(h(6)).two()), 3}[0], k(f(g(h(7))), f(mk(total).two()))}[0], !(f(g(h(8))) == h(9) || ok(1) || 1 == h(2)), []int{map[int]int{f(g(total)): f(g(h(7))), 100: f(g(h(8)))}[100], k(total, h(9))}[0]
	flush("t45 assign3", a, c, b)
}

func t46() {
	k(func(a, b int) int { return a - b }(4, f(g(h(1)))), f(g(total)))
	flush("t46 exprstmt")
}

func t47() {
	s := make([]int, 8)
	s[(k(total + total, f(g(total))))%8]++
	flush("t47 incdec", sum(s))
}

func t48() {
	if ok(4) {
		note("then")
	} else if f(g(2)) == total && total == h(5) {
		note("elif")
	}
	flush("t48 elseif")
}

func r49() int { return k(f(g(total)), min(1, f(mk(3).two()))) }

func t49() {
	flush("t49 retcall", r49())
}

func t50() {
	a, b := k(len(append([]int{f(g(h(6)))}, h(7))), len(append([]int{h(8)}, 5))), f(g(total))
	flush("t50 assign2", a, b)
}

func t51() {
	r := fmt.Sprint(k(b2i(h(9) == h(1)), []int{total, f(mk(1).two())}[0]), k(2 + f(g(2)), h(2)))
	flush("t51 sprint", r)
}

func r52() (int, bool) { return k(k(f(g(h(5))), total), 1), ok(6) }

func t52() {
	a, b := r52()
	flush("t52 ret", a, b)
}

func t53() {
	if total == f(mk(h(7)).two()) {
		note("then")
	} else {
		note("else")
	}
	flush("t53 if")
}

func t54() {
	if x := total; x < f(g(1)) {
		note("then")
	}
	flush("t54 ifinit")
}

func t55() {
	for i := (f(mk(total).two())) % 2; i < 2 && (ok(8) && f(mk(h(9)).two()) == f(g(h(1)))); i += 1 + 0*(k(h(2), f(g(total)))) {
		note("it")
	}
	flush("t55 for")
}

func t56() {
	for n := 0; n < 2 && (f(mk(total).two()) == k(h(6), h(7))); n++ {
		note("it")
	}
	flush("t56 forcond")
}

func t57() {
	switch ([]int{f(mk(total).two()), total}[0]) % 3 {
	case (f(mk(h(9)).two())) % 3:
		note("c1")
	case (total + 4) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t57 switchtag")
}

func t58() {
	switch {
	case ok(7) || f(g(h(8))) == total:
		note("c1")
	case f(g(h(9))) == 2:
		note("c2")
	default:
		note("d")
	}
	flush("t58 switchtrue")
}

func t59() {
	func() {
		defer k(map[int]int{h(1): 3, 100: f(g(total))}[100], len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(f(g(h(2))))%3 : 5+(f(g(f(g(1)))))%3]))
		note("body")
	}()
	flush("t59 defer")
}

func t60() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(min(f(g(h(3))), k(any(f(g(2))).(int), h(4))), h(5))
		note("body")
	}()
	flush("t60 deferlit")
}

func t61() {
	s := make([]int, 8)
	s[(f(g(5)))%8] = []int{b2i(f(g(h(6))) == f(mk(h(7)).two()) || ok(8)), f(g(h(9)))}[0]
	flush("t61 idxstore", sum(s))
}

func t62() {
	m := map[int]int{}
	m[f(mk(total).two())] = any(total).(int)
	flush("t62 mapstore", m)
}

func t63() {
	x := 1
	x += f(g(len(append([]int{map[int]int{f(mk(2).two()): h(2), 100: f(mk(h(3)).two())}[100]}, k(f(g(h(4))), h(5))))))
	flush("t63 opassign", x)
}

func t64() {
	for _, v := range []int{3, len(append([]int{f(g(h(6)))}, 2))} {
		note(fmt.Sprint("v", v))
	}
	flush("t64 range")
}

func t65() {
	for i := range (b2i(total == f(g(1)))) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t65 rangeint")
}

func t66() {
	ch := make(chan int, 1)
	ch <- map[int]int{len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(5)%3 : 5+(f(mk(1).two()))%3]): map[int]int{k(total, f(g(h(7)))): f(g(h(8))), 100: any(4).(int)}[100], 100: min(f(g(h(9))), min(h(1), f(g(h(2)))))}[100]
	flush("t66 send", <-ch)
}

func t67() {
	p := pair{b2i(ok(3) || f(g(h(4))) == h(5)), func(a, b int) int { return a - b }(f(g(total)), b2i(ok(6) && h(7) == f(g(h(8)))))}
	flush("t67 struct", p.a, p.b)
}

func t68() {
	var a, b = any(h(9)).(int) + f(g(h(1))), 1 + 5 + func(a, b int) int { return a - b }(f(mk(h(2)).two()), f(g(5)))
	flush("t68 var2", a, b)
}

func t69() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[f(g(total))]
	flush("t69 commaok", v, found)
}

func t70() {
	a, c, b := f(g(h(4))), h(5) == h(6) || f(mk(h(7)).two()) == h(8) && total == 4 || f(g(h(9))) == f(g(h(1))), map[int]int{f(g(h(2))): f(g(3)), 100: f(mk(h(3)).two())}[100]
	flush("t70 assign3", a, c, b)
}

func t71() {
	k(b2i(f(g(h(5))) == h(6)), h(8) + f(g(h(9))))
	flush("t71 exprstmt")
}

func t72() {
	s := make([]int, 8)
	s[(f(g(f(mk(h(1)).two()) + h(2))))%8]++
	flush("t72 incdec", sum(s))
}

func t73() {
	if h(3) == h(4) && total == f(mk(4).two()) {
		note("then")
	} else if total == f(mk(total).two()) && ok(5) && 4 == h(6) {
		note("elif")
	}
	flush("t73 elseif")
}

func r74() int { return k(map[int]int{f(g(total)): 2, 100: total}[100], f(g(5))) }

func t74() {
	flush("t74 retcall", r74())
}

func t75() {
	a, b := len(append([]int{total + f(g(4))}, min(total, 2))), []int{f(g(h(7))), []int{2, total}[0]}[0]
	flush("t75 assign2", a, b)
}

func t76() {
	r := fmt.Sprint(f(g(h(8))), k(b2i(ok(9)), k(h(1), f(mk(3).two()))))
	flush("t76 sprint", r)
}

func r77() (int, bool) { return f(g(1)), ok(2) && 5 == 4 }

func t77() {
	a, b := r77()
	flush("t77 ret", a, b)
}

func t78() {
	if b2i(f(mk(total).two()) == f(g(1))) == b2i(ok(8)) && any(total).(int) == k(1, f(g(total))) {
		note("then")
	} else {
		note("else")
	}
	flush("t78 if")
}

func t79() {
	if x := f(mk(h(9)).two()); x < k(f(g(h(1))), f(g(h(2)))) {
		note("then")
	}
	flush("t79 ifinit")
}

func t80() {
	for i := (total) % 2; i < 2 && (f(g(h(6))) == f(g(2))); i += 1 + 0*(f(g(total))) {
		note("it")
	}
	flush("t80 for")
}

func t81() {
	for n := 0; n < 2 && (f(g(total)) < f(g(total))); n++ {
		note("it")
	}
	flush("t81 forcond")
}

func t82() {
	switch (f(g(h(9)))) % 3 {
	case (f(g(h(2)))) % 3:
		note("c1")
	case (h(3)) % 3, 7:
		note("c2")
	default:
		note("d")
	}
	flush("t82 switchtag")
}

func t83() {
	switch {
	case f(mk(h(9)).two()) < f(g(total)) + f(g(total)):
		note("c1")
	case !(f(g(h(1))) == f(g(5))):
		note("c2")
	default:
		note("d")
	}
	flush("t83 switchtrue")
}

func t84() {
	func() {
		defer k(h(2), b2i(f(g(h(4))) == f(g(total))))
		note("body")
	}()
	flush("t84 defer")
}

func t85() {
	func() {
		defer func(a, b int) { note(fmt.Sprint("d", a+b)) }(map[int]int{total: 4, 100: f(g(h(5)))}[100], h(6))
		note("body")
	}()
	flush("t85 deferlit")
}

func t86() {
	s := make([]int, 8)
	s[(len(append([]int{f(g(h(7)))}, k(f(mk(total).two()), 4))))%8] = k([]int{total + h(9), k(h(1), total)}[0], func(a, b int) int { return a - b }(f(g(f(g(h(2))))), f(g(f(g(total))))))
	flush("t86 idxstore", sum(s))
}

func t87() {
	m := map[int]int{}
	m[f(mk(4).two())] = len(append([]int{any(f(g(total))).(int)}, k(f(g(total)), h(3))))
	flush("t87 mapstore", m)
}

func t88() {
	x := 1
	x += k([]int{2, f(g(total))}[0], map[int]int{h(4): h(5), 100: total}[100])
	flush("t88 opassign", x)
}

func t89() {
	for _, v := range []int{total, f(mk(h(6)).two())} {
		note(fmt.Sprint("v", v))
	}
	flush("t89 range")
}

func t90() {
	for i := range (map[int]int{f(g(k(f(g(h(7))), h(8)))): f(g(h(9))), 100: h(1)}[100]) % 3 {
		note(fmt.Sprint("i", i))
	}
	flush("t90 rangeint")
}

func t91() {
	ch := make(chan int, 1)
	ch <- func(a, b int) int { return a - b }(1 + h(2), f(g(total)))
	flush("t91 send", <-ch)
}

func t92() {
	p := pair{map[int]int{f(mk(h(3)).two()): f(g(4)) + total, 100: len([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}[(h(4))%3 : 5+(h(5))%3])}[100], f(g(total))}
	flush("t92 struct", p.a, p.b)
}

func t93() {
	var a, b = any(h(1)).(int), b2i(ok(2) && ok(3) || h(4) == f(mk(4).two()))
	flush("t93 var2", a, b)
}

func t94() {
	m := map[int]int{1: 2, 3: 4}
	v, found := m[k(k(total + f(g(2)), any(h(6)).(int)), k(min(total, h(7)), total))]
	flush("t94 commaok", v, found)
}

func t95() {
	a, c, b := f(g(h(8))), b2i(ok(9)) < k(h(1), f(g(h(2)))), f(g(total))
	flush("t95 assign3", a, c, b)
}

func t96() {
	k(k(f(g(h(3))), b2i(f(g(h(4))) == h(5) && h(6) == f(g(h(7))))), f(mk(h(8)).two()))
	flush("t96 exprstmt")
}

func t97() {
	s := make([]int, 8)
	s[(len(append([]int{f(mk(h(9)).two())}, []int{total, total}[0])))%8]++
	flush("t97 incdec", sum(s))
}

func t98() {
	if ok(1) {
		note("then")
	} else if f(g(total)) == f(g(h(4))) {
		note("elif")
	}
	flush("t98 elseif")
}

func r99() int { return k(k(any(f(g(h(5)))).(int), f(g(h(6))) + total), len(append([]int{f(g(h(7))) + b2i(3 == h(8))}, []int{[]int{f(g(h(9))), h(1)}[0], f(g(h(2)))}[0]))) }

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

