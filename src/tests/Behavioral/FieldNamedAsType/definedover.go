package main

import (
	"fmt"
	"time"
)

type position struct{ line, col int }

// expr is the shape of mna/pigeon's parsers: its field has the type's own name, and other types are defined over it. They have
// that field, under the name C# gives it in expr.
type expr struct {
	pos  position
	expr any
}

type andExpr expr
type notExpr expr
type deepExpr notExpr

// expr is no field of its own type here.
type rule struct {
	name string
	expr any
}

var grammar = []*rule{
	{name: "a", expr: &andExpr{pos: position{1, 2}, expr: &notExpr{expr: deepExpr{position{line: 3}, "x"}}}},
	{"b", expr{expr: 5}},
}

func walk(e any) string {
	switch e := e.(type) {
	case *andExpr:
		return fmt.Sprint("and ", e.pos.line, " (", walk(e.expr), ")")
	case *notExpr:
		return fmt.Sprint("not ", e.pos, " (", walk(e.expr), ")")
	case deepExpr:
		return fmt.Sprint("deep ", e.pos.line, " ", e.expr)
	case expr:
		return fmt.Sprint("expr ", e.expr)
	}

	return fmt.Sprint(e)
}

// Duration embeds a type of its own name, and Timeout is defined over it.
type Duration struct{ time.Duration }
type Timeout Duration

func definedOver() {
	for _, r := range grammar {
		fmt.Println(r.name, walk(r.expr))
	}

	x := expr{expr: 1}
	y := notExpr(x)
	y.expr = "y"
	p := &x.expr
	*p = 3
	fmt.Println(x, y, expr(y).expr, x == expr{expr: 3})
	fmt.Printf("%+v %T\n", y, y)

	d := Timeout{time.Second}
	d.Duration += time.Minute
	fmt.Println(d.Duration, Duration(d).Seconds(), Timeout{Duration: 5}.Duration)
}
