// constraintProxyForwarding_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// A constraint proxy wraps the element's box in a separate C# object, so a self-referential constraint
// method whose `[]N`, `map[K]N`, `chan N`, `*N` or `List[N]` shares the element's storage cannot be
// forwarded without breaking Go's aliasing. These tests lock in that exactly the instantiations naming
// such a proxy are refused, by name and site, and that the forwardable shapes (a whole N, a tuple, a
// func re-wrapped at any depth, an array copied element-wise, a self-constrained type argument) and every
// value-element instantiation are not.
const constraintProxyForwardingFixture = `package fwd

type List[T any] struct{ items []T }

// Seq is a NAMED func type: it forwards as a func does.
type Seq[V any] func(yield func(V) bool)

// Tree's methods share the element's storage: a pointer element is refused.
type Tree[N any] interface {
	Children() []N
	Index() map[string]N
	Feed(chan N)
	Parent() *N
	Pairs() List[N]
	Visit(func([]N))
	Label() string
}

type GraphNode[N any] interface{ Label() string }

type Graph[N GraphNode[N]] struct{ nodes []N }

// Flow's methods all forward exactly.
type Flow[N GraphNode[N]] interface {
	Self() N
	Pair() (N, error)
	Next() func() N
	Each(func(func(N) bool))
	Triple() [3]N
	Owner() *Graph[N]
	All() Seq[N]
	Label() string
}

type Node struct{ kids []*Node }

func (n *Node) Children() []*Node           { return n.kids }
func (n *Node) Index() map[string]*Node     { return nil }
func (n *Node) Feed(chan *Node)             {}
func (n *Node) Parent() **Node              { return nil }
func (n *Node) Pairs() List[*Node]          { return List[*Node]{} }
func (n *Node) Visit(func([]*Node))         {}
func (n *Node) Label() string               { return "node" }
func (n *Node) Self() *Node                 { return n }
func (n *Node) Pair() (*Node, error)        { return n, nil }
func (n *Node) Next() func() *Node          { return nil }
func (n *Node) Each(func(func(*Node) bool)) {}
func (n *Node) Triple() [3]*Node            { return [3]*Node{} }
func (n *Node) Owner() *Graph[*Node]        { return nil }
func (n *Node) Kids() []*Node               { return n.kids }
func (n *Node) All() Seq[*Node]             { return nil }

type VNode struct{ kids []VNode }

func (n VNode) Children() []VNode       { return n.kids }
func (n VNode) Index() map[string]VNode { return nil }
func (n VNode) Feed(chan VNode)         {}
func (n VNode) Parent() *VNode          { return nil }
func (n VNode) Pairs() List[VNode]      { return List[VNode]{} }
func (n VNode) Visit(func([]VNode))     {}
func (n VNode) Label() string           { return "v" }

func Walk[N Tree[N]](n N) int { return len(n.Children()) }

func Run[N Flow[N]](n N) string { return n.Label() }

func Kids[N interface{ Kids() []N }](n N) int { return len(n.Kids()) }

type Forest[N Tree[N]] struct{ roots []N }

func walkPointer() int { return Walk(&Node{}) }

func walkValue() int { return Walk(VNode{}) }

func runPointer() string { return Run(&Node{}) }

func kidsPointer() int { return Kids(&Node{}) }

var forest Forest[*Node]

var valueForest Forest[VNode]
`

func loadForwardingRefusal(t *testing.T) *constraintProxyRefusal {
	t.Helper()

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/fwd\n\ngo 1.23\n",
		"fwd.go": constraintProxyForwardingFixture,
	})

	return refuseUnforwardableConstraintProxies(loadProductionForDir(t, dir))
}

// fixtureLine is the 1-based line of the fixture holding `marker`.
func fixtureLine(t *testing.T, marker string) int {
	t.Helper()

	for i, line := range strings.Split(constraintProxyForwardingFixture, "\n") {
		if strings.Contains(line, marker) {
			return i + 1
		}
	}

	t.Fatalf("fixture has no line with %q", marker)
	return 0
}

func TestAPointerElementWhoseConstraintSharesStorageIsRefusedBySite(t *testing.T) {
	refusal := loadForwardingRefusal(t)

	if refusal == nil {
		t.Fatal("no instantiation was refused; Walk, Kids and Forest over *Node name proxies that cannot forward []N")
	}

	var got []int

	for _, site := range refusal.sites {
		got = append(got, site.position.Line)
	}

	want := []int{
		fixtureLine(t, "return Walk(&Node{})"),
		fixtureLine(t, "return Kids(&Node{})"),
		fixtureLine(t, "var forest Forest[*Node]"),
	}

	sort.Ints(want)

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("refused lines %v, want %v (Walk, Kids and Forest over *Node; never a value element or Run)\n%s", got, want, refusal.Error())
	}
}

func TestTheRefusalNamesEveryMethodThatCannotForward(t *testing.T) {
	refusal := loadForwardingRefusal(t)

	if refusal == nil {
		t.Fatal("no instantiation was refused")
	}

	walk := refusal.sites[0].text

	for _, phrase := range []string{
		"Walk[*Node] needs a C# constraint proxy for Tree",
		"Tree.Children (returns []N)",
		"Tree.Index (returns map[string]N)",
		"Tree.Feed (takes chan N)",
		"Tree.Parent (returns *N)",
		"Tree.Pairs (returns List[N])",
		"Tree.Visit (takes func([]N))",
	} {
		if !strings.Contains(walk, phrase) {
			t.Errorf("the Walk refusal lacks %q:\n%s", phrase, walk)
		}
	}

	if strings.Contains(walk, "Label") {
		t.Errorf("the Walk refusal names Label, which forwards:\n%s", walk)
	}

	if kids := refusal.sites[1].text; !strings.Contains(kids, "Kids[*Node] needs a C# constraint proxy for interface{…}") || !strings.Contains(kids, "Kids (returns []N)") {
		t.Errorf("the inline-constraint refusal does not name its interface and method:\n%s", kids)
	}
}

func TestEveryExactShapeForwards(t *testing.T) {
	refusal := loadForwardingRefusal(t)

	if refusal == nil {
		return
	}

	for _, site := range refusal.sites {
		if strings.Contains(site.text, "Run[") {
			t.Errorf("Run over *Node was refused, but every Flow method forwards exactly:\n%s", site.text)
		}
	}
}

// TestForeignConstraintProxyOverAnOpenElementRefused: another package's self-referential constraint takes that package's
// generic proxy, which this package binds at start-up to each element it names. A pointer whose element is still open
// over the enclosing function's type parameters (`lib.Least(&node[T]{…}, …)` in a generic function) names no one type to
// bind, and unbound the proxy's first call would panic, so the site is refused. The same call at a closed element, and
// this package's own constraint at an open one, are not.
func TestForeignConstraintProxyOverAnOpenElementRefused(t *testing.T) {
	const fixture = `package open

import "example/open/lib"

type node[T any] struct{ n int }

func (a *node[T]) Less(b *node[T]) bool { return a.n < b.n }

type lesser[T any] interface{ Less(T) bool }

func least[T lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}

	return a
}

func in[T any]() (*node[T], *node[T]) {
	a, b := &node[T]{1}, &node[T]{2}
	return lib.Least(a, b), least(a, b) // REFUSED
}

func local[T any](n int) int {
	type cell struct{ node[T] }
	_ = cell{}
	return lib.Least(&node[int]{n}, &node[int]{2}).n
}
`

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module example/open\n\ngo 1.23\n",
		"open.go": fixture,
		"lib/lib.go": `package lib

type Lesser[T any] interface{ Less(T) bool }

func Least[T Lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}

	return a
}
`,
	})

	refusal := refuseUnforwardableConstraintProxies(loadProductionForDir(t, dir))

	if refusal == nil {
		t.Fatal("the open element was not refused")
	}

	if len(refusal.sites) != 1 {
		t.Fatalf("want 1 refused site, got %d: %v", len(refusal.sites), refusal.sites)
	}

	site := refusal.sites[0]

	if line := shapeWitnessFixtureLine(t, fixture, "// REFUSED"); site.position.Line != line || !strings.Contains(site.text, "still open over the type parameters") {
		t.Errorf("want a refusal at line %d naming the open element, got line %d: %s", line, site.position.Line, site.text)
	}
}

// TestForeignValueUnderAnUnimplementableConstraintRefused: a generic type that reaches its parameter only behind a func
// stays on the constraint proxy, so a VALUE type argument must implement the constraint itself. Another package's type
// implements it in C# only where its own package can name the constraint: `lib.Source[elem.Val]`, where elem
// does not import lib, converted to C# that did not compile (CS0315).
func TestForeignValueUnderAnUnimplementableConstraintRefused(t *testing.T) {
	const fixture = `package fv

import (
	"example/fv/elem"
	"example/fv/lib"
	"example/fv/user"
)

type own int

func (a own) Compare(b own) int { return int(a - b) }

var _ lib.Source[elem.Val] // REFUSED

var _ lib.Source[own] // this package records the implementation

var _ lib.Source[user.Val] // user imports lib

var _ lib.Source[*elem.Val2] // a pointer takes the proxy

var _ lib.Tree[elem.Val] // Tree takes the witness
`

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/fv\n\ngo 1.23\n",
		"fv.go":  fixture,
		"lib/lib.go": `package lib

type Comparer[T any] interface{ Compare(T) int }

type Source[E Comparer[E]] struct{ Next func() E }

type Tree[E Comparer[E]] struct{ Items []E }

func (t Tree[E]) First() int { return t.Items[0].Compare(t.Items[0]) }
`,
		"elem/elem.go": `package elem

type Val struct{ N int }

func (a Val) Compare(b Val) int { return a.N - b.N }

type Val2 struct{ N int }

func (a *Val2) Compare(b *Val2) int { return a.N - b.N }
`,
		"user/user.go": `package user

import "example/fv/lib"

type Val int

func (a Val) Compare(b Val) int { return int(a - b) }

var S lib.Source[Val]
`,
	})

	t.Cleanup(resetShapeWitnessState)
	t.Cleanup(func() { shapeWitnessForeign = map[string]*shapeWitnessForeignPackage{} })

	pkg := loadProductionForDir(t, dir)

	if refusal := prepareShapeWitness(pkg); refusal != nil {
		t.Fatalf("want no witness refusal, got %v", refusal.sites)
	}

	refusal := refuseUnforwardableConstraintProxies(pkg)

	if refusal == nil || len(refusal.sites) != 1 {
		t.Fatalf("want exactly the REFUSED site, got %+v", refusal)
	}

	site := refusal.sites[0]

	if line := strings.Count(fixture[:strings.Index(fixture, "// REFUSED")], "\n") + 1; site.position.Line != line {
		t.Errorf("refused line %d, want %d", site.position.Line, line)
	}

	for _, want := range []string{"Source[example/fv/elem.Val]", "to implement Comparer", "package example/fv/elem", "does not import package example/fv/lib"} {
		if !strings.Contains(site.text, want) {
			t.Errorf("the refusal does not say %q: %s", want, site.text)
		}
	}
}
