// opb: open policy agent's rego, bleve in memory, minify and gopher-lua beside Go.
package main

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/search/query"
	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/json"
	lua "github.com/yuin/gopher-lua"
)

const policy = `package app.authz

import rego.v1

default allow := false

allow if {
	input.method == "GET"
	some role in data.roles[input.user]
	role.name == "viewer"
}

allow if "admin" in {r.name | some r in data.roles[input.user]}

deny contains msg if {
	not allow
	msg := sprintf("%s may not %s", [input.user, input.method])
}

total := sum([x | some x in input.nums; x > 1])

sorted_names := sort([n | some n; data.roles[n]])

up := upper(concat("-", ["a", "b"]))
`

func opa() {
	ctx := context.Background()
	store := map[string]any{"roles": map[string]any{"ann": []any{map[string]any{"name": "admin"}}, "bob": []any{map[string]any{"name": "viewer"}}}}
	q, err := rego.New(rego.Query("data.app.authz"), rego.Module("p.rego", policy), rego.Data(store)).PrepareForEval(ctx)
	if err != nil {
		fmt.Println("prepare", err)
		return
	}
	for _, in := range []map[string]any{{"user": "ann", "method": "PUT", "nums": []any{1, 2, 3}}, {"user": "bob", "method": "GET", "nums": []any{}}, {"user": "bob", "method": "PUT", "nums": []any{5}}, {"user": "eve", "method": "GET"}} {
		rs, err := q.Eval(ctx, rego.EvalInput(in))
		if err != nil {
			fmt.Println("eval", err)
			continue
		}
		m := rs[0].Expressions[0].Value.(map[string]any)
		keys := []string{}
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Print(k, "=", m[k], " ")
		}
		fmt.Println()
	}
	_, err = ast.ParseModule("bad.rego", "package x\nallow if {")
	fmt.Println(err != nil)
	mod, err := ast.ParseModule("p.rego", policy)
	fmt.Println(len(mod.Rules), mod.Package, err)
}

type doc struct {
	Title string
	Body  string
	N     int
}

func search() {
	idx, err := bleve.NewMemOnly(bleve.NewIndexMapping())
	if err != nil {
		fmt.Println(err)
		return
	}
	defer idx.Close()
	for i, d := range []doc{{"Go in C#", "converting programs from go", 1}, {"Search", "full text search of documents", 5}, {"Mixed", "a go program that searches text", 9}} {
		fmt.Println(idx.Index(fmt.Sprint("d", i), d))
	}
	n, _ := idx.DocCount()
	fmt.Println(n)
	lo := 2.0
	for name, q := range map[string]query.Query{"match": bleve.NewMatchQuery("searches")} {
		r, err := idx.Search(bleve.NewSearchRequest(q))
		fmt.Println(name, r.Total, err)
	}
	for _, q := range []query.Query{bleve.NewMatchQuery("go"), bleve.NewQueryStringQuery("+text -program"), bleve.NewPrefixQuery("conv"), bleve.NewNumericRangeQuery(&lo, nil), bleve.NewFuzzyQuery("serch"), bleve.NewMatchPhraseQuery("full text")} {
		req := bleve.NewSearchRequest(q)
		req.Fields = []string{"Title"}
		req.SortBy([]string{"_id"})
		r, err := idx.Search(req)
		if err != nil {
			fmt.Println(err)
			continue
		}
		for _, h := range r.Hits {
			fmt.Print(h.ID, " ", h.Fields["Title"], "; ")
		}
		fmt.Println(r.Total)
	}
}

func shrink() {
	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("application/json", json.Minify)
	for _, c := range [][2]string{{"text/css", "a { color: #ff0000; margin: 0px 0px 0px 0px }\n/* c */ b{}"}, {"text/html", "<html>\n <body class=\"a\">  <p>x   y</p> <!-- c -->\n<style>a { b : c }</style></body></html>"},
		{"application/javascript", "function add ( a , b ) { return a + b ; }\nvar x = add( 1, 2 ); if (x) { console.log('x') } else { y() }"}, {"application/json", "{ \"a\" : [ 1, 2.50 , true ] }"}, {"text/none", "x"}} {
		s, err := m.String(c[0], c[1])
		fmt.Println(s, err)
	}
}

func luas() {
	L := lua.NewState()
	defer L.Close()
	L.SetGlobal("double", L.NewFunction(func(L *lua.LState) int { L.Push(lua.LNumber(L.ToInt(1) * 2)); return 1 }))
	var out []string
	L.SetGlobal("emit", L.NewFunction(func(L *lua.LState) int { out = append(out, L.ToStringMeta(L.Get(1)).String()); return 0 }))
	for _, s := range []string{`local t = {}; for i = 1, 5 do t[#t+1] = double(i) end; emit(table.concat(t, ","))`, `local co = coroutine.create(function(a) local b = coroutine.yield(a + 1); return b * 2 end); emit(select(2, coroutine.resume(co, 1))); emit(select(2, coroutine.resume(co, 10))); emit(coroutine.status(co))`,
		`local mt = {__add = function(a, b) return a.v + b.v end, __index = function(t, k) return k .. "!" end}; local a, b = setmetatable({v=1}, mt), setmetatable({v=2}, mt); emit(a + b); emit(a.zz)`,
		`emit(string.format("%5.2f|%d|%s|%q", 3.14159, 42, "x", "a\nb")); emit(("hello world"):gsub("o", "0")); emit(string.rep("ab", 3)); emit(#"abc")`, `error({code = 2})`, `emit(pcall(function() error("bad") end)); emit(nil)`, `x = = 1`, `emit(10 / 4); emit(7 % 3); emit(2 ^ 10); emit(1 == 1.0); emit("10" + 5)`} {
		out = nil
		err := L.DoString(s)
		fmt.Println(strings.Join(out, " "), "|", err)
	}
}

func main() { opa(); search(); shrink(); luas() }
