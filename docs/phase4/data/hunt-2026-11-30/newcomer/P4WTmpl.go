// Report generator with text/template and html/template.
package main

import (
	"errors"
	"fmt"
	htmpl "html/template"
	"os"
	"strings"
	"text/template"
)

type Order struct {
	ID    int
	Items []Line
	Notes map[string]string
	Cust  *Customer
}

type Line struct {
	Name  string
	Qty   int
	Price float64
}

func (l Line) Total() float64 { return float64(l.Qty) * l.Price }

type Customer struct{ Name, Email string }

func (c *Customer) Greeting(prefix string) string { return prefix + ", " + c.Name }

const report = `{{define "line"}}{{printf "%-8s" .Name}} x{{.Qty}} = {{printf "%6.2f" .Total}}{{end -}}
Order #{{.ID}} for {{with .Cust}}{{.Greeting "Dear"}} <{{.Email}}>{{else}}nobody{{end}}
{{range $i, $l := .Items}}{{if $i}}
{{end}}{{$i}}: {{template "line" $l}}{{end}}
{{- range $k, $v := .Notes}}
note {{$k}}={{$v | upper | printf "%q"}}{{end}}
total={{sum .Items | printf "%.2f"}} items={{len .Items}} first={{(index .Items 0).Name}} {{slice "abcdef" 1 3}}
{{if and .Cust (gt (len .Items) 1)}}many{{else if .Cust}}one{{end}} {{if not .Notes}}no-notes{{end}} {{eq .ID 1 2 3}} {{le 2 2}} {{or "" "dflt"}}
{{range $i := 3}}{{$i}}{{end}} {{range .Missing}}x{{else}}empty{{end}} {{/* comment */ -}}
{{block "footer" .}}default footer {{.ID}}{{end}}
{{html "<b>"}} {{js "it's"}} {{urlquery "a b&c"}} {{print 1 2 "x" "y" 3}} {{println "end"}}`

func main() {
	funcs := template.FuncMap{
		"upper": strings.ToUpper,
		"sum": func(ls []Line) float64 {
			t := 0.0
			for _, l := range ls {
				t += l.Total()
			}
			return t
		},
	}
	t := template.Must(template.New("report").Funcs(funcs).Parse(report))
	o := Order{ID: 2, Items: []Line{{"apple", 3, 1.25}, {"pear", 2, 0.4}}, Notes: map[string]string{"b": "gift", "a": "fragile"}, Cust: &Customer{"Ann", "ann@x.org"}}
	if err := t.Execute(os.Stdout, o); err != nil {
		fmt.Println("exec error:", err)
	}
	fmt.Println("---")
	t2 := template.Must(template.Must(t.Clone()).Parse(`{{define "footer"}}custom footer{{end}}`))
	t2.Execute(os.Stdout, Order{ID: 1, Items: []Line{{"one", 1, 1}}})
	fmt.Println("---")
	// errors a newcomer hits
	_, err := template.New("bad").Parse("{{.Foo")
	fmt.Println("parse:", err)
	err = template.Must(template.New("e").Parse("{{.Nope}}")).Execute(os.Stdout, o)
	fmt.Println("\nexec:", err)
	var ee template.ExecError
	fmt.Println(errors.As(err, &ee))
	err = template.Must(template.New("m").Option("missingkey=error").Parse("{{.x}}")).Execute(os.Stdout, map[string]int{})
	fmt.Println("\nmissingkey:", err)
	err = template.Must(template.New("i").Parse("{{index . 5}}")).Execute(os.Stdout, []int{1})
	fmt.Println("\nindex:", err)

	// html/template contextual escaping
	page := `<a href="/search?q={{.Q}}" title="{{.Q}}" onclick="go({{.Q}})">{{.Q}}</a><script>var x = {{.Data}};</script><style>p{color:{{.Color}}}</style><a href="{{.URL}}">u</a>{{.Safe}}`
	h := htmpl.Must(htmpl.New("p").Parse(page))
	err = h.Execute(os.Stdout, map[string]any{
		"Q":     `O'Reilly & <Sons> "x"`,
		"Data":  map[string]any{"k": []int{1, 2}, "s": "</script>"},
		"Color": "red;background:url(evil)",
		"URL":   "javascript:alert(1)",
		"Safe":  htmpl.HTML("<i>trusted</i>"),
	})
	fmt.Println("\nhtml err:", err)
	fmt.Println(htmpl.HTMLEscapeString(`<&>"'`), htmpl.JSEscapeString(`</script>'"`), htmpl.URLQueryEscaper("a b", "&"))
}
