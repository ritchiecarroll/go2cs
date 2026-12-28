package main

import (
	"fmt"

	"PromotedThroughExportedForeignEmbed/lib"
)

type week struct{ lib.DayBuilder }

type counter interface{ Len() int }

// chains calls promoted methods whose parameters and results are types that lib does not export.
func chains() {
	days := lib.NewDayBuilder()
	days.Append(1).Append(2)
	last := days.Append(3)
	var c counter = days
	fmt.Println(days.Len(), last.Len(), c.Len(), week{days}.Append(4).Len())

	var v lib.Value
	w := v.With(3)
	v.Set(v.With(4).Unit())
	fmt.Println(v.Unit(), w.Unit().Text(), lib.Value.With(v, 5).Unit().Text(), v.Unit() == w.With(4).Unit())

	fmt.Println(lib.List{}.With(1).With(2))

	words := lib.NewWords()
	words.Push("a").Push("b")
	top, all := words.Top()
	fmt.Println(top, all.Items)
	var numbers lib.Pile[int]
	numbers.Push(7).Push(8)
	number, rest := numbers.Top()
	fmt.Println(number, rest.Items)
}
