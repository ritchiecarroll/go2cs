package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type Kind uint8

const (
	EOF Kind = iota
	Num
	Ident
	Op
	LParen
	RParen
)

var names = [...]string{EOF: "EOF", Num: "Num", Ident: "Ident", Op: "Op", LParen: "(", RParen: ")"}

func (k Kind) String() string { return names[k] }

type Token struct {
	Kind
	Text string
	Pos  int
}

type Lexer struct {
	src []rune
	pos int
	*bufio.Writer
}

func (l *Lexer) Next() (t Token) {
	defer func() {
		if t.Kind != EOF {
			fmt.Fprintf(l, "[%v %s@%d]", t.Kind, t.Text, t.Pos)
		}
	}()
	for l.pos < len(l.src) && unicode.IsSpace(l.src[l.pos]) {
		l.pos++
	}
	if l.pos == len(l.src) {
		return
	}
	start := l.pos
	switch r := l.src[l.pos]; {
	case unicode.IsDigit(r):
		for l.pos < len(l.src) && (unicode.IsDigit(l.src[l.pos]) || l.src[l.pos] == '.') {
			l.pos++
		}
		return Token{Num, string(l.src[start:l.pos]), start}
	case unicode.IsLetter(r):
		for l.pos < len(l.src) && unicode.IsLetter(l.src[l.pos]) {
			l.pos++
		}
		return Token{Ident, string(l.src[start:l.pos]), start}
	case r == '(':
		l.pos++
		return Token{LParen, "(", start}
	case r == ')':
		l.pos++
		return Token{Kind: RParen, Text: string(r), Pos: start}
	default:
		l.pos++
		return Token{Op, string(r), start}
	}
}

type Node interface {
	Eval(env map[string]float64) float64
}

type (
	Lit   float64
	Var   string
	Unary struct {
		op rune
		x  Node
	}
	Binary struct {
		op   byte
		l, r Node
	}
	Call struct {
		fn   func(...float64) float64
		args []Node
	}
)

func (n Lit) Eval(map[string]float64) float64 { return float64(n) }
func (n Var) Eval(env map[string]float64) float64 {
	v, ok := env[string(n)]
	if !ok {
		panic(fmt.Errorf("undefined: %s", string(n)))
	}
	return v
}
func (n Unary) Eval(env map[string]float64) float64 { return -n.x.Eval(env) }
func (n *Binary) Eval(env map[string]float64) float64 {
	l, r := n.l.Eval(env), n.r.Eval(env)
	switch n.op {
	case '+':
		return l + r
	case '-':
		return l - r
	case '*':
		return l * r
	case '/':
		return l / r
	}
	panic("bad op " + string(n.op))
}
func (n Call) Eval(env map[string]float64) float64 {
	vals := make([]float64, 0, len(n.args))
	for _, a := range n.args {
		vals = append(vals, a.Eval(env))
	}
	return n.fn(vals...)
}

type Parser struct {
	Lexer
	tok   Token
	funcs map[string]func(...float64) float64
}

var prec = map[string]int{"+": 1, "-": 1, "*": 2, "/": 2}

func (p *Parser) advance() { p.tok = p.Next() }

func (p *Parser) expr(min int) Node {
	left := p.unary()
	for p.tok.Kind == Op && prec[p.tok.Text] > min {
		op := p.tok
		p.advance()
		left = &Binary{op.Text[0], left, p.expr(prec[op.Text])}
	}
	return left
}

func (p *Parser) unary() Node {
	switch t := p.tok; t.Kind {
	case Op:
		if t.Text != "-" {
			panic(t)
		}
		p.advance()
		return Unary{'-', p.unary()}
	case Num:
		f, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			panic(err)
		}
		p.advance()
		return Lit(f)
	case Ident:
		p.advance()
		if p.tok.Kind != LParen {
			return Var(t.Text)
		}
		fn := p.funcs[t.Text]
		p.advance()
		var args []Node
		for p.tok.Kind != RParen {
			args = append(args, p.expr(0))
			if p.tok.Text == "," {
				p.advance()
			}
		}
		p.advance()
		return Call{fn, args}
	case LParen:
		p.advance()
		n := p.expr(0)
		p.advance()
		return n
	}
	panic(fmt.Sprintf("unexpected %+v", p.tok))
}

func eval(s string, env map[string]float64) (res float64, err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case error:
			err = fmt.Errorf("eval %q: %w", s, r)
		case Token:
			err = fmt.Errorf("bad token %v", r)
		default:
			err = fmt.Errorf("%v", r)
		}
	}()
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	p := Parser{Lexer: Lexer{src: []rune(s), Writer: w}, funcs: map[string]func(...float64) float64{
		"max": func(a ...float64) float64 {
			m := a[0]
			for _, x := range a[1:] {
				m = max(m, x)
			}
			return m
		},
	}}
	p.advance()
	return p.expr(0).Eval(env), nil
}

func main() {
	env := map[string]float64{"x": 3, "π": 3.14}
	sc := bufio.NewScanner(strings.NewReader("1 + 2*x\n-(4-x)/2\nmax(1, x*2, 5) - π\n1.2.3\ny+1\n*\n)\n8-3-2\n"))
	for n := 1; sc.Scan(); n++ {
		v, err := eval(sc.Text(), env)
		fmt.Printf("\n%d: %8.3f %v\n", n, v, err)
	}
	fmt.Printf("%v %d %s %#v\n", Token{Num, "1", 2}, Num, Op, Token{Op, "+", 1})
}
