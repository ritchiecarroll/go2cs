package main

import "fmt"

// A slice expression reads each bound at its place among the calls, unless the bound is a bare variable: that one, and
// the operand that is sliced, are read after the calls. gojq's lexer takes its tokens with the first form.

type lexer struct {
	text string
	data []int
	pos  int
	step uint8
}

func (l *lexer) scan() int {
	l.pos += 2
	l.step++
	return l.pos
}

// swap replaces what is sliced as well.
func (l *lexer) swap() int {
	l.text = "ABCDEFGH"
	l.data = []int{10, 11, 12, 13, 14, 15, 16, 17}
	l.pos += 3
	return l.pos
}

func newLexer() *lexer {
	return &lexer{text: "abcdefgh", data: []int{0, 1, 2, 3, 4, 5, 6, 7}, pos: 1, step: 1}
}

var at = 1

func move() int {
	at += 2
	return at
}

func show(args ...any) { fmt.Println(args...) }

func token(l *lexer) string { return l.text[l.pos-1 : l.scan()] }

func pair(l *lexer) (string, int) { return l.text[l.pos:], l.scan() }

func fields() {
	l := newLexer()
	t := l.text[l.pos-1 : l.scan()]
	show("field-1", t, l.pos)

	l = newLexer()
	t = l.text[l.pos:l.scan()]
	show("field", t)

	l = newLexer()
	show("swapped text", l.text[l.pos:l.swap()])

	l = newLexer()
	show("swapped data", l.data[l.pos-1:l.swap()])

	l = newLexer()
	d := l.data[l.pos:l.scan():l.scan()]
	show("three", d, len(d), cap(d))

	l = newLexer()
	d = l.data[l.pos-1 : l.pos+1 : l.scan()]
	show("high too", d, len(d), cap(d))

	l = newLexer()
	show("byte", l.text[l.step:l.scan()], l.text[l.step+1:l.scan()])

	l = newLexer()
	show("converted", l.text[int(l.step):l.scan()])

	l = newLexer()
	show("paren", l.text[(l.pos-1):(l.scan())])

	l = newLexer()
	show("return", token(l))
	fmt.Println(pair(newLexer()))
}

func variables() {
	at = 1
	show("bare global", "abcdefgh"[at:move()])
	at = 1
	show("global-1", "abcdefgh"[at-1:move()])

	i := 1
	next := func() int { i += 2; return i }
	s := []int{0, 1, 2, 3, 4, 5, 6, 7}
	show("bare local", s[i:next()])
	i = 1
	show("local+0", s[i+0:next()])
	i = 1
	p := &i
	show("deref", s[*p:next()])

	at := []int{1, 9}
	bump := func() int { at[0]++; return 5 }
	show("element", s[at[0]:bump()])

	m := map[string]int{"a": 1}
	grow := func() int { m["a"]++; return 5 }
	show("map element", s[m["a"]:grow()])

	arr := [8]int{0, 1, 2, 3, 4, 5, 6, 7}
	i = 1
	show("array", arr[i+1:next()+2])
	i = 1
	show("array pointer", (&arr)[i+1:next()+2])
}

func lengths() {
	s := []int{0, 1, 2, 3}
	grow := func() int { s = append(s, 9, 9); return 5 }
	show("len-2", s[len(s)-2:grow()])

	l := newLexer()
	cut := func() int { l.text = l.text[:6]; return 5 }
	show("len of a field", l.text[len(l.text)-5:cut()])
}

func statements() {
	l := newLexer()
	if t := l.text[l.pos-1 : l.scan()]; t == "abc" {
		show("if", t)
	}

	l = newLexer()
	switch l.text[l.pos-1 : l.scan()] {
	case "abc":
		show("switch abc")
	default:
		show("switch other")
	}

	l = newLexer()
	joined := l.text[l.pos-1:l.scan()] + "|" + l.text[l.pos-1:l.scan()]
	show("twice", joined)

	l = newLexer()
	show("arguments", l.text[l.pos:], l.scan(), l.text[l.pos:])

	l = newLexer()
	a, b := l.text[l.pos-1:l.scan()], l.pos
	show("pair", a, b)

	l = newLexer()
	l.text = l.text[l.pos-1 : l.scan()]
	show("into itself", l.text)

	l = newLexer()
	copied := append([]int(nil), l.data[l.pos-1:l.scan()]...)
	show("spread", copied)
}

// back moves the position back and returns one.
func (l *lexer) back() int {
	l.pos--
	return 1
}

// three moves the position on and returns two results.
func (l *lexer) three() (int, int) {
	l.pos += 3
	return l.pos, 1
}

func sum(a, b int) int { return a + b }

type offset interface{ ~int | ~uint8 }

func cutAt[I offset](s string, from *I, next func() int) string { return s[*from+1 : next()] }

var shared = newLexer()

var packageText = shared.text[shared.pos-1 : shared.scan()]

func nested() {
	l := newLexer()
	l.pos = 3
	show("call in the low bound", l.text[l.pos+l.back():], l.pos)

	l = newLexer()
	l.pos = 3
	show("call in both bounds", l.text[l.pos-l.back():l.scan()], l.pos)

	i, n := 1, 8
	s := []int{0, 1, 2, 3, 4, 5, 6, 7}
	f := func() int { i++; n--; return i + 3 }
	show("low is a variable", s[i:f()])
	i, n = 1, 8
	show("call in the low bound first", s[f()-4:i+1])
	i, n = 1, 8
	show("three bounds", s[i+1:f():n-1], cap(s[i+1:f():n-1]))
	i, n = 1, 8
	show("argument list", i, s[i+1:f()], n, s[i:f()], i)

	l = newLexer()
	show("spread in the high bound", l.text[l.pos-1:sum(l.three())], l.pos)

	l = newLexer()
	show("a slice of a slice", l.data[l.pos : l.scan()+3][l.pos-3:l.scan()-2], l.pos)

	l = newLexer()
	show("both sides", l.pos > 0 && l.text[l.pos-1:l.scan()] == "abc", l.pos)

	l = newLexer()
	for n := 0; n < 2 && l.text[l.pos-1:l.scan()] != "cde"; n++ {
		show("loop", n, l.pos)
	}

	l = newLexer()
	func() {
		defer show("deferred", l.text[l.pos-1:l.scan()])
		l.pos = 0
	}()

	from := uint8(1)
	show("type parameter", cutAt("abcdefgh", &from, func() int { from += 3; return 5 }))

	ch := make(chan int, 1)
	ch <- 4
	l = newLexer()
	show("receive", l.text[l.pos:<-ch])

	words := map[string]string{}
	l = newLexer()
	words[l.text[l.pos-1:l.scan()]] = l.text[l.pos-1 : l.scan()]
	show("map key and value", words)
	show("package variable", packageText, shared.pos)
}

func main() {
	nested()
	fields()
	variables()
	lengths()
	statements()
}
