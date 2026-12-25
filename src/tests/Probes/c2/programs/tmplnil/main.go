package main

import (
	"fmt"
	"os"
	"text/template"
)

type Reader interface{ Read() string }

type Source interface{ Read() string }

type page struct{}

func (page) Find() Reader { return nil }

func main() {
	t := template.Must(template.New("p").Funcs(template.FuncMap{
		"show": func(s Source) string { return fmt.Sprint(s == nil) },
	}).Parse("{{show .Find}}\n"))
	fmt.Println(t.Execute(os.Stdout, page{}))
}
