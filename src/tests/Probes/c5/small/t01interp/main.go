// A small interpreter: tokens, a Pratt parser, closures, a stack machine.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/scanner"
	"unicode"
)

type TokenKind int

const (
	EOF TokenKind = iota
	Number
	Ident
	String
	Op
	Keyword
)

//go:generate stringer
var kindNames = [...]string{EOF: "EOF", Number: "Number", Ident: "Ident", String: "String", Op: "Op", Keyword: "Keyword"}

func (k TokenKind) String() string { return kindNames[k] }

type Token struct {
	Kind      TokenKind
	Text      string
	Line, Col int
}
type SyntaxError struct {
	Tok Token
	Msg string
}

func (e SyntaxError) Error() string {
	return fmt.Sprintf("%d:%d: %s near %q", e.Tok.Line, e.Tok.Col, e.Msg, e.Tok.Text)
}

var keywords = map[string]bool{"let": true, "fn": true, "if": true, "else": true, "while": true, "return": true, "true": true, "false": true}

func Lex(src string) (toks []Token, err error) {
	line, start := 1, 0
	rs := []rune(src)
	for i := 0; i < len(rs); {
		r := rs[i]
		tok := Token{Line: line, Col: i - start + 1}
		j := i
		switch {
		case r == '\n':
			line++
			start = i + 1
			fallthrough
		case unicode.IsSpace(r):
			i++
			continue
		case r == '#':
			for i < len(rs) && rs[i] != '\n' {
				i++
			}
			continue
		case unicode.IsDigit(r):
			for j < len(rs) && (unicode.IsDigit(rs[j]) || rs[j] == '.') {
				j++
			}
			tok.Kind = Number
		case unicode.IsLetter(r), r == '_':
			for ; j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || rs[j] == '_'); j++ {
			}
			tok.Kind = Ident
			if keywords[string(rs[i:j])] {
				tok.Kind = Keyword
			}
		case r == '"':
			j++
			for j < len(rs) && rs[j] != '"' {
				j++
			}
			if j == len(rs) {
				tok.Text = string(rs[i:])
				return nil, SyntaxError{tok, "unterminated string"}
			}
			j++
			tok.Kind = String
		default:
			j++
			if j < len(rs) && strings.Contains("== != <= >= && ||", string(rs[i:j+1])) && rs[j] != ' ' {
				j++
			}
			tok.Kind = Op
		}
		tok.Text = string(rs[i:j])
		toks = append(toks, tok)
		i = j
	}
	return append(toks, Token{Line: line}), nil
}

type Value = any
type Env struct {
	vars   map[string]Value
	parent *Env
}
type Expr interface{ Eval(*Env) (Value, error) }
type Func struct {
	params []string
	body   Block
	env    *Env
}
type Builtin func(args ...Value) (Value, error)
type (
	Lit   struct{ v Value }
	Var   string
	Unary struct {
		op string
		x  Expr
	}
	Binary struct {
		op   string
		l, r Expr
	}
	Call struct {
		fn   Expr
		args []Expr
	}
	Assign struct {
		name string
		x    Expr
		decl bool
	}
	If struct {
		cond      Expr
		then, els Block
	}
	While struct {
		cond Expr
		body Block
	}
	Return struct{ x Expr }
	FnLit  struct {
		params []string
		body   Block
	}
	Block []Expr
)
type returned struct{ v Value }

func (returned) Error() string { return "return outside function" }

var ErrType = errors.New("type error")

func (e *Env) find(n string) (*Env, bool) {
	for ; e != nil; e = e.parent {
		if _, ok := e.vars[n]; ok {
			return e, true
		}
	}
	return nil, false
}
func truthy(v Value) bool {
	switch v := v.(type) {
	case bool:
		return v
	case nil:
		return false
	case float64:
		return v != 0
	}
	return true
}
func (l Lit) Eval(*Env) (Value, error) { return l.v, nil }
func (n Var) Eval(e *Env) (Value, error) {
	if s, ok := e.find(string(n)); ok {
		return s.vars[string(n)], nil
	}
	return nil, fmt.Errorf("undefined: %s", string(n))
}
func (u Unary) Eval(e *Env) (Value, error) {
	v, err := u.x.Eval(e)
	if err != nil {
		return nil, err
	}
	switch n, isNum := v.(float64); {
	case u.op == "-" && isNum:
		return -n, nil
	case u.op == "!":
		return !truthy(v), nil
	}
	return nil, fmt.Errorf("%w: %s%T", ErrType, u.op, v)
}

var arith = map[string]func(a, b float64) Value{
	"+": func(a, b float64) Value { return a + b }, "-": func(a, b float64) Value { return a - b },
	"*": func(a, b float64) Value { return a * b }, "/": func(a, b float64) Value { return a / b },
	"%": func(a, b float64) Value { return float64(int(a) % int(b)) },
	"<": func(a, b float64) Value { return a < b }, ">": func(a, b float64) Value { return a > b },
	"<=": func(a, b float64) Value { return a <= b }, ">=": func(a, b float64) Value { return a >= b },
}

func (b Binary) Eval(e *Env) (Value, error) {
	l, err := b.l.Eval(e)
	if err != nil {
		return nil, err
	}
	if b.op == "&&" && !truthy(l) || b.op == "||" && truthy(l) {
		return l, nil
	}
	r, err := b.r.Eval(e)
	if err != nil {
		return nil, err
	}
	switch b.op {
	case "&&", "||":
		return r, nil
	case "==":
		return l == r, nil
	case "!=":
		return l != r, nil
	}
	if ls, ok := l.(string); ok && b.op == "+" {
		return ls + fmt.Sprint(r), nil
	}
	x, ok1 := l.(float64)
	y, ok2 := r.(float64)
	if f := arith[b.op]; f != nil && ok1 && ok2 {
		return f(x, y), nil
	}
	return nil, fmt.Errorf("%w: %T %s %T", ErrType, l, b.op, r)
}
func (a Assign) Eval(e *Env) (v Value, err error) {
	if v, err = a.x.Eval(e); err != nil {
		return
	}
	dst := e
	if !a.decl {
		var ok bool
		if dst, ok = e.find(a.name); !ok {
			return nil, fmt.Errorf("undefined: %s", a.name)
		}
	}
	dst.vars[a.name] = v
	return
}
func (b Block) Eval(e *Env) (v Value, err error) {
	for _, x := range b {
		if v, err = x.Eval(e); err != nil {
			return nil, err
		}
	}
	return
}
func (i If) Eval(e *Env) (Value, error) {
	c, err := i.cond.Eval(e)
	if err != nil {
		return nil, err
	}
	if truthy(c) {
		return i.then.Eval(&Env{map[string]Value{}, e})
	}
	return i.els.Eval(&Env{map[string]Value{}, e})
}
func (w While) Eval(e *Env) (Value, error) {
	for {
		if c, err := w.cond.Eval(e); err != nil || !truthy(c) {
			return nil, err
		}
		if _, err := w.body.Eval(&Env{map[string]Value{}, e}); err != nil {
			return nil, err
		}
	}
}
func (r Return) Eval(e *Env) (Value, error) {
	v, err := r.x.Eval(e)
	if err != nil {
		return nil, err
	}
	return nil, returned{v}
}
func (f FnLit) Eval(e *Env) (Value, error) { return &Func{f.params, f.body, e}, nil }
func (c Call) Eval(e *Env) (Value, error) {
	f, err := c.fn.Eval(e)
	if err != nil {
		return nil, err
	}
	args := make([]Value, len(c.args))
	for i, a := range c.args {
		if args[i], err = a.Eval(e); err != nil {
			return nil, err
		}
	}
	switch f := f.(type) {
	case Builtin:
		return f(args...)
	case *Func:
		if len(args) != len(f.params) {
			return nil, fmt.Errorf("want %d args, got %d", len(f.params), len(args))
		}
		env := &Env{make(map[string]Value, len(args)), f.env}
		for i, p := range f.params {
			env.vars[p] = args[i]
		}
		v, err := f.body.Eval(env)
		var ret returned
		if errors.As(err, &ret) {
			return ret.v, nil
		}
		return v, err
	}
	return nil, fmt.Errorf("%w: call of %T", ErrType, f)
}

type Parser struct {
	toks []Token
	pos  int
}

var prec = map[string]int{"||": 1, "&&": 2, "==": 3, "!=": 3, "<": 4, ">": 4, "<=": 4, ">=": 4, "+": 5, "-": 5, "*": 6, "/": 6, "%": 6}

func (p *Parser) peek() Token { return p.toks[p.pos] }
func (p *Parser) next() (t Token) {
	t = p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return
}
func (p *Parser) accept(s string) bool {
	if t := p.peek(); t.Text == s && t.Kind != String {
		p.pos++
		return true
	}
	return false
}
func (p *Parser) expect(s string) {
	if !p.accept(s) {
		panic(SyntaxError{p.peek(), "expected " + s})
	}
}
func (p *Parser) block() (b Block) {
	p.expect("{")
	for !p.accept("}") {
		b = append(b, p.stmt())
	}
	return
}
func (p *Parser) params() (ps []string) {
	p.expect("(")
	for !p.accept(")") {
		if len(ps) > 0 {
			p.expect(",")
		}
		ps = append(ps, p.next().Text)
	}
	return
}
func (p *Parser) stmt() Expr {
	defer p.accept(";")
	switch t := p.peek(); {
	case t.Kind == Keyword && t.Text == "let":
		p.next()
		n := p.next()
		p.expect("=")
		return Assign{n.Text, p.expr(0), true}
	case p.accept("return"):
		return Return{p.expr(0)}
	case p.accept("while"):
		return While{p.expr(0), p.block()}
	case t.Kind == Ident && p.toks[p.pos+1].Text == "=":
		p.pos += 2
		return Assign{name: t.Text, x: p.expr(0)}
	}
	return p.expr(0)
}
func (p *Parser) expr(min int) Expr {
	l := p.primary()
	for {
		op := p.peek()
		q, ok := prec[op.Text]
		if !ok || op.Kind != Op || q <= min {
			return l
		}
		p.next()
		l = Binary{op.Text, l, p.expr(q)}
	}
}
func (p *Parser) primary() (x Expr) {
	switch t := p.next(); t.Kind {
	case Number:
		f, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			panic(SyntaxError{t, errors.Unwrap(err).Error()})
		}
		x = Lit{f}
	case String:
		x = Lit{t.Text[1 : len(t.Text)-1]}
	case Ident:
		x = Var(t.Text)
	case Keyword:
		switch t.Text {
		case "true", "false":
			x = Lit{t.Text == "true"}
		case "fn":
			x = FnLit{p.params(), p.block()}
		case "if":
			i := If{cond: p.expr(0), then: p.block()}
			if p.accept("else") {
				if p.peek().Text == "if" {
					i.els = Block{p.primary()}
				} else {
					i.els = p.block()
				}
			}
			return i
		default:
			panic(SyntaxError{t, "unexpected keyword"})
		}
	case Op:
		switch t.Text {
		case "-", "!":
			return Unary{t.Text, p.primary()}
		case "(":
			x = p.expr(0)
			p.expect(")")
		default:
			panic(SyntaxError{Tok: t, Msg: "unexpected operator"})
		}
	default:
		panic(SyntaxError{t, "unexpected " + t.Kind.String()})
	}
	for p.accept("(") {
		c := Call{fn: x}
		for !p.accept(")") {
			if len(c.args) > 0 {
				p.expect(",")
			}
			c.args = append(c.args, p.expr(0))
		}
		x = c
	}
	return x
}
func Parse(src string) (b Block, err error) {
	toks, err := Lex(src)
	if err != nil {
		return nil, err
	}
	defer func() {
		switch r := recover().(type) {
		case nil:
		case SyntaxError:
			b, err = nil, r
		default:
			panic(r)
		}
	}()
	p := &Parser{toks: toks}
	for p.peek().Kind != EOF {
		b = append(b, p.stmt())
	}
	return
}

type Interp struct {
	*Env
	out   io.Writer
	calls int
}

func NewInterp(w io.Writer) *Interp {
	in := &Interp{Env: &Env{vars: map[string]Value{}}, out: w}
	in.vars["print"] = Builtin(func(args ...Value) (Value, error) {
		in.calls++
		fmt.Fprintln(in.out, append([]Value{">"}, args...)...)
		return len(args), nil
	})
	in.vars["len"] = Builtin(func(a ...Value) (Value, error) {
		if s, ok := a[0].(string); ok {
			return float64(len(s)), nil
		}
		return nil, ErrType
	})
	return in
}
func (in *Interp) Run(src string) (Value, error) {
	b, err := Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	return b.Eval(in.Env)
}

func main() {
	in := NewInterp(os.Stdout)
	progs := []string{
		"1 + 2 * 3 - -4 / 2", "let x = 5; x = x * 2; x >= 10 && x != 11", `"a" + 1 + true`,
		"let fib = fn(n) { if n < 2 { return n }; fib(n-1) + fib(n-2) }; fib(15)",
		"let mk = fn() { let c = 0; fn() { c = c + 1; c } }; let a = mk(); let b = mk(); a(); a(); b(); print(a(), b())",
		"let i = 0; let s = 0; while i < 10 { i = i + 1; if i % 2 == 0 { s = s + i } else if i == 7 { s = s + 100 } else { 0 } }; s",
		"print(len(\"héllo\"), !false, 1/0, -(1/0)) # comment", "y", "1 + (2", `"abc`, "let q = 1.2.3", "5(1)", `"a" * 2`, "fib(1, 2)", "\n\n  let = ", "return 3", "", "len(1)",
	}
	for i, p := range progs {
		v, err := in.Run(p)
		var se SyntaxError
		fmt.Printf("%2d %v %v syntax=%t type=%t\n", i, v, err, errors.As(err, &se), errors.Is(err, ErrType))
	}
	fmt.Println(in.calls, len(in.vars), kindNames[len(kindNames)-1])
	var s scanner.Scanner
	s.Init(strings.NewReader("x := 3.14 // c\n'a' \"s\""))
	for t := s.Scan(); t != scanner.EOF; t = s.Scan() {
		fmt.Print(s.Position, " ", scanner.TokenString(t), " ", s.TokenText(), "; ")
	}
	fmt.Println()
}
