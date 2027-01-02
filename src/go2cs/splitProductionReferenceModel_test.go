// splitProductionReferenceModel_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/tools/go/packages"
)

// A suite whose tests are all in the package's external test package, in a module, refers to the package's assembly
// wherever its records change no type of the package. Each suite below was given the recompile model, a copy of the
// package's types in the test assembly, and did not build:
//   - ginkgo v2's package internal: ginkgo itself, which the tests import, hands a type of the package on, so there were two
//     of it (244 CS0012);
//   - controller-runtime's pkg/controller: the class that makes a generic func type of a third package an interface was
//     written where the test does not see it (45 CS0246);
//   - pgx's pgxpool: a class that makes a pointer to a type of the package an interface of the tests did not find the type
//     (18 CS0246);
//   - pgx's tracelog: a func type of the package, used as an interface, got no class at all (CS1503).
//
// The control is the same suite of a package without a module, the standard library's case: it keeps the model that its row
// was validated with.
func TestAnExternalSuiteOfAModuleRefersToItsPackage(t *testing.T) {
	isolateConverterPathGlobals(t)

	const pointer = "\tvar w io.Writer = &widget.Labels{}\n\t_ = w\n"

	for _, suite := range []struct{ name, imports, decls, body, emits string }{
		{"a helper that imports the package", "\t\"example/split/deep\"\n\t\"io\"\n", "", "\tvar l widget.Labels = deep.Make()\n\t_ = l\n" + pointer, ""},
		{"a generic func type of a third package", "\t\"example/split/rec\"\n", "",
			"\tif n := widget.Run(rec.Func(func(q rec.Request) int { return len(q.Name) })); n != 1 {\n\t\tt.Fatal(n)\n\t}\n", ""},
		{"two interfaces of the tests", "\t\"io\"\n", "type writer interface{ Write(p []byte) (int, error) }\n\n", "\tvar o writer = &widget.Labels{}\n\t_ = o\n" + pointer, ""},
		{"a func type of the package", "\t\"example/split/rec\"\n\t\"io\"\n", "", pointer + "\tif widget.Run(widget.Count(func(rec.Request) int { return 2 })) != 2 {\n\t\tt.Fatal()\n\t}\n", ""},
		{"a helper of the tests over a value of the package", "\t\"fmt\"\n\t\"io\"\n", "type str interface{ String() string }\n\n" +
			"func one[T str](v T) string { return v.String() }\n\nfunc two[T fmt.Stringer](v T) string { return v.String() }\n\n",
			pointer + "\tif one(widget.Kind(1)) != \"k\" || two(widget.Kind(1)) != \"k\" {\n\t\tt.Fatal()\n\t}\n",
			"one<widget.Kind, strΔshapeDyn<widget.Kind>>"},
		{"a generic type of the package whose constraint is written in place", "\t\"io\"\n", "type num int\n\nfunc (n num) Weight() int { return int(n) }\n\n",
			pointer + "\tvar b widget.Box[num]\n\tb.Put(3)\n\tif b.Sum() != 3 {\n\t\tt.Fatal()\n\t}\n",
			"widget.Box<num, widget.Box_TΔshape"},
	} {
		dir := t.TempDir()

		writeModuleFiles(t, dir, map[string]string{
			"go.mod":           "module example/split\n\ngo 1.23\n",
			"helper/helper.go": "package helper\n\nimport \"example/split/widget\"\n\ntype Labels = widget.Labels\n",
			"deep/deep.go":     "package deep\n\nimport \"example/split/helper\"\n\nfunc Make() helper.Labels { return helper.Labels{N: 1} }\n",
			"rec/rec.go": "package rec\n\ntype Request struct{ Name string }\n\ntype TypedReconciler[R comparable] interface{ Reconcile(R) int }\n\n" +
				"type TypedFunc[R comparable] func(R) int\n\ntype Func = TypedFunc[Request]\n\nfunc (f TypedFunc[R]) Reconcile(r R) int { return f(r) }\n",
			"widget/widget.go": "package widget\n\nimport \"example/split/rec\"\n\ntype Labels struct{ N int }\n\n" +
				"func (l *Labels) Write(p []byte) (int, error) { return len(p), nil }\n\ntype Kind int\n\nfunc (k Kind) String() string { return \"k\" }\n\n" +
				"type Box[T interface{ Weight() int }] struct{ v []T }\n\nfunc (b *Box[T]) Put(v T) { b.v = append(b.v, v) }\n\n" +
				"func (b *Box[T]) Sum() (n int) {\n\tfor _, v := range b.v {\n\t\tn += v.Weight()\n\t}\n\treturn\n}\n\n" +
				"type Count func(rec.Request) int\n\n" +
				"func (c Count) Reconcile(r rec.Request) int { return c(r) }\n\n" +
				"func Run(r rec.TypedReconciler[rec.Request]) int { return r.Reconcile(rec.Request{Name: \"n\"}) }\n",
			"widget/widget_test.go": "package widget_test\n\nimport (\n\t\"testing\"\n\n\t\"example/split/widget\"\n" + suite.imports + ")\n\n" +
				suite.decls + "func TestWidget(t *testing.T) {\n" + suite.body + "}\n",
		})

		inputPath := filepath.Join(dir, "widget")

		loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: inputPath, Tests: true}, ".")
		if err != nil {
			t.Fatal(err)
		}

		production := findProductionPackage(loaded, inputPath)
		if production == nil || production.Module == nil {
			t.Fatal("the production package, or its module, was not loaded")
		}

		internal, external := findTestVariants(loaded, production)
		if internal != nil || external == nil || len(external.Errors) != 0 {
			t.Fatalf("%s: the fixture must load the EXTERNAL variant alone, without errors (internal=%v external=%v)", suite.name, internal != nil, external)
		}

		for _, module := range []bool{true, false} {
			if !module {
				production.Module = nil
			}

			resetPackageState(&packages.Package{})
			packageNamespace = "go.example.split"

			outputPath := t.TempDir()

			_, err = convertTestVariants(testProjectReference, production, internal, external,
				selectCompileExcludedTestFiles(internal, external), inputPath, outputPath, packageNamespace,
				hashset.NewHashSet(supportedTestCapabilities()), foreignFieldTestOptions(production))

			if module && err != nil {
				t.Errorf("%s: the suite does not keep the reference model: %v", suite.name, err)
			}

			if module && suite.emits != "" {
				if emitted, err := os.ReadFile(filepath.Join(outputPath, "widget_test.cs")); err != nil || !strings.Contains(string(emitted), suite.emits) {
					t.Errorf("%s: the emitted suite does not have %q (%v):\n%s", suite.name, suite.emits, err, emitted)
				}
			}

			if !module && !errors.Is(err, errProductionAnchoredRecords) {
				t.Errorf("%s, control: without a module the suite's records still ask for the recompile model, got %v", suite.name, err)
			}
		}
	}

	resetPackageState(&packages.Package{})
}

// TestAModulesMixedSuiteTakesAValueThroughAWitness reads the same rule in a module's suite with tests in both packages: the test
// project refers to the package, so a generic of another package, or of the external tests, takes a value type of the package as
// an importer's call does (CS0315 without), and the witness of a generic type of another package whose constraint is written in
// place is named in both halves (`ΔshapeWitnessUnresolved` without, CS0246).
func TestAModulesMixedSuiteTakesAValueThroughAWitness(t *testing.T) {
	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/mixed\n\ngo 1.23\n",
		"dep/dep.go": "package dep\n\ntype Stack[T interface{ Rank() int }] struct{ v []T }\n\nfunc (s *Stack[T]) Push(v T) { s.v = append(s.v, v) }\n\n" +
			"func (s *Stack[T]) Sum() (n int) {\n\tfor _, v := range s.v {\n\t\tn += v.Rank()\n\t}\n\treturn\n}\n\n" +
			"func Best[T interface{ Rank() int }](a, b T) T {\n\tif a.Rank() >= b.Rank() {\n\t\treturn a\n\t}\n\treturn b\n}\n",
		"card/card.go": "package card\n\ntype Card struct{ N int }\n\nfunc (c Card) Rank() int { return c.N }\n",
		"card/in_test.go": "package card\n\nimport (\n\t\"testing\"\n\n\t\"example/mixed/dep\"\n)\n\n" +
			"func TestIn(t *testing.T) {\n\tif c := dep.Best(Card{1}, Card{2}); c.N != 2 {\n\t\tt.Fatal(c)\n\t}\n" +
			"\tvar s dep.Stack[Card]\n\ts.Push(Card{3})\n\tif s.Sum() != 3 {\n\t\tt.Fatal()\n\t}\n}\n",
		"card/ex_test.go": "package card_test\n\nimport (\n\t\"testing\"\n\n\t\"example/mixed/card\"\n\t\"example/mixed/dep\"\n)\n\n" +
			"type ranker interface{ Rank() int }\n\nfunc rank[T ranker](v T) int { return v.Rank() }\n\n" +
			"func TestEx(t *testing.T) {\n\tvar s dep.Stack[card.Card]\n\ts.Push(card.Card{3})\n\tif rank(card.Card{2}) != 2 || s.Sum() != 3 {\n\t\tt.Fatal()\n\t}\n}\n",
	})

	inputPath := filepath.Join(dir, "card")

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: inputPath, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	production := findProductionPackage(loaded, inputPath)
	if production == nil || production.Module == nil {
		t.Fatal("the production package, or its module, was not loaded")
	}

	internal, external := findTestVariants(loaded, production)
	if internal == nil || external == nil || len(internal.Errors)+len(external.Errors) != 0 {
		t.Fatalf("the fixture must load both variants without errors (internal=%v external=%v)", internal, external)
	}

	resetPackageState(&packages.Package{})
	packageNamespace = "go.example.mixed"
	outputPath := t.TempDir()

	if _, err = convertTestVariants(testProjectWhiteboxReference, production, internal, external, selectCompileExcludedTestFiles(internal, external), inputPath,
		outputPath, packageNamespace, hashset.NewHashSet(supportedTestCapabilities()), foreignFieldTestOptions(production)); err != nil {
		t.Errorf("the suite does not keep the reference model: %v", err)
	}

	for _, want := range []struct{ file, text string }{
		{"in_test.cs", "dep.Best<dep.Stack_T>(new "},
		{"in_test.cs", "Card, dep.Stack_TΔshape"},
		{"ex_test.cs", "rank<card.Card, rankerΔshapeDyn<card.Card>>("},
		{"ex_test.cs", "dep.Stack<card.Card, dep.Stack_TΔshape"},
	} {
		if emitted, err := os.ReadFile(filepath.Join(outputPath, want.file)); err != nil || !strings.Contains(string(emitted), want.text) {
			t.Errorf("%s does not have %q (%v):\n%s", want.file, want.text, err, emitted)
		}
	}

	resetPackageState(&packages.Package{})
}
