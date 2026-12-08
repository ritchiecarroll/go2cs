package convertedtestharness

import "testing"

// A function-local alias inside a Test func whose target is another function-local named type (spf13/cast's
// TestAlias shape). Both local types lift into the internal test class, so the alias's `global using` must name
// that class, not the production one. The alias to the production interface Pinger is the control: it keeps
// the production class. The map alias (a local type as the map's value, seat 3b) takes the same names.
func TestLocalAliasOfLocalType(t *testing.T) {
	type myString string
	type myOtherString myString
	type myAliasString = myOtherString
	type pingerAlias = Pinger
	type myMap = map[string]myOtherString

	var s myAliasString = "x"
	var other myOtherString = s
	var p pingerAlias = &pinger{count: 1}
	m := myMap{"k": other}

	if string(s) != "x" || string(other) != "x" || p.Ping() != 2 || string(m["k"]) != "x" {
		t.Fatalf("got %q %q %d", string(s), string(other), p.Ping())
	}
}
