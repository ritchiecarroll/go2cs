package main

import (
	"fmt"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm"
)

type Tweet struct {
	Text string
	Date time.Time `expr:"timestamp"`
	Len  int
}

type Env struct {
	Tweets []Tweet
	Name   string
	Map    map[string]int
	F      float64
	Opt    *Tweet
}

func (Env) Format(t time.Time) string { return t.Format(time.RFC822) }

type patcher struct{ n int }

func (p *patcher) Visit(node *ast.Node) {
	if n, ok := (*node).(*ast.IntegerNode); ok && n.Value == 42 {
		p.n++
		ast.Patch(node, &ast.StringNode{Value: "answer"})
	}
}

func main() {
	env := map[string]any{"greet": "Hello, %v!", "names": []string{"world", "you"}, "sprintf": fmt.Sprintf, "n": 7, "f": 2.5, "nested": map[string]any{"a": []any{1, "x", nil}}, "nilv": nil}
	for _, code := range []string{`sprintf(greet, names[0])`, `n + f`, `n / 2`, `n % 4 + 2 ** 3`, `1..5`, `filter(1..10, # % 3 == 0)`, `map(names, upper(#) + "!")`, `all(names, len(#) > 2) and not none(names, # == "you")`, `reduce(1..4, #acc + #, 10)`, `names | map(len(#)) | sum()`, `nested.a[1] ?? "d"`, `nested?.b?.c`, `nilv ?? "default"`, `n > 5 ? "big" : "small"`, `"wo" in names[0] || "world" matches "^w.*d$"`, `names[-1:]`, `{"a": n, "b": [1, 2]}.b[1]`, `let x = n * 2; x + 1`, `sortBy([{"v": 3}, {"v": 1}], .v)[0].v`, `groupBy(1..5, # % 2)`, `split("a,b", ",") | join("-")`, `trim("  x ") + string(1.50) + toJSON({"k": [1]})`, `int("42") + float("1.5")`, `date("2026-12-24").Year()`, `duration("90m").Hours()`, `find(1..9, # > 4)`, `findIndex(names, # == "you")`, `count(1..9, # > 4)`, `first(names) + last(names)`, `max(1, 5, 3) - min(4, 2) + abs(-3) + ceil(1.2) + floor(1.8) + round(2.5)`, `"a" < "b" and [1, 2] == [1, 2]`, `n in [1, 7]`, `not (n in {"7": 1})`, `0x1F + 0b11 + 1_000 + 1e3`, `"tab\t\u00e9" + 'q'`, `median([1, 9, 3])`, `take(names, 1)`, `uniq([1, 1, 2])`, `fromJSON('{"z": [1.5]}').z`, `reverse(1..3)`, `flatten([1, [2, [3]]])`,
		`n +`, `names[9]`, `n + "x"`, `unknown(1)`, `nested.a.b.c`, `1 / 0`, `names[0].Foo`} {
		out, err := expr.Eval(code, env)
		fmt.Printf("%s => %v (%T)", code, out, out)
		if err != nil {
			fmt.Printf(" error: %v", err)
		}
		fmt.Println()
	}
	code := `filter(Tweets, {len(.Text) > 2 and .timestamp.Year() == 2026}) | map({.Text + " " + Format(.timestamp)})`
	program, err := expr.Compile(code, expr.Env(Env{}))
	if err != nil {
		panic(err)
	}
	e := Env{Tweets: []Tweet{{"Oh My God!", time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC), 1}, {"no", time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC), 2}, {"How you doin?", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 3}}, Map: map[string]int{"k": 1}, F: 1.5}
	fmt.Println(expr.Run(program, e))
	fmt.Println(program.Disassemble()[:200])
	for _, c := range []string{`Name + 1`, `Foo`, `Map.k + F`, `Opt?.Text ?? "none"`, `Tweets[0].Nope`, `sum(Tweets, .Len)`, `Name == 1`} {
		p, err := expr.Compile(c, expr.Env(Env{}))
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(expr.Run(p, e))
	}
	_, err = expr.Compile(`1 + 1`, expr.AsBool())
	fmt.Println(err)
	pt := &patcher{}
	p, err := expr.Compile(`[42, 1 + 1, true && false]`, expr.Patch(pt))
	fmt.Println(pt.n, err)
	m := vm.VM{}
	fmt.Println(m.Run(p, nil))
	double := expr.Function("double", func(a ...any) (any, error) { return a[0].(int) * 2, nil }, new(func(int) int))
	p, err = expr.Compile(`double(21)`, double)
	fmt.Println(expr.Run(p, nil))
	_, err = expr.Compile(`double("x")`, double)
	fmt.Println(err)
}
