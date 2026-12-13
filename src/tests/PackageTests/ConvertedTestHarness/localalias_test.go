package convertedtestharness

import "testing"

// A function-local alias inside a Test func whose target is another function-local named type (spf13/cast's
// TestAlias shape). Both local types lift into the internal test class, so the alias's `global using` must name
// that class, not the production one. The alias to the production interface Pinger is the control: it keeps
// the production class. The map alias (a local type as the map's value, seat 3b) takes the same names, and so does
// a map alias whose value also holds a send-only channel (P4-ALIAS-DIRCHAN: seat 3b declined it to the Go string).
func TestLocalAliasOfLocalType(t *testing.T) {
	type myString string
	type myOtherString myString
	type myAliasString = myOtherString
	type pingerAlias = Pinger
	type myMap = map[string]myOtherString
	type myChanMap = map[myOtherString][]chan<- int

	var s myAliasString = "x"
	var other myOtherString = s
	var p pingerAlias = &pinger{count: 1}
	m := myMap{"k": other}
	c := make(chan int, 1)
	cm := myChanMap{other: {c}}
	cm[other][0] <- 7

	if string(s) != "x" || string(other) != "x" || p.Ping() != 2 || string(m["k"]) != "x" || <-c != 7 {
		t.Fatalf("got %q %q %d", string(s), string(other), p.Ping())
	}
}
