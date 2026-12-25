package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/Masterminds/sprig/v3"
	"github.com/PuerkitoBio/goquery"
	"github.com/alecthomas/chroma/v2/quick"
	"github.com/alecthomas/participle/v2"
	"github.com/dop251/goja"
	"github.com/expr-lang/expr"
	"github.com/hashicorp/hcl/v2/hclsimple"
	"github.com/jmespath/go-jmespath"
	"github.com/pelletier/go-toml/v2"
	"github.com/shopspring/decimal"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function/stdlib"
	"text/template"
)

func try(name string, f func() error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("== %s\n", name)
	if err := f(); err != nil {
		fmt.Printf("%s error: %v\n", name, err)
	}
}

type Svc struct {
	Name string   `hcl:"name,label"`
	Port int      `hcl:"port"`
	Tags []string `hcl:"tags,optional"`
}
type Conf struct {
	Region string `hcl:"region"`
	Svcs   []Svc  `hcl:"service,block"`
}

type Expr struct {
	Left *Term   `@@`
	Rest []*OpT  `@@*`
}
type OpT struct {
	Op   string `@("+" | "-")`
	Term *Term  `@@`
}
type Term struct {
	Num  *int    `  @Int`
	Name *string `| @Ident`
	Sub  *Expr   `| "(" @@ ")"`
}

func (e *Expr) String() string {
	s := e.Left.String()
	for _, r := range e.Rest {
		s = "(" + s + r.Op + r.Term.String() + ")"
	}
	return s
}
func (t *Term) String() string {
	switch {
	case t.Num != nil:
		return fmt.Sprint(*t.Num)
	case t.Name != nil:
		return *t.Name
	}
	return t.Sub.String()
}

func main() {
	try("goldmark", func() error {
		md := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote))
		var b bytes.Buffer
		err := md.Convert([]byte("# Title *x*\n\n| a | b |\n|---|:-:|\n| 1 | ~~2~~ |\n\n- [x] done\n- [ ] open\n\n```go\nfunc f() {}\n```\nText[^1] <https://go.dev>\n\n[^1]: note\n"), &b)
		fmt.Println(b.String())
		return err
	})
	try("chroma", func() error {
		return quick.Highlight(os.Stdout, "package main\n\nfunc main() { x := \"a\\n\"; _ = x + `b` // c\n}\n", "go", "html", "monokai")
	})
	try("chroma-term", func() error {
		return quick.Highlight(os.Stdout, "def f(a, b=2):\n    return [a, *b]  # x\n", "python", "terminal256", "github")
	})
	try("hcl", func() error {
		var c Conf
		err := hclsimple.Decode("a.hcl", []byte("region = \"eu-${1+2}\"\nservice \"web\" {\n  port = 80 * 2\n  tags = [\"a\", upper]\n}\n"), nil, &c)
		fmt.Printf("%+v %v\n", c, err)
		c = Conf{}
		err = hclsimple.Decode("a.hcl", []byte("region = \"eu-${1+2}\"\nservice \"web\" {\n  port = 80 * 2\n  tags = [for x in [\"a\",\"b\"] : \"${x}!\"]\n}\nservice \"db\" { port = 5 }\n"), nil, &c)
		fmt.Printf("%+v\n", c)
		return err
	})
	try("cty", func() error {
		v := cty.ObjectVal(map[string]cty.Value{"a": cty.NumberIntVal(3), "b": cty.ListVal([]cty.Value{cty.StringVal("x"), cty.UnknownVal(cty.String)}), "c": cty.NullVal(cty.Bool)})
		fmt.Println(v.GoString(), v.Type().FriendlyName())
		j, err := stdlib.JSONEncode(cty.TupleVal([]cty.Value{cty.NumberFloatVal(1.5), cty.True}))
		if err != nil {
			return err
		}
		fmt.Println(j.AsString())
		s, err := stdlib.Format(cty.StringVal("%s-%04d"), cty.StringVal("k"), cty.NumberIntVal(42))
		fmt.Println(s.GoString())
		return err
	})
	try("expr", func() error {
		env := map[string]any{"xs": []int{1, 2, 3, 4}, "u": struct{ Name string }{"bo"}, "f": func(a int) int { return a * 10 }}
		for _, src := range []string{`filter(xs, # % 2 == 0)`, `sum(map(xs, # * 1.5))`, `u.Name + "!" matches "^b"`, `f(len(xs)) ?? 1`, `{"a": xs[1:3], "b": 2 ** 10}["a"]`, `xs contains 1`} {
			p, err := expr.Compile(src, expr.Env(env))
			if err != nil {
				fmt.Println(err)
				continue
			}
			r, err := expr.Run(p, env)
			fmt.Printf("%T %v %v\n", r, r, err)
		}
		return nil
	})
	try("goja", func() error {
		vm := goja.New()
		vm.Set("add", func(a, b int) int { return a + b })
		for _, src := range []string{
			`class A { #x=1; get x(){return this.#x} static s = 5 }; [new A().x, A.s, add(2,3)].join()`,
			`let m = new Map([[1,'a'],[2,'b']]); JSON.stringify([...m].map(([k,v])=>({k,v})))`,
			`(function*(){ yield 1; yield* [2,3] })().next().value + [...'añb'].length`,
			`'2024-01-02'.replace(/(\d+)-(\d+)/g, (_, a, b) => b + '/' + a)`,
			`(0.1+0.2).toFixed(20) + ' ' + 1e21 + ' ' + (255).toString(16) + ' ' + parseFloat('3.14abc') + ' ' + (1/3)`,
			`try { null.x } catch (e) { e.name + ': ' + e.message }`,
			`let s = 0; for (const x of [3,1,2].sort()) s = s*10 + x; s`,
			`Object.entries({a:1,b:[1,{c:2}]}).flat().length + typeof Symbol.iterator`,
			`new Date(0).toISOString() + ' ' + (10n**20n)`,
			`undefinedVar + 1`,
		} {
			v, err := vm.RunString("(()=>{ return eval(" + fmt.Sprintf("%q", src) + ") })()")
			fmt.Println(v, err)
		}
		return nil
	})
	try("jmespath", func() error {
		var d any = map[string]any{"p": []any{map[string]any{"n": "a", "v": 3.0}, map[string]any{"n": "b", "v": 9.0}}}
		r, err := jmespath.Search("p[?v > `4`].n | [0]", d)
		fmt.Println(r)
		r, err = jmespath.Search("max_by(p, &v).{x: n, y: v}", d)
		fmt.Println(r)
		return err
	})
	try("json", func() error {
		s, err := sjson.Set(`{"a":{"b":[1,2]}}`, "a.b.-1", map[string]int{"q": 1})
		fmt.Println(s, gjson.Get(s, "a.b.#"), gjson.Get(s, `a.b.@reverse|0.q`))
		return err
	})
	try("toml", func() error {
		var m map[string]any
		err := toml.Unmarshal([]byte("t = 1979-05-27T07:32:00Z\nx = 0xff\nf = 1e3\n[[a.b]]\nn = 'q'\n[[a.b]]\nn = \"\"\"\nw\"\"\"\n"), &m)
		b, _ := toml.Marshal(m)
		fmt.Println(string(b))
		var bad struct{ X int }
		e2 := toml.Unmarshal([]byte("x = 'a'\n"), &bad)
		fmt.Println(e2)
		return err
	})
	try("decimal", func() error {
		a := decimal.RequireFromString("10.25")
		b := decimal.NewFromFloat(3)
		fmt.Println(a.Div(b), a.Pow(b), a.Round(1), a.RoundBank(1), a.Mod(b), b.Cmp(a), a.Shift(20))
		return nil
	})
	try("semver", func() error {
		c, err := semver.NewConstraint(">=1.2, <2 || ~3.1-0")
		for _, s := range []string{"1.2.3", "2.0.0", "3.1.0-beta", "v1.9"} {
			v := semver.MustParse(s)
			fmt.Println(v, c.Check(v), v.IncMinor())
		}
		return err
	})
	try("sprig", func() error {
		t := template.Must(template.New("t").Funcs(sprig.TxtFuncMap()).Parse(`{{ list 3 1 2 | sortAlpha | join "-" }} {{ "hello world" | title | trunc 7 | quote }} {{ dict "a" 1 "b" (list 1 2) | toJson }} {{ add 1 2.7 "3" }} {{ "a,b" | splitList "," | last | repeat 3 | upper }} {{ sha256sum "x" }} {{ semver "1.2.3" | toString }} {{ "2006-01-02" | toDate "2006-01-02" | date "Jan 2" }}` + "\n"))
		return t.Execute(os.Stdout, nil)
	})
	try("goquery", func() error {
		d, err := goquery.NewDocumentFromReader(strings.NewReader(`<ul id=x><li class="a b">1<li>2<li class=a data-k="v">3</ul><p>t &amp; u`))
		if err != nil {
			return err
		}
		d.Find("ul#x > li.a:not(:first-child), p:contains('t')").Each(func(i int, s *goquery.Selection) { fmt.Println(i, s.Text(), s.AttrOr("data-k", "-")) })
		h, err := d.Find("ul").Html()
		fmt.Println(h)
		return err
	})
	try("participle", func() error {
		p, err := participle.Build[Expr]()
		if err != nil {
			return err
		}
		e, err := p.ParseString("", "1 + (x - 3) - y")
		fmt.Println(e, err)
		_, err = p.ParseString("f", "1 + ")
		fmt.Println(err)
		fmt.Println(p.String())
		return nil
	})
}
