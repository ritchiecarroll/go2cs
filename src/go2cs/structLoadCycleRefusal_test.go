// structLoadCycleRefusal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"
	"testing"
)

// TestStructLoadCycleRefused pins the refusal of a struct .NET cannot load: one that reaches itself through another
// struct and a generic struct (golib's slice<T>, array<T>, map<K,V>, channel<T>, or a generic struct of the
// package's own). Every refused shape below was measured to throw TypeLoadException once converted, and every
// admitted one to load (.NET 10.0.11 and 11.0 RC3 alike): a struct reaching only ITSELF through generics loads, and a
// pointer or interface anywhere on the path makes it a reference.
func TestStructLoadCycleRefused(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		names []string // the cycle's types and its closing field; nil when the package is admitted
	}{
		// Refused: the closing field's declared type is a generic type, whose instantiation the loader refuses whatever it
		// stores, and it cannot be stored over a stand-in (structStandIn.go): it is embedded, or a constraint asks for more
		// than a stand-in has. The diagnostic names the hop.
		{"through an embedded generic struct", `type Wrap[T any] struct{ items []T }; type A struct{ b B }; type B struct{ Wrap[A] }`,
			[]string{"A", "B", "B.Wrap", "Wrap[A], a generic type", "this one is embedded", "Give the field a name"}},
		{"through a parameter that a constraint names", `type Pair[S ~[]E, E any] struct{ s S }; type Q []A; type A struct{ b B }; type B struct{ kids Pair[Q, A] }`,
			[]string{"A", "B", "B.kids", "Pair[Q, A], a generic type", "admit none"}},
		{"through a constraint over the parameter itself", `type Self[T any] interface{ Less(T) bool }; type Set[T Self[T]] struct{ s []T }; ` +
			`type A struct{ b B }; type B struct{ kids Set[A] }; func (A) Less(A) bool { return false }`,
			[]string{"A", "B", "B.kids", "Set[A], a generic type", "admit none"}},

		// Admitted: a field of a generic type is stored as that type over a stand-in.
		{"through the package's own generic struct", `type Wrap[T any] struct{ items []T }; type A struct{ b B }; type B struct{ kids Wrap[A] }`, nil},
		{"through the package's own generic slice", `type List[T any] []T; type A struct{ b B }; type B struct{ kids List[A] }`, nil},
		{"through a constraint with a method", `type N interface{ Name() string }; type Set[T N] struct{ s []T }; ` +
			`type A struct{ b B }; type B struct{ kids Set[A] }; func (A) Name() string { return "" }`, nil},
		{"through two arguments, one held by value", `type P[K, V any] struct{ k K; v []V }; type A struct{ b B }; type B struct{ kids P[[]A, A] }`, nil},

		// Admitted: a blank field is stored as a twin like any other.
		{"through a blank field", `type Node struct{ k Kids }; type Kids struct{ _ []Node; n int }`, nil},
		{"through two blank fields", `type W[T any] struct{ s []T }; type Node struct{ k Kids }; type Kids struct{ _ []Node; n int; _ W[Node] }`, nil},

		// Admitted: a value closing the cycle is stored as a layout twin (TestStructTwinFieldsChosen names which): a field
		// of a struct, generic or anonymous too (O2a, O2b), or a named slice or channel type's own value (O2b).
		{"named slice: the ordinary tree", `type Node struct{ kids Nodes }; type Nodes []Node`, nil},
		{"a field renamed for its struct's name", `type Node struct{ k Kids }; type Kids struct{ Kids []Node }`, nil},
		{"a generic field renamed for its struct's name", `type GNode[T any] struct{ g GKids[T] }; type GKids[T any] struct{ GKids []GNode[T]; v T }`, nil},
		{"named channel", `type Job struct{ next Queue }; type Queue chan Job`, nil},
		{"generic named slice", `type Tree[T any] struct{ v T; kids Forest[T] }; type Forest[T any] []Tree[T]`, nil},
		{"named slice of a named slice", `type Node struct{ kids Kids }; type Kids Nodes; type Nodes []Node`, nil},
		{"generic outer types", `type GA[T any] struct{ b GB[T] }; type GB[T any] struct{ list []GA[T] }`, nil},
		{"anonymous owner", `type A struct{ s struct{ list []B } }; type B struct{ a A }`, nil},

		// Admitted: a named array holds its value in a class (go2cs-gen's StrongBox), so it is no by-value link.
		{"named array", `type A struct{ b Arr }; type Arr [2][]A`, nil},
		{"one hop", `type A struct{ b B }; type B struct{ list []A }`, nil},
		{"generic first", `type A struct{ list []B }; type B struct{ a A }`, nil},
		{"mutual, slice and map", `type A struct{ list []B }; type B struct{ m map[string]A }`, nil},
		{"through an array of slices", `type A struct{ b B }; type B struct{ arr [2][]A }`, nil},
		{"protobuf's descriptor shape", `type Message struct{ L1 MessageL1 }; type MessageL1 struct{ Messages Messages }; type Messages struct{ List []Message }`, nil},

		// Admitted: no cycle .NET refuses.
		{"direct", `type S struct{ kids []S }`, nil},
		{"direct, nested generics", `type S struct{ kids [][]S }`, nil},
		{"through a pointer", `type A struct{ b *B }; type B struct{ list []A }`, nil},
		{"through an interface", `type A struct{ b any }; type B struct{ list []A }`, nil},
		{"a named map the generator holds by reference", `type M map[int]v; type v struct{ m M }`, nil},
		{"direct through the package's own generic struct", `type Wrap[T any] struct{ items []T }; type S struct{ kids Wrap[S] }`, nil},
		{"direct through a channel", `type S struct{ c chan S }`, nil},
		{"a named map of itself", `type M map[int]M`, nil},

		// Admitted: unrelated instantiations of one generic struct are distinct types to the loader, which keys a pending
		// load by its instantiation, not its definition (measured: each loads). typescript-go's internal/packagejson was
		// refused here while Expected[C] loading from F was taken to be Expected[[]string] loading again.
		{"unrelated instantiations of one generic struct", `type Expected[T any] struct{ actualJSONType string; Null, Valid bool; Value T }; ` +
			`type C struct{ Exec, Opts Expected[[]string]; Dyn Expected[bool] }; type F struct{ Name string; M Expected[C] }`, nil},
		{"a struct reaching only itself while its generic loads", `type Expected[T any] struct{ Null bool; Value T }; ` +
			`type C struct{ E Expected[[]C] }; type F struct{ M Expected[C] }`, nil},
		{"one generic struct nested in its own instantiation", `type Expected[T any] struct{ Value T }; type D struct{ x int }; ` +
			`type C struct{ E Expected[D] }; type F struct{ M Expected[C] }`, nil},

		// Admitted over stand-ins: true cycles through those instantiations (measured: TypeLoadException before).
		{"a true cycle beside unrelated instantiations", `type Expected[T any] struct{ Null bool; Value T }; ` +
			`type C struct{ E Expected[[]string]; Back Expected[[]F] }; type F struct{ M Expected[C] }`, nil},
		{"through the package's own generic struct over a slice", `type Expected[T any] struct{ Null bool; Value T }; ` +
			`type A struct{ b B }; type B struct{ kids Expected[[]A] }`, nil},

		// Admitted over stand-ins: a cycle of generic types only, decided by namedKey's identity branch (A[T] inside B[T] is A
		// itself), at the types' own parameters and at a concrete argument (measured: TypeLoadException at A[int] before).
		{"generic types only, at their own parameters", `type E[T any] struct{ v []T }; type A[T any] struct{ b B[T] }; ` +
			`type B[T any] struct{ a E[A[T]] }`, nil},
		{"generic types only, at a concrete argument", `type E[T any] struct{ v []T }; type A[T any] struct{ b B[T] }; ` +
			`type B[T any] struct{ a E[A[int]] }; type U struct{ x A[int] }`, nil},

		// Refused: a cycle of generic types only is one diagnostic, naming the members and not the hop E, though roots A and B
		// find it through different members.
		{"generic types only, embedded", `type E[T any] struct{ v []T }; type A[T any] struct{ b B[T] }; type B[T any] struct{ E[A[T]] }`,
			[]string{"the types A and B reach", "B.E (E[A[T]])", "E[A[T]], a generic type"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\n" + c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/cycle\n\ngo 1.24\n", "main.go": source})

			refusal := refuseStructLoadCycles(loadProductionForDir(t, dir))

			if c.names == nil {
				if refusal != nil {
					t.Fatalf("admitted shape refused: %v; %s", refusal, refusal.sites[0].text)
				}

				return
			}

			if refusal == nil {
				t.Fatalf("shape not refused; want a %s naming %v", diagnosticStructLoadCycleRefused, c.names)
			}

			if len(refusal.sites) != 1 {
				t.Fatalf("got %d refused cycles, want 1: %v", len(refusal.sites), refusal.sites)
			}

			text := refusal.sites[0].text

			for _, name := range c.names {
				if !strings.Contains(text, name) {
					t.Errorf("diagnostic does not name %q: %s", name, text)
				}
			}

			for _, want := range []string{"TypeLoadException", "dotnet/runtime#130068", "docs/KnownIssues.md#struct-load-cycle-refused"} {
				if !strings.Contains(text, want) {
					t.Errorf("diagnostic does not carry %q: %s", want, text)
				}
			}
		})
	}
}

// TestStructTwinFieldsChosen pins which values are stored as layout twins: exactly the fields of structs (named,
// generic or anonymous) whose declared type is golib's slice, array, map or channel naming a cycle member through its
// type argument, and the own value of a named slice or channel type that does ("Nodes." below, the empty field name),
// chosen until no refused cycle is left that such a value closes. A shape no twin cures chooses none.
func TestStructTwinFieldsChosen(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		twins []string // Owner.field, sorted
	}{
		{"one hop", `type A struct{ b B }; type B struct{ list []A }`, []string{"B.list"}},
		{"generic first", `type A struct{ list []B }; type B struct{ a A }`, []string{"A.list"}},
		{"mutual, slice and map", `type A struct{ list []B }; type B struct{ m map[string]A }`, []string{"A.list", "B.m"}},
		{"through an array of slices", `type A struct{ b B }; type B struct{ arr [2][]A }`, []string{"B.arr"}},
		{"protobuf's descriptor shape", `type Message struct{ L1 MessageL1 }; type MessageL1 struct{ Messages Messages }; type Messages struct{ List []Message }`,
			[]string{"Messages.List"}},
		{"a schema tree", `type Props struct{ AllOf []Schema; Properties map[string]Schema; Not *Schema; Type string }; type Schema struct{ Props; Title string }`,
			[]string{"Props.AllOf", "Props.Properties"}},
		{"named slice: the ordinary tree", `type Node struct{ kids Nodes }; type Nodes []Node`, []string{"Nodes."}},
		{"named channel", `type Job struct{ next Queue }; type Queue chan Job`, []string{"Queue."}},
		{"generic named slice", `type Tree[T any] struct{ v T; kids Forest[T] }; type Forest[T any] []Tree[T]`, []string{"Forest."}},
		{"named slice of a named slice", `type Node struct{ kids Kids }; type Kids Nodes; type Nodes []Node`, []string{"Kids."}},
		{"generic outer types", `type GA[T any] struct{ b GB[T] }; type GB[T any] struct{ list []GA[T] }`, []string{"GB.list"}},
		{"anonymous owner", `type A struct{ s struct{ list []B } }; type B struct{ a A }`, []string{"struct struct{list []example/twins.B}.list"}},
		{"through the package's own generic struct", `type Wrap[T any] struct{ items []T }; type A struct{ b B }; type B struct{ kids Wrap[A] }`, []string{"B.kids"}},
		{"through an embedded generic struct", `type Wrap[T any] struct{ items []T }; type A struct{ b B }; type B struct{ Wrap[A] }`, nil},
		{"through a blank field", `type Node struct{ k Kids }; type Kids struct{ n int; _ []Node }`, []string{"Kids._#1"}},
		{"named array", `type A struct{ b Arr }; type Arr [2][]A`, nil},
		{"direct", `type S struct{ kids []S }`, nil},
		{"through a pointer", `type A struct{ b *B }; type B struct{ list []A }`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\n" + c.body + "\n\nfunc main() {}\n"

			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/twins\n\ngo 1.24\n", "main.go": source})

			pkg := loadProductionForDir(t, dir)
			var got []string

			for key := range structTwinFieldsOf(pkg.Types, pkg.TypesInfo) {
				got = append(got, key.ownerName()+"."+key.name)
			}

			sort.Strings(got)

			if strings.Join(got, ",") != strings.Join(c.twins, ",") {
				t.Fatalf("twin fields %v, want %v", got, c.twins)
			}

			if refusal := refuseStructLoadCycles(pkg); c.twins != nil && refusal != nil {
				t.Fatalf("a cycle the twins cure is still refused: %s", refusal.sites[0].text)
			}
		})
	}
}

// TestStructLoadCycleNamesTheFirstEdge pins which link a refused cycle's diagnostic names when two links qualify: the
// first in source order (G, 2026-12-14). The choice compared Position.String() spellings, which is lexical, so B.k2 on
// line 10 was named over B.k1 on line 8, and a link at column 113 over one at column 76. Either link names a real
// cycle; the diagnostic should name the one a reader meets first. Each fixture straddles a digit boundary.
func TestStructLoadCycleNamesTheFirstEdge(t *testing.T) {
	for _, c := range []struct{ name, source string }{
		{"lines 8 and 10",
			"package main\n\ntype Wrap[T S[T]] struct{ items []T }\n\ntype A struct{ b B }\n\ntype B struct {\n\tk1 Wrap[A]\n\t//\n" +
				"\tk2 Wrap[A]\n}\n\ntype S[T any] interface{ L(T) }\n\nfunc (A) L(A) {}\n\nfunc main() {}\n"},
		{"columns either side of 100",
			"package main\n\ntype Wrap[T S[T]] struct{ items []T }; type A struct{ b B }; " +
				"type B struct{ k1 Wrap[A]; padding1, padding2 int; k2 Wrap[A] }\n\ntype S[T any] interface{ L(T) }\n\nfunc (A) L(A) {}\n\nfunc main() {}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/cycle\n\ngo 1.24\n", "main.go": c.source})

			pkg := loadProductionForDir(t, dir)
			refusal := refuseStructLoadCycles(pkg)

			if refusal == nil || len(refusal.sites) != 1 {
				t.Fatalf("want one refused cycle, got %v", refusal)
			}

			// The fixture must straddle a digit boundary: the two links' spellings sort the other way round as text.
			var firstAt, laterAt token.Position

			for _, file := range pkg.Syntax {
				ast.Inspect(file, func(n ast.Node) bool {
					if field, ok := n.(*ast.Field); ok && len(field.Names) == 1 {
						switch field.Names[0].Name {
						case "k1":
							firstAt = pkg.Fset.Position(field.Names[0].Pos())
						case "k2":
							laterAt = pkg.Fset.Position(field.Names[0].Pos())
						}
					}

					return true
				})
			}

			numericFirst := firstAt.Line < laterAt.Line || firstAt.Line == laterAt.Line && firstAt.Column < laterAt.Column

			if !numericFirst || !(laterAt.String() < firstAt.String()) {
				t.Fatalf("fixture does not straddle a digit boundary: %s, %s", firstAt, laterAt)
			}

			site := refusal.sites[0]

			if !strings.Contains(site.text, "the field B.k1 (Wrap[A])") || strings.Contains(site.text, "B.k2") {
				t.Errorf("diagnostic names the later link; want B.k1 (%s), not B.k2 (%s): %s", firstAt, laterAt, site.text)
			}

			if site.position.Line != firstAt.Line || site.position.Column != firstAt.Column {
				t.Errorf("diagnostic is reported at %s, want the first link's %s", site.position, firstAt)
			}
		})
	}
}
