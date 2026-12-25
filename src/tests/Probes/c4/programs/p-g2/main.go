package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

type Grid [3][3]rune
type Op func(float64, float64) (float64, error)
type Matrix [][]float64
type Handler interface {
	Handle(string) (string, bool)
}
type Fn func(string) (string, bool)

func (f Fn) Handle(s string) (string, bool) { return f(s) }

type Hdr struct {
	Magic [4]byte
	Ver   uint16
	Len   uint32
	Flag  int8
	_     byte
}
type state func(*lex) state
type lex struct {
	in   string
	pos  int
	toks []string
}

func start(l *lex) state {
	switch {
	case l.pos >= len(l.in):
		return nil
	case l.in[l.pos] == ' ':
		l.pos++
		return start
	case l.in[l.pos] >= '0' && l.in[l.pos] <= '9':
		return num
	}
	return word
}
func num(l *lex) state {
	s := l.pos
	for l.pos < len(l.in) && l.in[l.pos]-'0' <= 9 {
		l.pos++
	}
	l.toks = append(l.toks, "N"+l.in[s:l.pos])
	return start
}
func word(l *lex) state {
	s := l.pos
	for ; l.pos < len(l.in) && l.in[l.pos] != ' '; l.pos++ {
	}
	l.toks = append(l.toks, "W"+l.in[s:l.pos])
	return start
}
func hexd(b byte) string { return "0123456789abcdef"[b>>4:b>>4+1] + "0123456789abcdef"[b&15:b&15+1] }
func plural(n int) string { return "items"[:4+btoi(n != 1)] }
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
func variadic(p string, a ...any) int { return len(a) }
func multi() (int, string, error)      { return 1, "s", nil }
func take(i int, s string, e error) string { return fmt.Sprint(i, s, e) }
func fib() func() int {
	a, b := 0, 1
	return func() int { defer func() { a, b = b, a+b }(); return a }
}
func collatz(n int) (steps int) {
	for ; n != 1; steps++ {
		if n&1 == 0 {
			n /= 2
			continue
		}
		n = 3*n + 1
	}
	return
}
func rot13(s string) string {
	b := []byte(s)
	for i, c := range b {
		switch {
		case 'a' <= c && c <= 'z':
			b[i] = 'a' + (c-'a'+13)%26
		case 'A' <= c && c <= 'Z':
			b[i] = (c-'A'+13)%26 + 'A'
		}
	}
	return string(b)
}
func caesar(r rune, k int) rune {
	if r >= 'a' && r <= 'z' {
		return 'a' + (r-'a'+rune(k)+26)%26
	}
	return r
}

func main() {
	var g Grid
	for i := range g {
		for j := range g[i] {
			g[i][j] = '.'
		}
	}
	g[1][1] = 'X'
	h := g
	h[0][0] = 'O'
	for _, r := range h {
		fmt.Print(string(r[:]), " ")
	}
	fmt.Println(g == h, string(g[0][0]))
	ops := map[string]Op{
		"+": func(a, b float64) (float64, error) { return a + b, nil },
		"/": func(a, b float64) (float64, error) {
			if b == 0 {
				return 0, fmt.Errorf("div %v/%v", a, b)
			}
			return a / b, nil
		},
	}
	for _, k := range []string{"+", "/", "?"} {
		if op, ok := ops[k]; ok {
			fmt.Println(op(1, 0))
		} else {
			fmt.Println("no op", k)
		}
	}
	m := Matrix{{1, 2}, {3, 4}}
	n := make(Matrix, 2)
	for i := range n {
		n[i] = make([]float64, 2)
		for j := range n[i] {
			for k := range m {
				n[i][j] += m[i][k] * m[k][j]
			}
		}
	}
	fmt.Println(n)
	var hs []Handler
	for i := range 3 {
		hs = append(hs, Fn(func(s string) (string, bool) { return strings.Repeat(s, i), i%2 == 0 }))
	}
	for _, h := range hs {
		if s, ok := h.Handle("ab"); ok && len(s) > 0 {
			fmt.Println("handled", s)
		}
	}
	var buf bytes.Buffer
	hd := Hdr{[4]byte{'G', 'O'}, 0x102, 0xdeadbeef, -2, 0}
	fmt.Println(binary.Write(&buf, binary.LittleEndian, &hd), buf.Bytes(), binary.Size(hd))
	var bk Hdr
	fmt.Println(binary.Read(&buf, binary.LittleEndian, &bk), bk == hd, bk.Ver, bk.Flag)
	fmt.Println(binary.BigEndian.Uint32([]byte{1, 2, 3, 4}), binary.AppendUvarint(nil, 300), binary.LittleEndian.AppendUint16(nil, 0xabcd))
	l := &lex{in: "ab 12 c3 4d"}
	for s := state(start); s != nil; {
		s = s(l)
	}
	fmt.Println(l.toks, hexd(0xa7), plural(1), plural(2))
	fmt.Println(variadic("a"), variadic("a", nil), variadic("a", []any{1, 2}...), variadic("a", []any{1, 2}), variadic("a", nil...), take(multi()))
	f := fib()
	for range 8 {
		fmt.Print(f(), " ")
	}
	fmt.Println(collatz(27), rot13("Hello, Go"), strings.Map(func(r rune) rune { return caesar(r, -3) }, "abc xyz"))
	words := strings.Fields("the cat the dog a cat the end")
	freq := map[string]int{}
	idx := map[rune][]string{}
	for _, w := range words {
		freq[w]++
		r := rune(w[0])
		if len(idx[r]) == 0 || idx[r][len(idx[r])-1] != w {
			idx[r] = append(idx[r], w)
		}
	}
	fmt.Println(freq, idx, len(idx['z']))
	type pair struct {
		k string
		v *int
	}
	x := 1
	ps := []pair{{"a", &x}, {"b", nil}}
	for i := range ps {
		p := &ps[i]
		if p.v == nil {
			p.v = new(int)
		}
		*p.v += i + 1
	}
	fmt.Println(x, *ps[1].v)
	var sb strings.Builder
	for i, c := range "héy" {
		fmt.Fprintf(&sb, "%d%c%d|", i, c, c)
	}
	sb.WriteByte('!')
	sb.WriteRune('é')
	fmt.Println(sb.String(), sb.Len())
	set := map[[2]int]struct{}{}
	for _, d := range [][2]int{{0, 1}, {1, 0}, {0, 1}} {
		set[d] = struct{}{}
	}
	_, in := set[[2]int{1, 0}]
	fmt.Println(len(set), in)
	fmt.Println("lit"[1], string("lit"[0]), len("lit"[x-2:]))
	s := "abcdef"[x:]
	t := "abcdef"[x : x+1]
	fmt.Println(s, t, s+"z", "q"+"abc"[:1], strings.ToUpper("abc"[x:]))
	if "yes"[x:] == "s" {
		fmt.Println("eq")
	}
}
