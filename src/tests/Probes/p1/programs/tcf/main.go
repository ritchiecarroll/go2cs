package main

import (
	"errors"
	"fmt"
	htmpl "html/template"
	"io"
	"text/template"
)

type row struct{ N int }

func (row) Fail() (int, error)   { return 0, errors.New("failed") }
func (row) Add(a, b int) int     { return a + b }
func (row) Two() (int, int, int) { return 1, 2, 3 }

func main() {
	data := []row{{4}}
	for _, src := range []string{"ab {{(index . 0).Fail}}", "a\n b {{with 1}}{{(index $ 0).Add 1}}{{end}}", "x{{print 1 (index . 0).Fail}}", "{{(index . 0).N 3}}", "{{(index . 0).Two}}", "{{(index . 0).Add 1 2}}", "{{(index . 0).Add 1 `a`}}", "{{template `q` (index . 0).Fail}}{{define `q`}}{{end}}"} {
		t, err := template.New("t").Parse(src)
		if err == nil {
			err = t.Execute(io.Discard, data)
		}
		fmt.Println(err)
		h, err := htmpl.New("h").Parse(src)
		if err == nil {
			err = h.Execute(io.Discard, data)
		}
		fmt.Println(err)
	}
}
