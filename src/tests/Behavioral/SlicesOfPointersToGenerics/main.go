// A []T parameter of a generic function whose constraint has methods, given a []*p: the function has the caller's slice, so a
// write that either makes during the call, through whatever path, is seen by the other, as in Go. Up to go2cs 1.26.12.1 it had
// an element-wise copy.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"

	"SlicesOfPointersToGenerics/lib"
)

type p struct {
	N  string
	on func()
}

func (x *p) Name() string {
	if x.on != nil {
		x.on()
	}
	return x.N
}

type v struct{ N string }

func (x v) Name() string { return x.N }

type opts struct{ F func() }

func (o opts) Run() { o.F() }

var shared []*p

func change() { shared[0] = &p{N: "changed"} }

func concrete[T lib.Namer](xs []T, o opts) string { o.Run(); return xs[0].Name() }
func declared[T lib.Namer](xs []T) string         { change(); return xs[0].Name() }
func element[T lib.Namer](xs ...T) string         { _ = xs[1].Name(); return xs[0].Name() }
func handed[T lib.Namer](xs []T, f func()) string { call(f); return xs[0].Name() }
func call(f func())                               { f() }
func waits[T lib.Namer](xs []T, go1, done chan bool) string {
	go1 <- true
	<-done
	return xs[0].Name()
}
func deferred[T lib.Namer](xs []T, f func()) (s string) {
	defer func() { s = xs[0].Name() }()
	defer f()
	return
}
func keeps[T lib.Namer](xs []T) func() string { return func() string { return xs[0].Name() } }

type visitor struct{ list *ast.BlockStmt }

func (w visitor) Visit(n ast.Node) ast.Visitor {
	if id, ok := n.(*ast.Ident); ok {
		fmt.Print(id.Name, " ")
		if id.Name == "a" {
			w.list.List[1] = &ast.ExprStmt{X: ast.NewIdent("inserted")}
		}
	}
	return w
}

func main() {
	fresh := func() ([]*p, func()) {
		s := []*p{{N: "x"}, {N: "y"}}
		return s, func() { s[0] = &p{N: "z"} }
	}
	s, f := fresh()
	fmt.Println(lib.Apply(s, f))
	s, f = fresh()
	fmt.Println(lib.ApplyV(f, s...))
	s, f = fresh()
	fmt.Println(concrete(s, opts{f}))
	shared, _ = fresh()
	fmt.Println(declared(shared))
	s, f = fresh()
	s[1].on = f
	fmt.Println(element(s...))
	s, f = fresh()
	fmt.Println(handed(s, f))
	s, f = fresh()
	a, b := make(chan bool), make(chan bool)
	go func() { <-a; f(); b <- true }()
	fmt.Println(waits(s, a, b))
	s, f = fresh()
	fmt.Println(deferred(s, f))
	s, f = fresh()
	k := keeps(s)
	f()
	fmt.Println(k())
	s, _ = fresh()
	fmt.Println(lib.Each(s, func(n lib.Namer) { s[1] = &p{N: "w"} }))
	lib.Rev(s...)
	fmt.Println(s[0].N, s[1].N, lib.Len(s), lib.Len([]v{{"abc"}}), lib.Len([]lib.Namer{v{"a"}, s[0]}), lib.Len[*p](nil))
	fmt.Println(lib.Apply([]v{{"v"}}, func() {}), element(v{"1"}, v{"2"}))

	e, err := parser.ParseExpr("func() { a; b; c }")
	if err != nil {
		panic(err)
	}
	body := e.(*ast.FuncLit).Body
	ast.Walk(visitor{body}, body)
	fmt.Println()
	fields, _ := parser.ParseExpr("func(m, n int, o string)")
	ast.Inspect(fields, func(n ast.Node) bool {
		if fl, ok := n.(*ast.Field); ok && len(fl.Names) == 2 {
			fmt.Print(fl.Names[0], " ")
		}
		if id, ok := n.(*ast.Ident); ok && id.Name == "m" {
			fields.(*ast.FuncType).Params.List[0].Names[1] = ast.NewIdent("new")
		}
		if id, ok := n.(*ast.Ident); ok {
			fmt.Print(id.Name, " ")
		}
		return true
	})
	fmt.Println()

	values()
	errorsToo()
}
