// mdk: goldmark, chroma, participle and kong beside Go.
package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/alecthomas/kong"
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

const md = "# Title *em*\n\nPara with **bold**, `code`, [link](http://x.y \"t\") and ![img](a.png).\nHard  \nbreak &amp; &copy; <b>raw</b>\n\n" +
	"- one\n- two\n  1. nested\n  2. more\n\n- [ ] todo\n- [x] done\n\n> quote\n> more\n\n```go\nfunc main() {}\n```\n\n    indented\n\n" +
	"| a | b |\n|:--|--:|\n| 1 | ~~2~~ |\n\nTerm\n: Definition\n\nNote[^1] http://auto.link \"quotes\" -- dash...\n\n[^1]: The note.\n\n***\n\n<div>\nhtml\n</div>\n"

type Expr struct {
	Left *Term     `@@`
	Rest []*OpTerm `@@*`
}

type OpTerm struct {
	Op   string `@("+" | "-")`
	Term *Term  `@@`
}

type Term struct {
	Left *Factor     `@@`
	Rest []*OpFactor `@@*`
}

type OpFactor struct {
	Op     string  `@("*" | "/")`
	Factor *Factor `@@`
}

type Factor struct {
	Number *float64 `  @(Float|Int)`
	Var    *string  `| @Ident`
	Sub    *Expr    `| "(" @@ ")"`
}

func (e *Expr) eval(env map[string]float64) float64 {
	v := e.Left.eval(env)
	for _, r := range e.Rest {
		if r.Op == "+" {
			v += r.Term.eval(env)
		} else {
			v -= r.Term.eval(env)
		}
	}
	return v
}

func (t *Term) eval(env map[string]float64) float64 {
	v := t.Left.eval(env)
	for _, r := range t.Rest {
		if r.Op == "*" {
			v *= r.Factor.eval(env)
		} else {
			v /= r.Factor.eval(env)
		}
	}
	return v
}

func (f *Factor) eval(env map[string]float64) float64 {
	switch {
	case f.Number != nil:
		return *f.Number
	case f.Var != nil:
		return env[*f.Var]
	}
	return f.Sub.eval(env)
}

type INI struct {
	Properties []*Property `@@*`
	Sections   []*Section  `@@*`
}

type Section struct {
	Name       string      `"[" @Ident "]"`
	Properties []*Property `@@*`
}

type Property struct {
	Key   string `@Ident "="`
	Value Value  `@@`
}

type Value interface{ value() }

type String struct {
	S string `@String`
}

type Number struct {
	N float64 `@Float`
}

func (String) value() {}
func (Number) value() {}

type CLI struct {
	Verbose int      `short:"v" type:"counter" help:"More words."`
	Color   string   `enum:"auto,never,always" default:"auto" help:"Color (${enum})."`
	Tags    []string `short:"t" help:"Tags."`
	Add     struct {
		Force bool     `short:"f"`
		Paths []string `arg:"" name:"path" help:"Paths to add."`
	} `cmd:"" help:"Add files."`
	Rm struct {
		ID   int               `arg:"" help:"The id."`
		Opts map[string]string `help:"Options."`
	} `cmd:"" aliases:"del" help:"Remove one."`
}

func (c CLI) AfterApply() error { fmt.Println("after apply", c.Verbose); return nil }

func main() {
	g := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.DefinitionList, extension.Footnote, extension.Typographer),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()), goldmark.WithRendererOptions(ghtml.WithXHTML(), ghtml.WithUnsafe()))
	var buf bytes.Buffer
	fmt.Println(g.Convert([]byte(md), &buf))
	fmt.Println(buf.String())
	doc := g.Parser().Parse(text.NewReader([]byte(md)))
	kinds := map[string]int{}
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			kinds[n.Kind().String()]++
		}
		return ast.WalkContinue, nil
	})
	fmt.Println(kinds)

	src := map[string]string{"go": "package main\n\n// c\nfunc f(x int) string { return \"a\" + `b` }\n", "python": "def f(x):\n    '''doc'''\n    return x ** 2  # c\n",
		"json": `{"a": [1, true, null, "s"]}`, "bash": "for i in $(ls); do echo \"$i\"; done\n", "sql": "SELECT a, COUNT(*) FROM t WHERE b = 'x' GROUP BY a;"}
	names := []string{}
	for k := range src {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		lx := chroma.Coalesce(lexers.Get(name))
		it, err := lx.Tokenise(nil, src[name])
		if err != nil {
			fmt.Println(name, err)
			continue
		}
		toks := it.Tokens()
		for _, t := range toks {
			fmt.Printf("%s:%q ", t.Type, t.Value)
		}
		fmt.Println()
		var out bytes.Buffer
		err = html.New(html.WithClasses(true), html.WithLineNumbers(true)).Format(&out, styles.Get("monokai"), chroma.Literator(toks...))
		fmt.Println(out.String(), err)
		out.Reset()
		fmt.Println(formatters.TTY256.Format(&out, styles.Get("github"), chroma.Literator(toks...)), out.Len())
	}
	fmt.Println(lexers.Match("x.rs").Config().Name, lexers.Analyse("#!/usr/bin/env python\nimport os\n") != nil, len(lexers.Names(false)) > 200)

	p := participle.MustBuild[Expr]()
	fmt.Println(p.String())
	for _, s := range []string{"1 + 2 * 3", "(a - 1) / 4.5 * b", "2 *", "1 + (2", "x y"} {
		e, err := p.ParseString("e", s)
		if err != nil {
			fmt.Println(s, "->", err)
			continue
		}
		fmt.Println(s, "=", e.eval(map[string]float64{"a": 10, "b": 3}))
	}
	ip := participle.MustBuild[INI](participle.Lexer(lexer.MustSimple([]lexer.SimpleRule{{"Ident", `[a-zA-Z][a-zA-Z_\d]*`}, {"String", `"(?:\\.|[^"])*"`},
		{"Float", `\d+(?:\.\d+)?`}, {"Punct", `[][=]`}, {"comment", `[#;][^\n]*`}, {"whitespace", `\s+`}})), participle.Unquote("String"), participle.Union[Value](String{}, Number{}))
	ini, err := ip.ParseString("i", "a = \"x\"\nb = 1.5 # c\n[sec]\nk = \"v\\n\"\n")
	fmt.Println(err, len(ini.Properties), ini.Properties[0].Value, ini.Properties[1].Value, ini.Sections[0].Name, ini.Sections[0].Properties[0].Value)
	_, err = ip.ParseString("i", "a = = 1")
	fmt.Println(err)

	for _, args := range [][]string{{"add", "-f", "a", "b", "-vv", "--color=never"}, {"rm", "7", "--opts=a=1;b=2", "-t", "x,y"}, {"del", "q"}, {"add"}, {"nope"}, {"--color=pink", "add", "x"}} {
		var cli CLI
		var w strings.Builder
		k, err := kong.New(&cli, kong.Name("app"), kong.Description("An app."), kong.Writers(&w, &w), kong.Exit(func(c int) { fmt.Println("exit", c) }))
		if err != nil {
			fmt.Println("new", err)
			return
		}
		ctx, err := k.Parse(args)
		if err != nil {
			fmt.Println(args, "->", err)
			continue
		}
		fmt.Println(ctx.Command(), cli.Add.Force, cli.Add.Paths, cli.Rm.ID, cli.Rm.Opts, cli.Tags, cli.Color, cli.Verbose)
		ctx.PrintUsage(false)
		fmt.Println(w.String())
	}
}
