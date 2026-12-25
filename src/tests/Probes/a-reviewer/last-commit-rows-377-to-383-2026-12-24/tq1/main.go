// A type that two packages named template own, named in every position beside a go/ package.
package main

import (
	"fmt"

	template "tq1/html"
	std "tq1/std"
)

func main() {
	for i, s := range template.All() {
		fmt.Printf("%02d %s\n", i+1, s)
	}
	n := template.Node{Name: "main"}
	var fs fmt.Stringer = &n
	fmt.Println("99", (&template.Template{}).Add(template.Funcs, func(f template.FuncMap) int { return len(f) }), fs, template.Describe(n), template.Describe(std.Leaf(2)), template.Named(n).Twice())
}
