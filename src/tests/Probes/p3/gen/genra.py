import os, sys
name, out, pk = sys.argv[1], sys.argv[2], sys.argv[3].split(',')
# pk entries: pkgname or pkgname=alias (alias used in main where a local declaration takes the name)
def w(p, s):
    os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'w').write(s)
w(f"{out}/go.mod", f"module {name}\n\ngo 1.26\n")
order = []
imps = []
body = []
for i, e in enumerate(pk):
    n, _, al = e.partition('=')
    q = al or n
    order.append(n)
    imps.append(f'\t{al+" " if al else ""}"{name}/{n}"')
    w(f"{out}/{n}/{n}.go", f'''package {n}

import "fmt"

type Enc struct{{ Count int }}

func (e *Enc) Encode(s string) string {{ e.Count++; return "{n} ptr " + s }}

type Plain struct{{ Name string }}

func (p Plain) Encode(s string) string {{ return "{n} " + p.Name + " " + s }}

type Func func(string) string

func (f Func) Encode(s string) string {{ return f(s) }}

type Level int

func (l Level) Encode(s string) string {{ return fmt.Sprint("{n} level ", int(l), " ", s) }}

type Box[T any] struct{{ V T }}

func (b Box[T]) Encode(s string) string {{ return fmt.Sprint("{n} box ", b.V, " ", s) }}

type Coder interface{{ Encode(string) string }}

type List []string

func (l List) Encode(s string) string {{ return fmt.Sprint("{n} list ", len(l), " ", s) }}

func Wrap(c Coder) Coder {{ return c }}

var Default Coder = Level({i})
''')
    body.append(f'''	{{
		p := &{q}.Enc{{}}
		list := []Encoder{{p, {q}.Plain{{Name: "x"}}, &{q}.Plain{{Name: "pp"}}, {q}.Func(func(s string) string {{ return "f " + s }}), {q}.Level(3),
			{q}.Box[int]{{V: 4}}, {q}.Box[string]{{V: "s"}}, &{q}.Box[Encoder]{{V: {q}.Level(1)}}, {q}.List{{"a", "b"}}}}
		for _, e := range list {{
			fmt.Printf("%T %s\\n", e, e.Encode("a"))
		}}
		var c {q}.Coder = p
		var mine Encoder = c
		var a any = {q}.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {{
		case {q}.Plain:
			kind = "plain " + v.Name
		case {q}.Coder:
			kind = "coder " + v.Encode("sw")
		}}
		h := holder{{{q}.Wrap({q}.Plain{{Name: "h"}})}}
		var he Encoder = h
		m := map[Encoder]int{{{q}.Level(3): 1, {q}.Plain{{Name: "x"}}: 2}}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], {q}.Default.Encode("d"))
		fmt.Println(all(p, p), all({q}.Level(1), {q}.Level(2)), first[{q}.Plain]({q}.Plain{{Name: "g"}}), use.Hold({q}.Level(9)).Encode("u"), p.Count)
	}}
''')
w(f"{out}/use/use.go", f'''package use

type Encoder interface{{ Encode(string) string }}

type held struct{{ e Encoder }}

func (h held) Encode(s string) string {{ return "held " + h.e.Encode(s) }}

func Hold(e Encoder) Encoder {{ return held{{e}} }}
''')
order.append("use")
main = f'''package main

import (
	"fmt"

{chr(10).join(sorted(imps, key=lambda s: s.split('"')[1]))}
	"{name}/use"
)

type Encoder interface{{ Encode(subject string) string }}

type token struct{{ kind int }}

type event struct{{ kind int }}

type parser struct{{ current token }}

func (p *parser) token() token {{ return p.current }}

func (p *parser) event() event {{ return event{{p.current.kind}} }}

type holder struct{{ Encoder }}

func all[E Encoder](es ...E) (out string) {{
	for _, e := range es {{
		out += e.Encode("g") + ";"
	}}
	return
}}

func first[E Encoder](e E) Encoder {{ return e }}

func main() {{
{"".join(body)}	q := &parser{{token{{7}}}}
	fmt.Println(q.token().kind, q.event().kind)
}}
'''
w(f"{out}/main.go", main)
w(f"{out}/order.txt", "\n".join(order + ["."]) + "\n")
