package main

import (
	"fmt"
	"strings"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"
)

const src = `local x = {
  5, 6 }
local y = -
  x[1]
local z = not
  (x[2] == 6)
local n = #
  x
print(y,
  z,
  n)
local function f(a)
  return -
     a
end
print(f(3))
`

func expr(ind string, e ast.Expr) {
	if e == nil {
		return
	}
	fmt.Printf("%s%T line %d last %d\n", ind, e, e.Line(), e.LastLine())
	switch t := e.(type) {
	case *ast.UnaryMinusOpExpr:
		expr(ind+"  ", t.Expr)
	case *ast.UnaryNotOpExpr:
		expr(ind+"  ", t.Expr)
	case *ast.UnaryLenOpExpr:
		expr(ind+"  ", t.Expr)
	case *ast.FuncCallExpr:
		expr(ind+"  ", t.Func)
		for _, a := range t.Args {
			expr(ind+"  ", a)
		}
	case *ast.RelationalOpExpr:
		expr(ind+"  ", t.Lhs)
		expr(ind+"  ", t.Rhs)
	case *ast.FunctionExpr:
		stmts(ind+"  ", t.Stmts)
	}
}

func stmts(ind string, ss []ast.Stmt) {
	for _, s := range ss {
		fmt.Printf("%s%T line %d last %d\n", ind, s, s.Line(), s.LastLine())
		switch t := s.(type) {
		case *ast.LocalAssignStmt:
			for _, e := range t.Exprs {
				expr(ind+"  ", e)
			}
		case *ast.FuncCallStmt:
			expr(ind+"  ", t.Expr)
		case *ast.ReturnStmt:
			for _, e := range t.Exprs {
				expr(ind+"  ", e)
			}
		}
	}
}

func line(name string, outer, inner ast.PositionHolder) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	inner.SetLine(3)
	inner.SetLastLine(4)
	outer.SetLine(7)
	outer.SetLastLine(9)
	fmt.Println(name, "outer", outer.Line(), outer.LastLine(), "inner", inner.Line(), inner.LastLine())
}

// A syntax tree a program builds itself: each outer node keeps its own line.
func built() {
	in := func() *ast.NumberExpr { return &ast.NumberExpr{Value: "1"} }
	a, b, c, d := in(), in(), in(), in()
	var e ast.Expr = &ast.UnaryMinusOpExpr{Expr: a}
	line("minus", e, a)
	e = &ast.UnaryNotOpExpr{Expr: b}
	line("not", e, b)
	e = &ast.UnaryLenOpExpr{Expr: c}
	line("len", e, c)
	var s ast.Stmt = &ast.FuncCallStmt{Expr: d}
	line("call", s, d)
	line("empty", &ast.UnaryMinusOpExpr{}, in())
}

func main() {
	chunk, err := parse.Parse(strings.NewReader(src), "a.lua")
	if err != nil {
		fmt.Println(err)
		return
	}
	stmts("", chunk)
	built()
	p, err := lua.Compile(chunk, "a.lua")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(p.DbgSourcePositions)
	L := lua.NewState()
	defer L.Close()
	if err := L.DoString(src); err != nil {
		fmt.Println(err)
	}
	for _, bad := range []string{"local t = {}\nlocal u = -\n\n  t\n", "local t\nlocal u = #\n\n\n  t\nprint(u)", "print(\n not nil,\n -\n nil)"} {
		fmt.Println(L.DoString(bad))
	}
}
