package main

type entry struct {
	name string
	val  any
}

// An exported field of an unnamed struct in a package variable's literal.
var entries = []entry{
	{"struct", struct{ A struct{ X int } }{}},
	{"interface", struct {
		N interface{ Name() string }
	}{cat{}}},
	{"slice", struct{ S []struct{ X int } }{}},
	{"unexported", struct{ a struct{ X int } }{}},
	{"two deep", struct{ B struct{ A struct{ X int } } }{}},
}
