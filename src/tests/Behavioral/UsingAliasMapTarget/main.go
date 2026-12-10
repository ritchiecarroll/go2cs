package main

import (
	"fmt"

	"UsingAliasMapTarget/lib"
)

// A local alias of a map keyed by an alias, beside uses of the library's aliases from another package.
type Index = map[lib.Symbol][]lib.PackageName

func main() {
	r := lib.References{"fmt": {"Println": true, "Sprint": true}, "os": {"Exit": true}}
	fmt.Println("references:", lib.Count(r))

	h := lib.Headers{"x": {"Y": {"z"}}}
	fmt.Println("headers:", len(h["x"]["Y"]))

	idx := Index{"Println": {"fmt"}}
	fmt.Println("index:", len(idx["Println"]), idx["Println"][0])

	fmt.Println("describe:", lib.Describe())
	fmt.Println("visit:", lib.Visit())
}
