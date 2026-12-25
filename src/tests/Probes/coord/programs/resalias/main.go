package main

import (
	"fmt"

	"example.com/resalias/record"
	"example.com/resalias/safe"
	"example.com/resalias/union"
	"example.com/resalias/closed"
	"example.com/resalias/extension"
)

func use_record(a record.A, f record.F, p record.P) (record.B, record.E) {
	b := record.B{{V: 1}, record.T{V: 2}}
	b = append(b, *p)
	e := record.E{X: f(a["k"])}
	m := map[string]record.A{"m": {"n": {V: 3}}}
	i := any(b)
	_, isB := i.(record.B)
	switch v := any(a).(type) {
	case record.A:
		fmt.Print(len(v), " ")
	}
	c := make(record.A, 2)
	c["c"] = record.T{V: record.Max}
	n := new(record.B)
	l := []record.A{{"x": {V: 5}}, record.A{"y": {V: 6}}}
	g := record.GI{X: 7}
	pp := record.P(&record.T{V: 8})
	fn := record.F(func(t record.T) int { return t.V })
	z := record.Zero
	fmt.Println(m["m"]["n"].V, isB, c["c"].V, len(*n), l[0]["x"].V, l[1]["y"].V, g.X, pp.V, fn(*pp), z == nil)
	return b, e
}

func use_safe(a safe.A, f safe.F, p safe.P) (safe.B, safe.E) {
	b := safe.B{{V: 1}, safe.T{V: 2}}
	b = append(b, *p)
	e := safe.E{X: f(a["k"])}
	m := map[string]safe.A{"m": {"n": {V: 3}}}
	i := any(b)
	_, isB := i.(safe.B)
	switch v := any(a).(type) {
	case safe.A:
		fmt.Print(len(v), " ")
	}
	c := make(safe.A, 2)
	c["c"] = safe.T{V: safe.Max}
	n := new(safe.B)
	l := []safe.A{{"x": {V: 5}}, safe.A{"y": {V: 6}}}
	g := safe.GI{X: 7}
	pp := safe.P(&safe.T{V: 8})
	fn := safe.F(func(t safe.T) int { return t.V })
	z := safe.Zero
	fmt.Println(m["m"]["n"].V, isB, c["c"].V, len(*n), l[0]["x"].V, l[1]["y"].V, g.X, pp.V, fn(*pp), z == nil)
	return b, e
}

func use_union(a union.A, f union.F, p union.P) (union.B, union.E) {
	b := union.B{{V: 1}, union.T{V: 2}}
	b = append(b, *p)
	e := union.E{X: f(a["k"])}
	m := map[string]union.A{"m": {"n": {V: 3}}}
	i := any(b)
	_, isB := i.(union.B)
	switch v := any(a).(type) {
	case union.A:
		fmt.Print(len(v), " ")
	}
	c := make(union.A, 2)
	c["c"] = union.T{V: union.Max}
	n := new(union.B)
	l := []union.A{{"x": {V: 5}}, union.A{"y": {V: 6}}}
	g := union.GI{X: 7}
	pp := union.P(&union.T{V: 8})
	fn := union.F(func(t union.T) int { return t.V })
	z := union.Zero
	fmt.Println(m["m"]["n"].V, isB, c["c"].V, len(*n), l[0]["x"].V, l[1]["y"].V, g.X, pp.V, fn(*pp), z == nil)
	return b, e
}

func use_closed(a closed.A, f closed.F, p closed.P) (closed.B, closed.E) {
	b := closed.B{{V: 1}, closed.T{V: 2}}
	b = append(b, *p)
	e := closed.E{X: f(a["k"])}
	m := map[string]closed.A{"m": {"n": {V: 3}}}
	i := any(b)
	_, isB := i.(closed.B)
	switch v := any(a).(type) {
	case closed.A:
		fmt.Print(len(v), " ")
	}
	c := make(closed.A, 2)
	c["c"] = closed.T{V: closed.Max}
	n := new(closed.B)
	l := []closed.A{{"x": {V: 5}}, closed.A{"y": {V: 6}}}
	g := closed.GI{X: 7}
	pp := closed.P(&closed.T{V: 8})
	fn := closed.F(func(t closed.T) int { return t.V })
	z := closed.Zero
	fmt.Println(m["m"]["n"].V, isB, c["c"].V, len(*n), l[0]["x"].V, l[1]["y"].V, g.X, pp.V, fn(*pp), z == nil)
	return b, e
}

func use_extension(a extension.A, f extension.F, p extension.P) (extension.B, extension.E) {
	b := extension.B{{V: 1}, extension.T{V: 2}}
	b = append(b, *p)
	e := extension.E{X: f(a["k"])}
	m := map[string]extension.A{"m": {"n": {V: 3}}}
	i := any(b)
	_, isB := i.(extension.B)
	switch v := any(a).(type) {
	case extension.A:
		fmt.Print(len(v), " ")
	}
	c := make(extension.A, 2)
	c["c"] = extension.T{V: extension.Max}
	n := new(extension.B)
	l := []extension.A{{"x": {V: 5}}, extension.A{"y": {V: 6}}}
	g := extension.GI{X: 7}
	pp := extension.P(&extension.T{V: 8})
	fn := extension.F(func(t extension.T) int { return t.V })
	z := extension.Zero
	fmt.Println(m["m"]["n"].V, isB, c["c"].V, len(*n), l[0]["x"].V, l[1]["y"].V, g.X, pp.V, fn(*pp), z == nil)
	return b, e
}

func main() {
	{
		b, e := use_record(record.A{"k": {V: 4}}, func(t record.T) int { return t.V * 10 }, &record.T{V: 5})
		fmt.Println("record", len(b), b[2].V, e.X)
	}
	{
		b, e := use_safe(safe.A{"k": {V: 4}}, func(t safe.T) int { return t.V * 10 }, &safe.T{V: 5})
		fmt.Println("safe", len(b), b[2].V, e.X)
	}
	{
		b, e := use_union(union.A{"k": {V: 4}}, func(t union.T) int { return t.V * 10 }, &union.T{V: 5})
		fmt.Println("union", len(b), b[2].V, e.X)
	}
	{
		b, e := use_closed(closed.A{"k": {V: 4}}, func(t closed.T) int { return t.V * 10 }, &closed.T{V: 5})
		fmt.Println("closed", len(b), b[2].V, e.X)
	}
	{
		b, e := use_extension(extension.A{"k": {V: 4}}, func(t extension.T) int { return t.V * 10 }, &extension.T{V: 5})
		fmt.Println("extension", len(b), b[2].V, e.X)
	}
}
