// Review probe: the operand-order shapes of one seat in the places the other seat opened.
package main

import "fmt"

type lexer struct {
	text string
	data []int
	pos  int
}

func (l *lexer) scan() int { l.pos += 2; return l.pos }
func (l *lexer) swap() int {
	l.data = []int{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25}
	l.pos += 3
	return l.pos
}

func newLexer() *lexer {
	return &lexer{text: "abcdefghijklmnop", data: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, pos: 1}
}

type T struct{ n int }

func ok(f func() int, lim int) bool { return f() < lim }
func pick(a, b int) int             { return a*10 + b }
func two(l *lexer) (int, int)       { return l.pos, l.scan() }
func addr(p *int) *int              { *p += 1; return p }
func call(f func() int) int         { return f() }

var fs []func() int

func keep(f func() int) int { fs = append(fs, f); return f() }

func calls(name string) {
	fmt.Print(name, ":")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
	fs = nil
}

func main() {
	l := newLexer()
	counts := make([]int, 30)
	counts[l.data[l.pos-1:l.scan()][0]]++
	fmt.Println("01", counts, l.pos)

	l = newLexer()
	m := map[int]int{}
	m[l.data[l.pos:l.swap()][0]]--
	fmt.Println("02", m)

	l = newLexer()
	counts = make([]int, 30)
	for i := 0; i < 2; counts[l.data[l.pos-1:l.scan()][0]]++ {
		i++
	}
	fmt.Println("03", counts, l.pos)

	l = newLexer()
	counts = make([]int, 30)
	for t := (T{0}); ok(func() int { return t.n }, 2) && len(l.text[l.pos-1:l.scan()]) > 0; counts[l.data[l.pos-1:l.scan()][t.n-1]]++ {
		t.n++
	}
	fmt.Println("04", counts, l.pos)

	l = newLexer()
	counts = make([]int, 60)
	counts[pick(l.pos, l.scan())]++
	counts[pick(two(l))]++
	fmt.Println("05", counts[10:60], l.pos)

	l = newLexer()
	counts = make([]int, 30)
	counts[map[int]int{l.pos: l.scan(), l.pos + 1: l.scan()}[1]+len(l.text[l.pos:l.scan()])]++
	fmt.Println("06", counts, l.pos)

	l = newLexer()
	switch x := l.data[l.pos-1 : l.scan()]; call(func() int { return x[0] + l.pos }) {
	case 3:
		fmt.Println("07 three", x)
	default:
		fmt.Println("07 other", x)
	}

	l = newLexer()
	switch a := [2]int{l.pos, l.scan()}; a {
	case [2]int{call(func() int { return a[0] }), 3}:
		fmt.Println("08 same", a)
	default:
		fmt.Println("08 other", a)
	}

	k := 0
	counts = make([]int, 30)
	counts[*addr(&k)+k+call(func() int { k += 5; return k })]++
	fmt.Println("09", counts, k)

	l = newLexer()
	counts = make([]int, 30)
	seen := 0
	for i := 0; i < 3; i++ {
		seen = i
		counts[keep(func() int { return seen })+len(l.text[l.pos:l.scan()])]++
	}
	fmt.Println("10", counts)
	calls("10 kept")

	l = newLexer()
	counts = make([]int, 30)
	for t := (T{0}); t.n < 2; counts[keep(func() int { return t.n })+l.data[l.pos:l.scan()][0]]++ {
		t.n++
	}
	fmt.Println("11", counts, l.pos)
	calls("11 kept")

	l = newLexer()
	v, found := m[l.data[l.pos:l.scan()][0]+call(func() int { return l.pos })]
	fmt.Println("12", v, found, l.pos)
}
