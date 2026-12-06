// Regression test: a defined type over ANOTHER package's named map is a map.
//
// `type headers lib.Header` (testing/fstest's own `type shuffledFS MapFS`, net/http's test
// `type headerOnlyResponseWriter Header`) is ranged, indexed, assigned, deleted from and len()'d
// in Go like its base. The base reaches the converted package as compiled metadata, where the
// type generator found no definition to follow, so the wrapper took no map surface and each of
// those forms failed to compile (CS0021 at an index, CS0315 at len, CS1579 at a range).
//
// Also covered: a local hop over the wrapper, make, the nil map, a map whose value is the other
// package's struct, both conversions, and a same-package named map over a named map.
package main

import (
	"fmt"
	"sort"

	"DefinedOverForeignNamedMap/lib"
)

type headers lib.Header

// A local hop over the wrapper: its walk crosses into metadata at the second step.
type headerView headers

type table lib.Table

// A same-package chain: a named map over a named map.
type counts map[string]int

type tally counts

func (h headers) keys() []string {
	ks := make([]string, 0, len(h))
	for k := range h {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func main() {
	base := lib.Header{}
	base.Add("a", "1")
	base.Add("a", "2")
	base.Add("b", "3")

	// Index-assign through the wrapper lands in the base: a converted map shares its storage.
	h := headers(base)
	h["c"] = []string{"4"}
	fmt.Println(len(h), len(base), base.Get("c"))

	v, ok := h["a"]
	fmt.Println(v, ok)
	_, ok = h["zz"]
	fmt.Println(ok)

	delete(h, "b")
	fmt.Println(len(base), h.keys())

	back := lib.Header(h)
	fmt.Println(back.Get("a"))

	view := headerView(h)
	view["d"] = nil
	fmt.Println(len(view), len(h), headers(view).keys())

	total := 0
	for k, vs := range view {
		total += len(k) + len(vs)
	}
	fmt.Println(total)

	m := make(headers, 2)
	m["x"] = []string{"y"}
	fmt.Println(len(m), m["x"])

	var nilh headers
	fmt.Println(nilh == nil, len(nilh), nilh["q"])

	t := table{1: {N: 10}}
	t[2] = lib.Entry{N: 20}
	e, found := t[2]
	fmt.Println(len(t), e.N, found, t[3].N)
	delete(t, 1)
	fmt.Println(len(lib.Table(t)))

	c := tally{"k": 1}
	c["k"]++
	c["j"] = 5
	delete(c, "j")
	fmt.Println(len(c), c["k"], counts(c)["k"])
}
