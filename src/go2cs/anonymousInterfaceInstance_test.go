// anonymousInterfaceInstance_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

const inPlaceInterfaceSource = `package p

type held[T any] struct{ s interface{ Get() T } }

type pair[K, V comparable] struct {
	c interface {
		Look(m map[K][]V) (V, func(*K) bool)
	}
}

type plain struct{ s interface{ Get() int } }

var (
	first  held[string]
	second pair[int, string]
	third  plain
)
`

// TestInPlaceInterfaceReadsItsArguments: a slot's interface at an instantiation names the declaration's lift with the
// instantiation's arguments, and one written over no type parameter is answered unchanged.
func TestInPlaceInterfaceReadsItsArguments(t *testing.T) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "p.go", inPlaceInterfaceSource, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{}).Check("p", fileSet, []*ast.File{file}, info)

	if err != nil {
		t.Fatal(err)
	}

	resetInlineConstraintState()
	t.Cleanup(resetInlineConstraintState)

	v := &Visitor{fset: fileSet, info: info, pkg: pkg, liftedTypeMap: map[types.Type]string{}}

	for _, expected := range []struct {
		variable string
		args     []string
	}{{"first", []string{"string"}}, {"second", []string{"int", "string"}}, {"third", nil}} {
		slot := pkg.Scope().Lookup(expected.variable).Type().Underlying().(*types.Struct).Field(0).Type()
		named, isNamed := v.anonymousInterfaceNamed(slot).(*types.Named)

		if isNamed != (expected.args != nil) {
			t.Fatalf("%s: named view = %v, want %v", expected.variable, isNamed, expected.args != nil)
		}

		if !isNamed {
			continue
		}

		if named.TypeArgs().Len() != len(expected.args) {
			t.Fatalf("%s: %d type arguments, want %d", expected.variable, named.TypeArgs().Len(), len(expected.args))
		}

		for i, want := range expected.args {
			if got := named.TypeArgs().At(i).String(); got != want {
				t.Errorf("%s: argument %d = %s, want %s", expected.variable, i, got, want)
			}
		}

		if !types.Identical(named.Underlying(), slot) {
			t.Errorf("%s: the view's method set is %s, want the slot's %s", expected.variable, named.Underlying(), slot)
		}
	}
}

// TestInPlaceInterfaceReachesTheTestVariants: a package's own tests convert values to the interfaces its production
// files and its internal test files write in place. The lift belongs to the class of the file that writes it, so each
// record names that class. Without the production records the run was refused: neither variant declares the lift.
func TestInPlaceInterfaceReachesTheTestVariants(t *testing.T) {
	isolateConverterPathGlobals(t)
	drainLiftGates(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":              "module example/slottests\n\ngo 1.23\n",
		"slots/slots.go":      "package slots\n\ntype Held[T any] struct {\n\tSrc interface{ Get() T }\n}\n\ntype small[T any] struct {\n\tsrc interface{ Get() T }\n}\n\nvar _ small[int]\n",
		"slots/slots_test.go": "package slots\n\nimport \"testing\"\n\ntype ints struct{ n int }\n\nfunc (i *ints) Get() int { return i.n }\n\ntype Own[T any] struct {\n\tSrc interface{ Get() T }\n}\n\nfunc TestIn(t *testing.T) {\n\tif (Held[int]{Src: &ints{1}}).Src.Get()+(small[int]{src: &ints{2}}).src.Get()+(Own[int]{Src: &ints{3}}).Src.Get() != 6 {\n\t\tt.Fail()\n\t}\n}\n",
		"slots/ext_test.go":   "package slots_test\n\nimport (\n\t\"testing\"\n\n\t\"example/slottests/slots\"\n)\n\ntype words struct{ s string }\n\nfunc (w words) Get() string { return w.s }\n\nfunc TestOut(t *testing.T) {\n\tif (slots.Held[string]{Src: words{\"a\"}}).Src.Get()+(slots.Own[string]{Src: words{\"b\"}}).Src.Get() != \"ab\" {\n\t\tt.Fail()\n\t}\n}\n",
	})

	inputPath := filepath.Join(dir, "slots")
	outputPath := t.TempDir()

	// The records the production conversion publishes for its two lifts.
	production := "// <ExportedTypeAliases>\n"

	for place, lift := range map[string]string{"4:17": "Held_Src", "8:17": "small_src"} {
		production += fmt.Sprintf("[assembly: GoDynamicTypeLift(\"%x\", %q)]\n", "generic interface at slots.go:"+place, lift)
	}

	production += "// </ExportedTypeAliases>\n"

	if err := os.WriteFile(filepath.Join(outputPath, PackageInfoFileName), []byte(production), 0644); err != nil {
		t.Fatal(err)
	}

	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	options := Options{
		goRoot:              runtime.GOROOT(),
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	if err := processTestConversion(inputPath, outputPath, options); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	internal := readGenerated(t, filepath.Join(outputPath, "package_info_internal_test.cs"))
	external := readGenerated(t, filepath.Join(outputPath, testPackageInfoFileName))

	for _, want := range []string{"slots_package.Held_Src<nint>>(Pointer = true)", "slots_package.small_src<nint>>(Pointer = true)", "GoImplement<ints, Own_Src<nint>>(Pointer = true)"} {
		if !strings.Contains(internal, want) {
			t.Errorf("the internal variant's records lack %q:\n%s", want, internal)
		}
	}

	// The bridge writes no accessibility record. Declared bare, the lift is private to the generator reading the records
	// above, which then sees its definition instead of the instantiation.
	if bridge := readGenerated(t, filepath.Join(outputPath, "slots_test.cs")); !strings.Contains(bridge, "\npublic partial interface Own_Src<T>") {
		t.Errorf("the bridge declares its in-place interface without its scope:\n%s", bridge)
	}

	for _, want := range []string{"slots_package.Held_Src<@string>>", "slots_internal_test_package.Own_Src<@string>>"} {
		if !strings.Contains(external, want) {
			t.Errorf("the external variant's records lack %q:\n%s", want, external)
		}
	}

	if err := unresolvedDynamicTypeError(); err != nil {
		t.Errorf("a site was left as raw Go text: %v", err)
	}
}

// TestConstantValueOfAnUnnamedInterfaceVarLiftsTheInterface holds a var of an unnamed interface type whose value is a
// constant of a named type: it stopped the conversion as an unresolved dynamic type, where a value that is no constant
// did not. The behavioral row AnonymousInterfaces runs one.
func TestConstantValueOfAnUnnamedInterfaceVarLiftsTheInterface(t *testing.T) {
	const source = `package main

type getter int

func (g getter) Get() int { return int(g) }

var global interface{ Get() int } = getter(7)

func main() {
	var a, b interface{ Get() int } = getter(1), getter(2)
	println(global.Get(), a.Get(), b.Get())
}
`

	output, emitted, err := convertGenericInstantiationFixture(t, source)

	if err != nil || strings.Contains(emitted, "interface{") || !strings.Contains(emitted, "static globalᴛ1 global = ") {
		t.Fatalf("err %v\n%s\n%s", err, output, emitted)
	}
}
