package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type stateFn func(*lexer) stateFn

type kind int

const (
	kNum kind = iota
	kIdent
	kOp
	kEOF
)

func (k kind) String() string { return [...]string{"num", "ident", "op", "eof"}[k] }

type item struct {
	kind
	text string
	pos  int
}

type lexer struct {
	in    []rune
	start int
	pos   int
	items chan item
}

func (l *lexer) emit(k kind) {
	l.items <- item{k, string(l.in[l.start:l.pos]), l.start}
	l.start = l.pos
}

func lexAny(l *lexer) stateFn {
	for l.pos < len(l.in) {
		switch r := l.in[l.pos]; {
		case unicode.IsSpace(r):
			l.pos++
			l.start = l.pos
		case unicode.IsDigit(r):
			return lexNum
		case unicode.IsLetter(r):
			return func(l *lexer) stateFn {
				for l.pos < len(l.in) && (unicode.IsLetter(l.in[l.pos]) || unicode.IsDigit(l.in[l.pos])) {
					l.pos++
				}
				l.emit(kIdent)
				return lexAny
			}
		default:
			l.pos++
			l.emit(kOp)
		}
	}
	l.emit(kEOF)
	return nil
}

func lexNum(l *lexer) stateFn {
	for l.pos < len(l.in) && (unicode.IsDigit(l.in[l.pos]) || l.in[l.pos] == '.') {
		l.pos++
	}
	l.emit(kNum)
	return lexAny
}

func lex(s string) <-chan item {
	l := &lexer{in: []rune(s), items: make(chan item)}
	go func() {
		defer close(l.items)
		for st := stateFn(lexAny); st != nil; {
			st = st(l)
		}
	}()
	return l.items
}

type node interface {
	eval(env map[string]float64) (float64, error)
}
type num float64
type ref string
type bin struct {
	op   byte
	l, r node
}

func (n num) eval(map[string]float64) (float64, error) { return float64(n), nil }
func (r ref) eval(env map[string]float64) (float64, error) {
	if v, ok := env[string(r)]; ok {
		return v, nil
	}
	return 0, fmt.Errorf("undefined: %q", string(r))
}
func (b *bin) eval(env map[string]float64) (v float64, err error) {
	l, err := b.l.eval(env)
	if err != nil {
		return
	}
	r, err := b.r.eval(env)
	if err != nil {
		return 0, err
	}
	switch b.op {
	case '+':
		v = l + r
	case '-':
		v = l - r
	case '*':
		v = l * r
	case '/':
		if r == 0 {
			err = fmt.Errorf("divide by zero in %v / %v", l, r)
			break
		}
		v = l / r
	}
	return
}

type parser struct {
	items <-chan item
	cur   item
}

func (p *parser) next() item { t := p.cur; p.cur = <-p.items; return t }

var prec = map[string]int{"+": 1, "-": 1, "*": 2, "/": 2}

func (p *parser) expr(min int) node {
	var left node
	switch t := p.next(); t.kind {
	case kNum:
		f, err := strconv.ParseFloat(t.text, 64)
		if err != nil {
			panic(err)
		}
		left = num(f)
	case kIdent:
		left = ref(t.text)
	case kOp:
		if t.text == "(" {
			left = p.expr(1)
			if c := p.next(); c.text != ")" {
				panic(fmt.Sprintf("want ) at %d, got %v %q", c.pos, c.kind, c.text))
			}
			break
		}
		if t.text == "-" {
			left = &bin{'-', num(0), p.expr(3)}
			break
		}
		fallthrough
	default:
		panic(fmt.Sprintf("unexpected %v %q at %d", t.kind, t.text, t.pos))
	}
	for q := prec[p.cur.text]; q >= min && q > 0; q = prec[p.cur.text] {
		op := p.next().text[0]
		left = &bin{op, left, p.expr(q + 1)}
	}
	return left
}

func parse(s string) (n node, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = nil, fmt.Errorf("parse %q: %v", s, r)
		}
	}()
	p := &parser{items: lex(s)}
	p.next()
	return p.expr(1), nil
}

func main() {
	env := map[string]float64{"x": 3, "größe": 2.5}
	src := "1 + 2 * 3\n(1+2)*3\n-x * größe\n10 / (x - 3)\n2 * (3 + \n7 - 2 - 1\ny + 1\n1.2.3\n"
	r := bufio.NewReader(strings.NewReader(src))
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			break
		}
		n, err := parse(strings.TrimSpace(line))
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		v, err := n.eval(env)
		fmt.Printf("%T %v %v\n", n, v, err)
	}
	for it := range lex("a1 + 22") {
		fmt.Printf("%v %+v\n", it, it)
	}
}
