package main

// An exported struct embeds an unexported one whose exported fields are anonymous structs (x/text's unicode/cldr:
// Common embeds hidden, whose Alias and Def are pointers to anonymous structs that embed Common in turn). Go promotes
// those fields onto every exported struct that embeds Common, at any depth and through a pointer embed.

import "fmt"

type hidden struct {
	CharData string
	Alias    *struct {
		Common
		Source string
	}
	Def *struct {
		Common
		Choice string
	}
	Pair struct{ A, B int }
}

// Common holds the attributes every element carries.
type Common struct {
	Type string
	hidden
}

// Default answers the default choice, or "" without one.
func (e *Common) Default() string {
	if e.Def == nil {
		return ""
	}

	return e.Def.Choice
}

// Calendar embeds Common by value.
type Calendar struct {
	Common
	Months int
}

// Era embeds Common through a pointer.
type Era struct {
	*Common
	Index int
}

// Deep embeds Calendar, so hidden's fields are promoted two embeds down.
type Deep struct {
	Calendar
}

func main() {
	var c Calendar
	c.Type = "gregorian"
	c.CharData = "text"
	c.Alias = &struct {
		Common
		Source string
	}{Source: "locale"}
	c.Alias.Type = "alias"
	c.Pair.A, c.Pair.B = 3, 4
	fmt.Println(c.Type, c.CharData, c.Alias.Source, c.Alias.Type, c.Default(), c.Pair.A+c.Pair.B)

	c.Def = &struct {
		Common
		Choice string
	}{Choice: "wide"}
	fmt.Println(c.Default(), c.Common.Default())

	e := Era{Common: &Common{Type: "era"}, Index: 2}
	e.Def = c.Def
	p := &e.Alias
	*p = c.Alias
	fmt.Println(e.Type, e.Index, e.Default(), e.Alias.Source, e.Alias == c.Alias)

	var d Deep
	d.Alias = c.Alias
	d.Months = 12
	d.Pair = c.Pair
	fmt.Println(d.Alias.Source, d.Months, d.Pair, d.Default() == "")
}
