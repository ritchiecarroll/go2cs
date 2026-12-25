package main

import (
	"fmt"
	"go/token"
	html "html/template"
	"os"

	"example.com/b4/template"
)

type page struct{ funcs template.FuncMap }

func newPage(m template.FuncMap) *page { return &page{funcs: m} }

func main() {
	p := newPage(template.Defaults())
	var extra template.FuncMap = template.FuncMap{"n": func() int { return int(token.NoPos) }}
	for k, v := range extra {
		p.funcs[k] = v
	}
	t := html.Must(html.New("x").Funcs(p.funcs).Parse("{{up \"hi\"}} {{n}}\n"))
	fmt.Println(len(p.funcs), t.Execute(os.Stdout, nil))
}
