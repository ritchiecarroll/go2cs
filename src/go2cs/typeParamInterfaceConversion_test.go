// typeParamInterfaceConversion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the edges of the type-parameter-to-interface route (interfaceConversion.go, typeParamReachesInterface;
// the explicit arm in convCallExpr.go) that the TypeParamInterfaceConversion behavioral row cannot hold, and pins
// the two known issues beside it (docs/KnownIssues.md, "A pointer type argument's zero value, or an explicit pointer
// instantiation, through a method constraint").

package main

import (
	"go/types"
	"strings"
	"testing"
)

// A conversion whose TARGET is a type parameter (`U(v)`, both constrained by `~int` and a method) is no interface
// conversion: it keeps the numeric route, never the plain C# cast between two type parameters (CS0030). P3's SHOULD-FIX
// of 2026-12-02: the explicit interface arm took it and emitted `return ((U)v);`. The row cannot hold this shape while
// the union-with-method constraint itself does not compile at master.
func TestTypeParamTargetConversionKeepsItsNumericRoute(t *testing.T) {
	source := `package main

type num interface {
	~int
	Show() string
}

func toParam[T, U num](v T) U { return U(v) }

func main() {}
`
	emitted := strings.Join(convertWithoutComments(t, source), "\n")

	if !strings.Contains(emitted, "builtin.ConvertToType<U>(builtin.ConvertToUInt64<T>(v))") {
		t.Errorf("U(v) between two type parameters lost its numeric route:\n%s", emitted)
	}

	if strings.Contains(emitted, "((U)v)") {
		t.Errorf("U(v) between two type parameters emitted the C# cast between type parameters (CS0030):\n%s", emitted)
	}
}

// The zero value of a pointer type argument projected through a constraint proxy, or widened to the interface, is a null
// reference, where Go's is a typed nil pointer: converting it to an interface gave Go's nil interface where Go gives a
// non-nil interface holding (*P)(nil). A function whose body makes a zero T and converts a T, or calls a method on one,
// takes the shape witness, which leaves T the box: through a constraint with more methods than the target (`zero`), one
// that embeds it (`zeroE`), one whose T only a []T reaches (`zeroS`), one written in place (`zeroI`), a slice's spare
// capacity that a reslice shows (`zeroCap`, `zeroLen`), and a constraint closed over T itself (`selfZero`, `selfLess`, `selfCap`).
// `pick` only returns the zero value and `smaller` reaches a self-constrained T without one, so each keeps its route.
// `sum` makes no zero T and `pop` reslices within the length, so neither counts here; each takes the witness for the []T
// it makes (shapeWitnessMakesContainer).
func TestTypeParamZeroValueTakesTheShapeWitness(t *testing.T) {
	source := `package main

type namer interface{ Name() string }

type both interface {
	Name() string
	Extra() int
}

type embeds interface {
	namer
	Extra() int
}

type lesser[T any] interface {
	Less(T) bool
	Name() string
}

type P struct{ n int }

func (p *P) Name() string   { return "p" }
func (p *P) Extra() int     { return 9 }
func (p *P) Less(o *P) bool { return p == nil && o != nil }

func zero[T both]() namer                             { var z T; return z }
func zeroE[T embeds](_ T) namer                       { var z T; return z }
func zeroS[T both](xs []T) (out []namer)              { return append(out, *new(T)) }
func zeroI[T interface{ Name() string }](n int) string { return make([]T, n)[0].Name() }
func pick[T both](_ T) T                              { var z T; return z }
func zeroCap[T namer]() string                        { s := make([]T, 0, 2); s = s[:1]; return s[0].Name() }
func zeroLen[T namer](xs []T) string                  { s := make([]T, 0, 9); return s[:len(xs)][0].Name() }
func selfZero[T lesser[T]]() string                   { var z T; return z.Name() }
func selfLess[T lesser[T]](x T) bool                  { var z T; return z.Less(x) }
func selfCap[T lesser[T]]() string                    { s := make([]T, 0, 2); s = s[:1]; return s[0].Name() }
func smaller[T lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}
func pop[T namer](first T, rest ...string) (s string) {
	all := append([]T(nil), first)
	for len(all) > 0 {
		s += all[len(all)-1].Name()
		all = all[:len(all)-1]
	}
	return
}
func sum[T both](xs []T) (n int) {
	all := make([]T, 0, len(xs))
	for _, x := range append(all, xs...) {
		n += x.Extra()
	}
	return
}

func main() {
	println(zero[*P]() == nil, zeroE(&P{1}) == nil, zeroS([]*P{nil})[0] == nil)
	println(zeroI[*P](1), pick(&P{1}) == nil, sum([]*P{{1}}), zeroCap[*P](), zeroLen([]*P{{1}}), pop(&P{1}))
	println(selfZero[*P](), selfLess(&P{1}), selfCap[*P](), smaller(&P{1}, nil) == nil)
}
`
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module example/zero\n\ngo 1.23\n",
		"main.go": source,
	})

	pkg := loadProductionForDir(t, dir)

	t.Cleanup(resetShapeWitnessState)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("the witness refuses: %v", refusal.Error())
	}

	for name, want := range map[string]bool{"zero": true, "zeroE": true, "zeroS": true, "zeroI": true, "zeroCap": true, "zeroLen": true, "selfZero": true,
		"selfLess": true, "selfCap": true, "pick": false, "sum": true, "pop": true, "smaller": false} {
		if got := shapeWitnessed(pkg.Types.Scope().Lookup(name), 0); got != want {
			t.Errorf("%s takes the shape witness: %v, want %v", name, got, want)
		}
	}

	for _, name := range []string{"sum", "pop"} {
		_, decl := declaredGenericFunc(pkg, pkg.Types.Scope().Lookup(name).(*types.Func))

		if tp := pkg.Types.Scope().Lookup(name).Type().(*types.Signature).TypeParams().At(0); shapeWitnessZeroObserved(decl, pkg.TypesInfo, tp) {
			t.Errorf("%s counts as a function that uses a zero T", name)
		}
	}

	if refusal := refuseNonSelfConstraintProxies(pkg); refusal != nil {
		t.Errorf("an instantiation is refused: %v", refusal.Error())
	}
}
