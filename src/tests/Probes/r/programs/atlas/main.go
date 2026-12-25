package main

import (
	"fmt"

	"ariga.io/atlas/schemahcl"
)

type Point struct {
	ID string `spec:",name"`
	X  int    `spec:"x"`
	Y  string `spec:"y"`
}

type Doc struct {
	Name   string   `spec:"name"`
	Tags   []string `spec:"tags"`
	Points []*Point `spec:"point"`
}

func main() {
	var d Doc
	src := "name = \"plan\"\ntags = [\"a\", \"b\"]\npoint \"one\" {\n  x = 1 + 2\n  y = \"k${1 + 1}\"\n}\npoint \"two\" {\n  x = 7\n  y = \"z\"\n}\n"
	if err := schemahcl.New().EvalBytes([]byte(src), &d, nil); err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(d.Name, d.Tags, len(d.Points))
	for _, p := range d.Points {
		fmt.Println(p.ID, p.X, p.Y)
	}
	b, err := schemahcl.New().MarshalSpec(&d)
	fmt.Println(string(b), err)
	fmt.Println(schemahcl.New().EvalBytes([]byte("name = missing.x\n"), &d, nil))
}
