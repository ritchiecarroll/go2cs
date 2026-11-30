package main

import (
	"fmt"
	"sort"
	"time"

	"NamedForeignBasicBase/basics"
)

// Defined types over ANOTHER package's named basic types: docker's distribution/reference
// `type digestReference digest.Digest`, flag's `type durationValue time.Duration`.
type ref basics.Digest

type count basics.Ticks

type ratio basics.Ratio

type flag basics.Flag

type name basics.Name

type dur time.Duration

func main() {
	s := "abc"
	r := ref("sha256:" + s)
	r2 := ref(basics.Digest("sha256:def"))
	fmt.Println(r, r2, string(r), len(r), r < r2, r == "sha256:abc", r+"!")
	fmt.Printf("%v %s %q %T\n", r, r, r, r)
	fmt.Println(basics.Digest(r).Algorithm(), basics.Digest(r2) == "sha256:def")

	c := count(41)
	c++
	fmt.Println(c, int64(c), c*2, basics.Ticks(c))
	fmt.Printf("%v %d %T\n", c, c, c)

	q := ratio(1.5)
	fmt.Println(q, q*2, float64(q)+0.25, basics.Ratio(q))

	f := flag(true)
	fmt.Println(f, !f, bool(f), basics.Flag(f))

	n := name(basics.Name("chained"))
	fmt.Println(n, string(n), basics.Name(n))

	x := 1500 * time.Millisecond
	d := dur(x)
	fmt.Println(d, int64(d), d+1, time.Duration(d))
	fmt.Printf("%v %d %T\n", d, d, d)

	m := map[ref]int{r: 1, r2: 2}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, string(k))
	}
	sort.Strings(keys)
	fmt.Println(keys, m[ref("sha256:abc")])
}
