package main

// A converted package whose method signatures name types of packages called internal and checked (both C#
// keywords) declares an alias for each in its package_info.cs; the alias must be spelled @internal and @checked.

import (
	"fmt"

	"AliasKeywordPackage/checked"
	"AliasKeywordPackage/flags"
	"AliasKeywordPackage/internal"
	"AliasKeywordPackage/opts"
	"AliasKeywordPackage/partial"
	"AliasKeywordPackage/record"
	"AliasKeywordPackage/tokens"
	"AliasKeywordPackage/union"
)

func main() {
	b := flags.Bools(5)
	fmt.Println("options:", b.Options(internal.NotForPublicUse{}))
	fmt.Println("check:", b.Check(checked.Token(3)))
	fmt.Println("has 0:", b.Has(flags.Flag(0)), "has 1:", b.Has(1), "has 2:", b.Has(internal.Flag(2)))
	fmt.Println("lock:", b.Lock(tokens.Kind(7)), "union:", b.Union(union.Set(2)), "record:", b.Record(record.Entry(4)), "partial:", b.Partial(partial.Part(9)))
	fmt.Println("pick 2:", opts.Mode(1).Pick(b, 2), "pick 1:", opts.Mode(1).Pick(b, 1))
	fmt.Println("aliases:", total(record.Index{"a": 1, "b": 2}, record.Page{First: 3}), len(union.Members{1, union.Set(2)}))
}

// total takes aliases that the packages record and union declare; the literals above name them as an expression does.
func total(index record.Index, page record.Page) (sum record.Entry) {
	pages := []record.Index{{"c": 4}, record.Index{"d": 5}}
	pages[0] = make(record.Index)
	pages[0]["e"] = 6

	for _, page := range append(pages, index) {
		for _, entry := range page {
			sum += entry
		}
	}

	return sum + page.First
}
