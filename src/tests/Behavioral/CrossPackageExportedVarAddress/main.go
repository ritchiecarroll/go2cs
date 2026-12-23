// CrossPackageExportedVarAddress guards the address of ANOTHER package's exported value variable: Go hands the
// importer the variable itself, so every write through `&lib.V` (or a method value, or a field or element pointer)
// reaches it, and two `&lib.V` are the same pointer. go.* 1.26.10.2's headline (docs/phase4/DESIGN-crosspkg-exported-box.md).
package main

import (
	"errors"
	"flag"
	"fmt"

	lib "go/xpkgvar"
)

func main() {
	p := &lib.N
	*p = 5
	fmt.Println("&lib.N write:", lib.N, lib.ReadN())

	fmt.Println("&lib.N identity:", &lib.N == &lib.N, p == &lib.N)

	// Re-pointing the pointer is ordinary Go; the converted pointer must keep a type that any other pointer
	// to int also has (a box declared as its own sealed type made `p = &y` CS0266).
	y := 9
	p = &y
	*p = 10
	fmt.Println("re-point:", lib.N, y)

	f := lib.V.Inc
	f()
	f()
	fmt.Println("method value:", lib.V.Value())

	lib.V.Inc()
	fmt.Println("direct call:", lib.V.Value())

	fs := flag.NewFlagSet("guard", flag.ContinueOnError)
	fs.BoolVar(&lib.Flag, "x", false, "")
	fs.Parse([]string{"-x"})
	fmt.Println("flag.BoolVar:", lib.Flag)

	q := &lib.S.N
	*q = 3
	fmt.Println("field pointer:", lib.S.N, lib.ReadS())

	lib.S.WG.Add(1)
	lib.S.WG.Done()
	lib.S.WG.Wait()
	fmt.Println("field-path pointer calls: ok")

	e := &lib.Arr[1]
	*e = 7
	fmt.Println("element pointer:", lib.Arr[1], lib.Arr)

	t := &lib.Table
	*t = append(*t, 4)
	fmt.Println("lazy slice:", len(lib.Table), lib.Table)

	restore := swap(&lib.ErrMissing, errors.New("replaced"))
	fmt.Println("&interface write:", lib.ErrMissing, lib.Lookup())
	restore()
	fmt.Println("restored:", lib.ErrMissing, lib.Lookup())

	was := lib.Shared
	restore2 := swap(&lib.Shared, &lib.Counter{})
	lib.Shared.Inc()
	lib.Shared.Inc()
	fmt.Println("&pointer write:", lib.Count(), lib.Shared == was)
	restore2()
	fmt.Println("restored:", lib.Count(), lib.Shared == was)

	u := &lib.Unset
	fmt.Println("nil pointer variable:", *u == nil, lib.Unset == nil)
	*u = was
	(*u).Inc()
	fmt.Println("set:", lib.Count(), lib.Unset == lib.Shared)

	fmt.Println("identity:", &lib.ErrMissing == errAddress(), &lib.Shared == sharedAddress(), &lib.Shared == &lib.Unset)

	seen := map[**lib.Counter]string{&lib.Shared: "shared", &lib.Unset: "unset"}
	fmt.Println("as map keys:", len(seen), seen[sharedAddress()], seen[u])
}

// swap is what a test helper does with a package's variable: put a value in it, and hand back the undo.
func swap[T any](p *T, value T) func() {
	old := *p
	*p = value

	return func() { *p = old }
}
