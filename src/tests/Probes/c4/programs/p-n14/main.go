package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/scanner"
)

// ---- tiny interpreter: interfaces + recursion + errors
type Expr interface{ Eval(env Env) (Value, error) }
type Env map[string]Value
type Value interface{}
type (
	NumE  float64
	VarE  string
	BinE  struct {
		Op   rune
		L, R Expr
	}
	CallE struct {
		Fn   string
		Args []Expr
	}
	LetE struct {
		Name string
		V, B Expr
	}
)
type EvalErr struct {
	Op  string
	Err error
}

func (e *EvalErr) Error() string { return e.Op + ": " + e.Err.Error() }
func (e *EvalErr) Unwrap() error { return e.Err }

var ErrDiv = errors.New("div by zero")
var ErrUnbound = errors.New("unbound")

func (n NumE) Eval(Env) (Value, error) { return float64(n), nil }
func (v VarE) Eval(e Env) (Value, error) {
	if x, ok := e[string(v)]; ok {
		return x, nil
	}
	return nil, &EvalErr{string(v), ErrUnbound}
}
func (b *BinE) Eval(e Env) (v Value, err error) {
	defer func() {
		if err != nil {
			err = &EvalErr{string(b.Op), err}
		}
	}()
	l, err := b.L.Eval(e)
	if err != nil {
		return
	}
	r, err := b.R.Eval(e)
	if err != nil {
		return nil, err
	}
	switch l := l.(type) {
	case float64:
		r, ok := r.(float64)
		if !ok {
			return nil, fmt.Errorf("mismatch %T", r)
		}
		switch b.Op {
		case '+':
			return l + r, nil
		case '-':
			return l - r, nil
		case '*':
			return l * r, nil
		case '/':
			if r == 0 {
				return nil, ErrDiv
			}
			return l / r, nil
		}
	case string:
		return l + fmt.Sprint(r), nil
	}
	return nil, errors.New("bad op")
}
func (c CallE) Eval(e Env) (Value, error) {
	var vs []any
	for _, a := range c.Args {
		v, err := a.Eval(e)
		if err != nil {
			return nil, err
		}
		vs = append(vs, v)
	}
	if f, ok := funcs[c.Fn]; ok {
		return f(vs...)
	}
	return nil, fmt.Errorf("%w: %s", ErrUnbound, c.Fn)
}
func (l LetE) Eval(e Env) (Value, error) {
	v, err := l.V.Eval(e)
	if err != nil {
		return nil, err
	}
	e2 := Env{l.Name: v}
	for k, v := range e {
		if _, ok := e2[k]; !ok {
			e2[k] = v
		}
	}
	return l.B.Eval(e2)
}

var funcs map[string]func(...any) (Value, error)

func init() {
	funcs = map[string]func(...any) (Value, error){
		"max": func(a ...any) (Value, error) {
			m := a[0].(float64)
			for _, x := range a[1:] {
				m = max(m, x.(float64))
			}
			return m, nil
		},
		"str": func(a ...any) (Value, error) { return fmt.Sprint(a...), nil },
	}
}

type parser struct {
	s   scanner.Scanner
	tok rune
}

func (p *parser) next() { p.tok = p.s.Scan() }
func parse(src string) (e Expr, err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case error:
			err = r
		case string:
			err = errors.New(r)
		default:
			panic(r)
		}
	}()
	p := &parser{}
	p.s.Init(strings.NewReader(src))
	p.next()
	e = p.expr(0)
	if p.tok != scanner.EOF {
		panic("trailing " + p.s.TokenText())
	}
	return
}

var prec = map[rune]int{'+': 1, '-': 1, '*': 2, '/': 2}

func (p *parser) expr(min int) Expr {
	l := p.atom()
	for {
		op := p.tok
		q, ok := prec[op]
		if !ok || q <= min {
			return l
		}
		p.next()
		l = &BinE{op, l, p.expr(q)}
	}
}
func (p *parser) atom() Expr {
	t := p.s.TokenText()
	switch p.tok {
	case scanner.Int, scanner.Float:
		p.next()
		var f float64
		if _, err := fmt.Sscan(t, &f); err != nil {
			panic(err)
		}
		return NumE(f)
	case scanner.Ident:
		p.next()
		if t == "let" {
			n := p.s.TokenText()
			p.next()
			p.next()
			v := p.expr(0)
			p.next()
			return LetE{n, v, p.expr(0)}
		}
		if p.tok == '(' {
			c := CallE{Fn: t}
			for p.next(); p.tok != ')'; {
				c.Args = append(c.Args, p.expr(0))
				if p.tok == ',' {
					p.next()
				} else if p.tok != ')' {
					panic(fmt.Errorf("want ) at %v", p.s.Pos()))
				}
			}
			p.next()
			return c
		}
		return VarE(t)
	case '(':
		p.next()
		e := p.expr(0)
		if p.tok != ')' {
			panic("want )")
		}
		p.next()
		return e
	case '-':
		p.next()
		return &BinE{'-', NumE(0), p.expr(2)}
	}
	panic(fmt.Sprintf("unexpected %q", p.tok))
}

// ---- io plumbing
type upper struct{ io.Reader }

func (u upper) Read(b []byte) (int, error) {
	n, err := u.Reader.Read(b)
	copy(b, bytes.ToUpper(b[:n]))
	return n, err
}

type cw struct {
	io.Writer
	n int
}

func (c *cw) Write(b []byte) (int, error) { n, err := c.Writer.Write(b); c.n += n; return n, err }

type byLen []string

func (b byLen) Len() int           { return len(b) }
func (b byLen) Less(i, j int) bool { return len(b[i]) < len(b[j]) }
func (b byLen) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type Opt func(*Srv)
type Srv struct {
	port int
	name string
	mw   []func(H) H
}
type H func(string) string

func Port(p int) Opt { return func(s *Srv) { s.port = p } }
func Use(m ...func(H) H) Opt {
	return func(s *Srv) { s.mw = append(s.mw, m...) }
}
func New(o ...Opt) *Srv {
	s := &Srv{port: 80}
	for _, f := range o {
		f(s)
	}
	return s
}
func (s *Srv) Do(h H, in string) string {
	for i := len(s.mw) - 1; i >= 0; i-- {
		h = s.mw[i](h)
	}
	return h(in)
}
func tag(t string) func(H) H { return func(n H) H { return func(s string) string { return t + n(s) + t } } }

func main() {
	env := Env{"x": 3.0, "s": "str"}
	for _, src := range []string{"1+2*3", "(1+2)*3-4/2", "x/0", "y+1", "s+x", "-x*2", "max(1,x,2)*2", "let z = 5 ; z*z+x", "str(1,s)", "foo(1)", "1+", "(1", "1 2", "x-s", "max(s)"} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(src, "PANIC", r)
				}
			}()
			e, err := parse(src)
			if err != nil {
				fmt.Println(src, "parse:", err)
				return
			}
			v, err := e.Eval(env)
			var ee *EvalErr
			fmt.Printf("%s = %v (%T) err=%v div=%t unb=%t as=%t\n", src, v, v, err, errors.Is(err, ErrDiv), errors.Is(err, ErrUnbound), errors.As(err, &ee))
		}()
	}
	var b strings.Builder
	w := &cw{Writer: &b}
	n, err := io.Copy(w, io.LimitReader(upper{strings.NewReader("hello world")}, 7))
	fmt.Println(b.String(), n, err, w.n)
	pr, pw := io.Pipe()
	go func() { fmt.Fprint(pw, "piped"); pw.CloseWithError(errors.New("custom")) }()
	d, err := io.ReadAll(pr)
	fmt.Println(string(d), err)
	ss := byLen{"ccc", "a", "bb", "d"}
	sort.Stable(ss)
	fmt.Println(ss, sort.IsSorted(ss))
	sort.Sort(sort.Reverse(ss))
	fmt.Println(len(ss[0]))
	s := New(Port(8080), Use(tag("<"), tag("|")), func(s *Srv) { s.name = "n" })
	fmt.Println(s.port, s.name, s.Do(strings.ToUpper, "x"))
	_, err = os.Open("/no/such")
	var pe *os.PathError
	fmt.Println(err, errors.Is(err, os.ErrNotExist), errors.As(err, &pe), pe.Op, pe.Path)
	if len(d) == 5 {
		defer os.Exit(4)
	}
	defer fmt.Println("bye")
	panic(&EvalErr{"last", ErrDiv})
}
