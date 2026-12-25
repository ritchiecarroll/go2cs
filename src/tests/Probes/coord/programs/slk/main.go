// slk: go.starlark.net and github.com/d5/tengo/v2, two interpreters, beside Go.
package main

import (
	"context"
	"fmt"

	"github.com/d5/tengo/v2"
	"github.com/d5/tengo/v2/stdlib"
	"go.starlark.net/resolve"
	"go.starlark.net/starlark"
	"go.starlark.net/starlarkjson"
	"go.starlark.net/starlarkstruct"
	"go.starlark.net/syntax"
)

var stars = []string{
	"def fib(n):\n  a, b = 0, 1\n  r = []\n  for _ in range(n):\n    r.append(a)\n    a, b = b, a + b\n  return r\nx = fib(20)\nprint(x)\n",
	"d = {'a': 1, 'b': [1, 2, 3], (1, 2): 'tuple'}\nprint(d, len(d), d['b'][1:], sorted(['b', 'a', 'c'], reverse=True))\nfor k, v in d.items():\n  print(type(k), v)\n",
	"print([x * y for x in range(4) for y in range(3) if x != y])\nprint({k: k * k for k in range(4)}, 'abc'.upper(), 'a,b'.split(','), '%s-%d-%r' % ('s', 7, 'q'))\n",
	"print(1 << 100, 7 // 2, -7 // 2, 7 % -3, 1.5 + 2, 10 / 4, 0x1f, 1e3, float('inf'), int('42') + 1, hash('abc'))\n",
	"s = struct(name='n', val=3)\nprint(s, s.name, hasattr(s, 'val'), dir(s))\nprint(json.encode({'a': [1, None, True, 2.5, 'é']}), json.decode('{\"x\": [1, 2.0, null]}'))\n",
	"def f(*args, **kw):\n  return (args, kw)\nprint(f(1, 2, a=3), (lambda v: v + 1)(4), max(3, 9, 2), any([0, 1]), all([]), zip([1, 2], 'ab'.elems()), enumerate(['p', 'q']))\n",
	"x = [1, 2]\nx[5]\n",
	"def g():\n  return 1 // 0\ng()\n",
	"print('a'\n",
	"y = undefined_name\n",
	"l = [3, 1, 2]\nl2 = l\nl2.append(0)\nprint(l, l == l2, l is l2)\n",
	"print(set([1, 2, 2, 3]) | set([5]), 3 in set([3]), 'ell' in 'hello', not None)\nfail('stop', 4)\n",
	"print(''.join([chr(ord('a') + i) for i in range(5)]), repr('q\\n\"'), 'x'.center(5, '*') if hasattr('x', 'center') else 'no', b'\\x00\\xff')\n",
}

var tengos = []string{
	`fmt := import("fmt"); a := [1, 2, {b: 3}]; each := func(s, f) { for x in s { f(x) } }; each(a, func(x) { fmt.println(x) })`,
	`text := import("text"); out := text.join(text.split("a,b,c", ","), "-") + text.to_upper("x") + string(3.5) + "é"[0:1]`,
	`math := import("math"); out := [math.sqrt(2.0), math.pi, 7 / 2, 7 % 3, 1 << 4, 5 & 3, 5 ^ 1, -3 >> 1, 1.0 / 3]`,
	`fib := func(x) { return x < 2 ? x : fib(x-1) + fib(x-2) }; out := fib(18)`,
	`m := {a: 1}; m.b = [1,2]; m.b[1] = "z"; delete(m, "a"); out := [m, len(m), is_map(m), type_name(m), immutable([1])]`,
	`e := error("bad"); out := [is_error(e), e.value, undefined == e.nothing, copy([1,2]), append([1], 2, 3), splice([1,2,3], 1, 1)]`,
	`json := import("json"); out := [string(json.encode({a: [1, true, undefined]})), json.decode("[1, 2.5, \"q\"]"), format("%05d|%x|%v", 42, 255, [1])]`,
	`out := 1 +`,
	`a := 1; a := 2`,
	`x := [1]; x[3] = 1`,
	`out := 0; for i := 0; i < 5; i++ { if i == 2 { continue }; if i == 4 { break }; out += i }`,
	`out := 1 / 0`,
	`s := 0; for k, v in {x: 1, y: 2} { s += v }; out := s; c := 'a'; out2 := c + 1`,
}

func main() {
	resolve.AllowSet = true
	opts := &syntax.FileOptions{Set: true, While: true, TopLevelControl: true, GlobalReassign: true, Recursion: true}
	pre := starlark.StringDict{"struct": starlark.NewBuiltin("struct", starlarkstruct.Make), "json": starlarkjson.Module}
	for i, src := range stars {
		thread := &starlark.Thread{Name: "t", Print: func(_ *starlark.Thread, msg string) { fmt.Println("  ", msg) }}
		globals, err := starlark.ExecFileOptions(opts, thread, fmt.Sprintf("s%d.star", i), src, pre)
		fmt.Println("star", i, globals.Keys(), err)
		if e, ok := err.(*starlark.EvalError); ok {
			fmt.Println(e.Backtrace())
		}
	}
	for i, src := range tengos {
		s := tengo.NewScript([]byte(src))
		s.SetImports(stdlib.GetModuleMap(stdlib.AllModuleNames()...))
		c, err := s.RunContext(context.Background())
		fmt.Println("tengo", i, err)
		if err == nil {
			fmt.Println("  ", c.Get("out").Value(), c.Get("out").ValueType(), c.Get("out2").Value())
		}
	}
	v, err := tengo.Eval(context.Background(), `a * 2 + b.c`, map[string]interface{}{"a": 4, "b": map[string]interface{}{"c": 1}})
	fmt.Println(v, err)
}
