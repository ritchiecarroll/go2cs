package main

import (
	"fmt"
	"time"
)

// AOT suspect case (R, 2026-11-28): an AST in typescript-go's shape. Node kinds are structs embedding a common Node
// base, held as interface values of POINTER type, walked by type switches and comma-ok assertions to concrete
// pointer types and to a second interface (interface-to-interface), with the embedded base's fields read through
// the pointer. In C# each case is a cast to a generic pointer box (ж<T>) or to an interface: the cast paths
// Native AOT answers at run time.

type Node struct {
	Kind   int
	Pos    int
	End    int
	Parent *Node
}

func (n *Node) base() *Node { return n }

type Expr interface{ base() *Node }

type Stmt interface {
	base() *Node
	isStmt()
}

type Ident struct {
	Node
	Name string
}

type Num struct {
	Node
	Val int
}

type Binary struct {
	Node
	Op   int
	L, R Expr
}

type Unary struct {
	Node
	Op int
	X  Expr
}

type Paren struct {
	Node
	X Expr
}

type Call struct {
	Node
	Fn   Expr
	Args []Expr
}

type ExprStmt struct {
	Node
	X Expr
}

type Return struct {
	Node
	X Expr
}

func (*ExprStmt) isStmt() {}
func (*Return) isStmt()   {}

var names = []string{"a", "bb", "ccc", "dddd", "ee", "f"}

func build(depth, seed int) Expr {
	if depth == 0 {
		if seed%2 == 0 {
			return &Num{Node: Node{Kind: 1, Pos: seed, End: seed + 1}, Val: seed % 97}
		}
		return &Ident{Node: Node{Kind: 2, Pos: seed, End: seed + 2}, Name: names[seed%len(names)]}
	}
	switch seed % 4 {
	case 0:
		return &Binary{Node: Node{Kind: 3, Pos: seed}, Op: seed % 3, L: build(depth-1, seed*3+1), R: build(depth-1, seed*5+2)}
	case 1:
		return &Unary{Node: Node{Kind: 4, Pos: seed}, Op: 1, X: build(depth-1, seed+7)}
	case 2:
		return &Paren{Node: Node{Kind: 5, Pos: seed}, X: build(depth-1, seed*7+3)}
	default:
		return &Call{Node: Node{Kind: 6, Pos: seed}, Fn: build(0, seed+1), Args: []Expr{build(depth-1, seed+11), build(depth-1, seed+13)}}
	}
}

func eval(e Expr) int {
	switch x := e.(type) {
	case *Num:
		return x.Val + x.Node.Kind
	case *Ident:
		return len(x.Name) + x.Pos
	case *Binary:
		l, r := eval(x.L), eval(x.R)
		switch x.Op {
		case 0:
			return l + r
		case 1:
			return l - r
		default:
			return l ^ r
		}
	case *Unary:
		return -eval(x.X)
	case *Paren:
		return eval(x.X) + x.base().Kind
	case *Call:
		s := eval(x.Fn)
		for _, a := range x.Args {
			s += eval(a)
		}
		return s
	}
	return 0
}

func run(rounds int) int {
	var stmts []any
	for i := 0; i < 16; i++ {
		e := build(7, i*31+5)
		if i%3 == 0 {
			stmts = append(stmts, &Return{Node: Node{Kind: 9, Pos: i}, X: e})
		} else {
			stmts = append(stmts, &ExprStmt{Node: Node{Kind: 8, Pos: i}, X: e})
		}
	}

	total := 0
	for r := 0; r < rounds; r++ {
		for _, s := range stmts {
			st, ok := s.(Stmt)
			if !ok {
				continue
			}
			if ret, ok := st.(*Return); ok {
				total += eval(ret.X) + ret.End
			} else if es, ok := st.(*ExprStmt); ok {
				total ^= eval(es.X) + es.base().Kind
			}
		}
	}
	return total
}

func main() {
	start := time.Now().UnixNano()

	total := run(100000)

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", total)
	fmt.Println("elapsed_ns:", elapsed)
}
