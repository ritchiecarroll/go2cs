package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Kind int

const (
	NUM Kind = iota + 1
	OP
	LP
	RP
	IDENT
	EOF
)

//go:generate stringer
var kindNames = [...]string{NUM: "NUM", OP: "OP", LP: "LP", RP: "RP", IDENT: "IDENT", EOF: "EOF"}

func (k Kind) String() string { return kindNames[k] }

type Token struct {
	Kind Kind
	Text string
	Pos  int
}
type Lexer struct {
	src []rune
	pos int
}

func (l *Lexer) Next() (tok Token, err error) {
	for l.pos < len(l.src) && unicode.IsSpace(l.src[l.pos]) {
		l.pos++
	}
	tok.Pos = l.pos
	if l.pos >= len(l.src) {
		tok.Kind = EOF
		return
	}
	switch c := l.src[l.pos]; {
	case unicode.IsDigit(c) || c == '.':
		start := l.pos
		for l.pos < len(l.src) && (unicode.IsDigit(l.src[l.pos]) || l.src[l.pos] == '.') {
			l.pos++
		}
		return Token{NUM, string(l.src[start:l.pos]), start}, nil
	case unicode.IsLetter(c):
		start := l.pos
		for ; l.pos < len(l.src) && unicode.IsLetter(l.src[l.pos]); l.pos++ {
		}
		return Token{IDENT, string(l.src[start:l.pos]), start}, nil
	case strings.ContainsRune("+-*/^", c):
		l.pos++
		return Token{OP, string(c), l.pos - 1}, nil
	case c == '(', c == ')':
		l.pos++
		k := LP
		if c == ')' {
			k = RP
		}
		return Token{Kind: k, Text: string(c), Pos: l.pos - 1}, nil
	default:
		return tok, &SyntaxError{Pos: l.pos, Msg: fmt.Sprintf("unexpected %q", c)}
	}
}

type SyntaxError struct {
	Pos int
	Msg string
}

func (e *SyntaxError) Error() string { return "at " + strconv.Itoa(e.Pos) + ": " + e.Msg }

type Node interface{ Eval(env map[string]float64) (float64, error) }
type (
	Num    float64
	Var    string
	BinOp  struct {
		Op   byte
		L, R Node
	}
	Unary struct{ X Node }
)

func (n Num) Eval(map[string]float64) (float64, error) { return float64(n), nil }
func (v Var) Eval(env map[string]float64) (float64, error) {
	if x, ok := env[string(v)]; ok {
		return x, nil
	}
	return 0, fmt.Errorf("undefined: %s", v)
}
func (u Unary) Eval(env map[string]float64) (float64, error) {
	x, err := u.X.Eval(env)
	return -x, err
}
func (b *BinOp) Eval(env map[string]float64) (float64, error) {
	l, err := b.L.Eval(env)
	if err != nil {
		return 0, err
	}
	r, err := b.R.Eval(env)
	if err != nil {
		return 0, err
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
			return 0, errDiv
		}
		return l / r, nil
	}
	return 0, fmt.Errorf("bad op %c", b.Op)
}

var errDiv = errors.New("division by zero")

type Parser struct {
	toks []Token
	i    int
}

var prec = map[string]int{"+": 1, "-": 1, "*": 2, "/": 2}

func (p *Parser) peek() Token { return p.toks[p.i] }
func (p *Parser) next() Token { t := p.toks[p.i]; p.i++; return t }
func (p *Parser) expr(min int) (Node, error) {
	var left Node
	switch t := p.next(); t.Kind {
	case NUM:
		f, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			return nil, err
		}
		left = Num(f)
	case IDENT:
		left = Var(t.Text)
	case OP:
		if t.Text != "-" {
			return nil, &SyntaxError{t.Pos, "unexpected operator " + t.Text}
		}
		x, err := p.expr(3)
		if err != nil {
			return nil, err
		}
		left = Unary{x}
	case LP:
		n, err := p.expr(0)
		if err != nil {
			return nil, err
		}
		if c := p.next(); c.Kind != RP {
			return nil, &SyntaxError{c.Pos, "want ) got " + c.Kind.String()}
		}
		left = n
	default:
		return nil, &SyntaxError{Pos: t.Pos, Msg: "unexpected " + t.Kind.String()}
	}
	for p.peek().Kind == OP && prec[p.peek().Text] > min {
		op := p.next()
		right, err := p.expr(prec[op.Text])
		if err != nil {
			return nil, err
		}
		left = &BinOp{op.Text[0], left, right}
	}
	return left, nil
}
func parse(s string) (Node, error) {
	lx := Lexer{src: []rune(s)}
	var toks []Token
	for {
		t, err := lx.Next()
		if err != nil {
			return nil, fmt.Errorf("lex %q: %w", s, err)
		}
		toks = append(toks, t)
		if t.Kind == EOF {
			break
		}
	}
	p := &Parser{toks: toks}
	n, err := p.expr(0)
	if err == nil && p.peek().Kind != EOF {
		err = &SyntaxError{p.peek().Pos, "trailing " + p.peek().Text}
	}
	return n, err
}
func show(n Node) string {
	switch n := n.(type) {
	case Num:
		return fmt.Sprint(float64(n))
	case Var:
		return string(n)
	case Unary:
		return "(-" + show(n.X) + ")"
	case *BinOp:
		return "(" + show(n.L) + string(n.Op) + show(n.R) + ")"
	default:
		return fmt.Sprintf("%T", n)
	}
}

func main() {
	env := map[string]float64{"x": 3, "pi": 3.14}
	for _, s := range []string{"1 + 2 * 3", "(1+2)*3 - -x", "8/4/2", "2*pi*x", "1/0", "y+1", "3 +", "(1", "2 $ 3", "1.2.3", "4 5", "* 2"} {
		n, err := parse(s)
		var se *SyntaxError
		if errors.As(err, &se) {
			fmt.Printf("%-14s syntax pos=%d %v\n", s, se.Pos, err)
			continue
		} else if err != nil {
			fmt.Printf("%-14s %v\n", s, err)
			continue
		}
		v, err := n.Eval(env)
		fmt.Printf("%-14s %s = %.4g %v\n", s, show(n), v, err)
	}
	fmt.Println(NUM, EOF, Token{NUM, "1", 0}, []Kind{LP, RP}, len(kindNames), kindNames[0] == "")
}
