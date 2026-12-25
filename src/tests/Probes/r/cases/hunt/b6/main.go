package main

import (
	"fmt"
	"go/token"
	html "html/template"
	"os"
	"text/template"
)

var funcMap = template.FuncMap{"up": func(s string) string { return s + "!" }}

var Funcs = funcMap

type page struct {
	funcs template.FuncMap
	pos   token.Pos
}

func text(m template.FuncMap) *template.Template {
	return template.Must(template.New("t").Funcs(template.FuncMap(m)).Parse("{{up \"text\"}}\n"))
}

func web(m html.FuncMap) *html.Template {
	return html.Must(html.New("h").Funcs(m).Parse("{{up \"<web>\"}}\n"))
}

func pick(yes bool) (m template.FuncMap) {
	if yes {
		m = Funcs
	}
	return
}

func main() {
	p := &page{funcs: pick(true)}
	q := &p.funcs
	fmt.Println(len(*q), p.pos.IsValid(), text(p.funcs).Execute(os.Stdout, nil), web(p.funcs).Execute(os.Stdout, nil))
}
