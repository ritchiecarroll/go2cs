// foreignPairStructConversion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/build"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// A conversion between two struct types that BOTH belong to other packages has no C# type of this
// package to declare its operator, so the site calls the function go2cs-gen writes for the recorded
// pair, named as Go names the target (`libꓸPitch(o)`). ONE SITE PER PACKAGE, as in the named and
// unnamed matrix: the records are a set per package.
//
// Each `call` arm must record exactly its pair and read as the call. Each `cast` arm is a pair the
// function is not written for, and must keep the emission it has today: no function call, and no
// record of two foreign types.
func TestAStructConversionBetweenTwoForeignTypesCallsItsFunction(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	const lib, other, apart = "\"example.com/fp/lib\"", "\"example.com/fp/other\"", "\"example.com/fp/apart\""

	type arm struct {
		imports string
		body    string
		record  string   // "source -> target" for a call arm, empty for a cast arm
		reads   []string // what the emitted file holds
		absent  []string // what it must not hold
	}

	arms := map[string]arm{
		// The function is called wherever the conversion is written: bound to a variable, and as the base
		// of a selector.
		"cross": {lib + "\n" + other, "func F(o other.Pitch) int { p := lib.Pitch(o); return p.Hz + lib.Pitch(o).Hz }",
			"other.Pitch -> lib.Pitch", []string{"var p = libꓸPitch(o);", "libꓸPitch(o).Hz"}, []string{"(lib.Pitch)o"}},
		"back": {lib + "\n" + other, "func F(p lib.Pitch) other.Pitch { return other.Pitch(p) }",
			"lib.Pitch -> other.Pitch", []string{"return otherꓸPitch(p);"}, nil},
		// Two types of ONE foreign package are as closed to this package as two of two.
		"same": {lib, "func F(p lib.Pitch) lib.Twin { return lib.Twin(p) }",
			"lib.Pitch -> lib.Twin", []string{"return libꓸTwin(p);"}, nil},
		"fields": {lib + "\n" + other, "func F(n other.Note) lib.Note { return lib.Note(n) }",
			"other.Note -> lib.Note", []string{"return libꓸNote(n);"}, nil},
		// The operand is whatever expression Go converts, written once.
		"operand": {lib + "\n" + other, "func source() other.Pitch { return other.Pitch{Hz: 3} }\n\nfunc F() lib.Pitch { return lib.Pitch(source()) }",
			"other.Pitch -> lib.Pitch", []string{"return libꓸPitch(source());"}, nil},
		// A local alias of the target names the same foreign type, so the same function.
		"alias": {lib + "\n" + other, "type P = lib.Pitch\n\nfunc F(o other.Pitch) P { return P(o) }",
			"other.Pitch -> lib.Pitch", []string{"libꓸPitch(o)"}, nil},
		// A file's own name for the import does not rename the function: it is one per package.
		"renamed": {"l " + lib + "\n" + other, "func F(o other.Pitch) l.Pitch { return l.Pitch(o) }",
			"other.Pitch -> l.Pitch", []string{"return libꓸPitch(o);"}, nil},

		// A type written over another named type converts from that base through its own operator.
		"wrapper": {lib + "\n" + other, "func F(o other.Pitch) lib.Tag { return lib.Tag(o) }",
			"", nil, []string{"libꓸTag("}},
		// Two types over ONE foreign type have no operator for each other: the value goes through that type.
		"through": {lib, "func F(p lib.Press) (lib.Release, string) { r := lib.Release(p); return r, lib.Release(p).Text }",
			"", []string{"var r = (lib.Release)(lib.Key)p;", "((lib.Release)(lib.Key)p).Text"}, []string{"libꓸRelease("}},
		"longer": {lib, "func F(p lib.Press) lib.Long { return lib.Long(p) }",
			"", []string{"return (lib.Long)(lib.Release)(lib.Key)p;"}, nil},
		"down": {lib, "func F(l lib.Long) lib.Press { return lib.Press(l) }",
			"", []string{"return (lib.Press)(lib.Key)(lib.Release)l;"}, nil},
		// One step is the operator the type has.
		"step": {lib, "func F(l lib.Long) lib.Release { return lib.Release(l) }",
			"", []string{"return (lib.Release)l;"}, nil},
		// Two that end at different structs have those two converted between, and only those two recorded.
		"roots": {lib + "\n" + other, "func F(p lib.Press) other.Event { return other.Event(p) }",
			"lib.Key -> other.Key", []string{"return (other.Event)otherꓸKey((lib.Key)p);"}, nil},
		// A type of this package over a foreign one takes the same way, there and back.
		"mine": {lib, "type mine lib.Press\n\nfunc F(m mine) lib.Release { return lib.Release(m) }\n\nfunc G(r lib.Release) mine { return mine(r) }",
			"", []string{"return (lib.Release)(lib.Key)(lib.Press)m;", "return (mine)(lib.Press)(lib.Key)r;"}, nil},
		// This package's own struct declares the operator, so one cast is enough.
		"own": {lib, "type own struct {\n\tCode int\n\tText string\n}\n\nfunc F(o own) lib.Release { return lib.Release(o) }",
			"own -> lib.Release", []string{"return (lib.Release)o;"}, nil},
		// An unexported field is out of this package's reach.
		"hidden": {lib, "func F(h lib.Hidden) lib.Veiled { return lib.Veiled(h) }",
			"", nil, []string{"libꓸVeiled("}},
		// lib imports other, and its C# names other's type for the unnamed struct of the field.
		"deep": {lib + "\n" + other, "func F(d other.Deep) lib.Deep { return lib.Deep(d) }",
			"other.Deep -> lib.Deep", []string{"return libꓸDeep(d);"}, nil},
		"deepsame": {lib, "func F(d lib.Behind) lib.Beside { return lib.Beside(d) }",
			"lib.Behind -> lib.Beside", []string{"return libꓸBeside(d);"}, nil},
		// The empty struct is golib's in every package.
		"deepempty": {lib + "\n" + apart, "func F(d apart.Done) lib.Done { return lib.Done(d) }",
			"apart.Done -> lib.Done", []string{"return libꓸDone(d);"}, nil},
		// lib and apart do not know each other, and each lifts its own C# type for the unnamed struct.
		"deepapart": {lib + "\n" + apart, "func F(d apart.Deep) lib.Deep { return lib.Deep(d) }",
			"", nil, []string{"libꓸDeep("}},
		"generic": {lib + "\n" + other, "func F(b other.Box[int]) lib.Box[int] { return lib.Box[int](b) }",
			"", nil, []string{"libꓸBox"}},
		// A local side hosts the operator, as before.
		"local": {other, "type mine struct{ Hz int }\n\nfunc F(o other.Pitch) int { return mine(o).Hz }",
			"other.Pitch -> mine", []string{"(mine)o"}, []string{"ꓸmine("}},
		// A conversion to the operand's own type converts nothing.
		"self": {lib, "func F(p lib.Pitch) lib.Pitch { return lib.Pitch(p) }",
			"", nil, []string{"libꓸPitch("}},

		// Go also moves a value between a named type and lib's UNNAMED type with no conversion written
		// (foreignUnnamedStructMove.go). Neither is this package's, so the same function serves, there and back.
		"movein": {lib + "\n" + other, "func F(o other.Pitch) lib.Span { return lib.Span{Start: o} }",
			"other.Pitch -> go.example.com.fp.lib_package.Span_Start", []string{"Start: libꓸSpan_Start(o)"}, nil},
		"moveout": {lib + "\n" + other, "func F(s lib.Span) other.Pitch { return s.Start }",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"return otherꓸPitch(s.Start);"}, nil},
		"moveequal": {lib + "\n" + other, "func F(s lib.Span, o other.Pitch) bool { return s.Start == o }",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"otherꓸPitch(s.Start) == o"}, nil},
		"movewritten": {lib + "\n" + other, "func F(s lib.Span) int { return other.Pitch(s.Start).Hz }",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"otherꓸPitch(s.Start).Hz"}, nil},
		"moveliteral": {lib + "\n" + other, "func F(o other.Pitch) int { x := struct{ Hz int }(o); return x.Hz + struct{ Hz int }(o).Hz }",
			"other.Pitch -> go.example.com.fp.lib_package.Span_Start", []string{"var x = libꓸSpan_Start(o);", "libꓸSpan_Start(o).Hz"}, nil},
		// A result, a two-value form, a range clause, a map's key, a case and an argument of a defined func type move as well.
		"movetuple": {lib + "\n" + other, "func F() (p other.Pitch) {\n\tvar ok bool\n\tp, ok = lib.Pair()\n\t_ = ok\n\treturn p\n}",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"= otherꓸPitch("}, nil},
		"moverange": {lib + "\n" + other, "func F() (p other.Pitch) {\n\tfor _, p = range lib.Starts {\n\t}\n\treturn p\n}",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"= otherꓸPitch(vᴛ1);"}, nil},
		"movekey": {lib + "\n" + other, "func F(m map[other.Pitch]int, s lib.Span) int { return m[s.Start] }",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"m[otherꓸPitch(s.Start)]"}, nil},
		"movecase": {lib + "\n" + other, "func F(o other.Pitch, s lib.Span) int {\n\tswitch o {\n\tcase s.Start:\n\t\treturn 1\n\t}\n\tswitch s.Start {\n\tcase o:\n\t\treturn 2\n\t}\n\treturn 0\n}",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"== otherꓸPitch(s.Start)", "when otherꓸPitch(ᴛ) == o"}, nil},
		"movefunc": {lib + "\n" + other, "type take func(p other.Pitch) int\n\nfunc F(f take, s lib.Span) int { return f(s.Start) }",
			"go.example.com.fp.lib_package.Span_Start -> other.Pitch", []string{"f(otherꓸPitch(s.Start))"}, nil},
		// The empty struct is golib's EmptyStruct in every package.
		"emptyin": {lib, "func F(s struct{}) lib.None { return s }",
			"EmptyStruct -> lib.None", []string{"return libꓸNone(s);"}, nil},
		"emptyout": {lib, "func F(n lib.None) struct{} { return struct{}(n) }",
			"lib.None -> EmptyStruct", []string{"return golibꓸEmptyStruct(n);"}, nil},
		"emptyliteral": {lib, "func F(c chan lib.None) { c <- struct{}{} }",
			"", []string{"c.ᐸꟷ(new lib.None());"}, nil},
		"emptymine": {lib, "type none struct{}\n\nfunc F(s struct{}) none { return s }",
			"EmptyStruct -> none", []string{"return s;"}, []string{"ꓸnone("}},
		// This package's own named type, or its own lift of the unnamed one, hosts the operator.
		"movemine": {lib, "type mine struct{ Hz int }\n\nfunc F(m mine) lib.Span { return lib.Span{Start: m} }",
			"mine -> go.example.com.fp.lib_package.Span_Start", []string{"Start: m)"}, []string{"libꓸSpan_Start("}},
		"movelift": {other, "func F(o other.Pitch) int {\n\tvar x struct{ Hz int } = o\n\treturn x.Hz\n}",
			"other.Pitch -> F_x", nil, []string{"ꓸF_x("}},
	}

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "other", "other.go"), `package other

type Pitch struct{ Hz int }

type Note struct {
	Hz   int
	Name string
}

type Deep struct{ In struct{ X int } }

type Box[T any] struct{ V T }

type Key struct {
	Code int
	Text string
}

type Event Key
`)
	writeModuleFile(t, filepath.Join(appDir, "apart", "apart.go"), `package apart

type Deep struct{ In struct{ X int } }

type Done struct{ C chan struct{} }
`)
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

import "example.com/fp/other"

type Pitch struct{ Hz int }

type Twin struct{ Hz int }

type Note struct {
	Hz   int
	Name string
}

type Tag other.Pitch

type Key struct {
	Code int
	Text string
}

type Press Key

type Release Key

type Long Release

type Hidden struct{ hz int }

type Veiled struct{ hz int }

type Deep struct{ In struct{ X int } }

type Behind struct{ M map[string]*struct{ X int } }

type Beside struct{ M map[string]*struct{ X int } }

type Done struct{ C chan struct{} }

type Box[T any] struct{ V T }

type Span struct{ Start struct{ Hz int } }

type None struct{}

var Starts []struct{ Hz int }

func Pair() (struct{ Hz int }, bool) { return struct{ Hz int }{1}, true }
`)

	var names, imports []string

	for name, a := range arms {
		header := "package " + name + "\n\nimport (\n\t" + strings.ReplaceAll(a.imports, "\n", "\n\t") + "\n)\n\n"

		writeModuleFile(t, filepath.Join(appDir, name, name+".go"), header+a.body+"\n")
		names = append(names, name)
		imports = append(imports, "\t_ \"example.com/fp/"+name+"\"\n")
	}

	sort.Strings(names)
	sort.Strings(imports)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), "package main\n\nimport (\n"+strings.Join(imports, "")+")\n\nfunc main() {}\n")

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	record := regexp.MustCompile(`^\[assembly: GoImplicitConv<([^,>]+), ([^,>]+)>\]$`)
	foreignPair := regexp.MustCompile(`^\w+\.\w+ -> \w+\.\w+$`)

	for _, name := range names {
		a := arms[name]
		dir := filepath.Join(options.go2csPath, "src", "example.com", "fp", name)
		packageInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))
		emitted := readGenerated(t, filepath.Join(dir, name+".cs"))

		var records []string

		for _, line := range strings.Split(packageInfo, "\n") {
			if m := record.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				records = append(records, m[1]+" -> "+m[2])
			}
		}

		if a.record == "" {
			for _, r := range records {
				if foreignPair.MatchString(r) {
					t.Errorf("%s: a pair the function is not written for is recorded: %v", name, records)
				}
			}
		} else if len(records) != 1 || records[0] != a.record {
			t.Errorf("%s: want the one record %q, got %v", name, a.record, records)
		}

		for _, want := range a.reads {
			if !strings.Contains(emitted, want) {
				t.Errorf("%s: the emitted file does not read %q, in:\n%s", name, want, emitted)
			}
		}

		for _, absent := range a.absent {
			if strings.Contains(emitted, absent) {
				t.Errorf("%s: the emitted file reads %q, in:\n%s", name, absent, emitted)
			}
		}
	}
}

// A suite that is compiled together with the package under test has that package's types in its own assembly, so one of
// the two hosts an operator, and go2cs-gen writes no function. The converter called the function all the same (CS0103;
// issue 118). The control is the reference model, where both types are closed and the function is written.
func TestARecompiledSuiteConvertsThePackagesStructsByACast(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	for _, arm := range []struct {
		model testProjectModel
		want  string
	}{
		{testProjectRecompile, "(chk.Twin)n"},
		{testProjectReference, "chkꓸTwin(n)"},
	} {
		t.Run(arm.model.String(), func(t *testing.T) {
			isolateConverterPathGlobals(t)

			dir := t.TempDir()

			writeModuleFiles(t, dir, map[string]string{
				"go.mod":      "module example/chk\n\ngo 1.23\n",
				"chk.go":      "package chk\n\ntype Named struct{ V int }\n\ntype Twin struct{ V int }\n",
				"chk_test.go": "package chk_test\n\nimport \"example/chk\"\n\nfunc twin(n chk.Named) chk.Twin { return chk.Twin(n) }\n",
			})

			_, external := loadBothTestVariantsForDir(t, dir)

			if external == nil {
				t.Fatal("the external test variant must load")
			}

			base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}

			// Each model keeps the path of the package under test where packageUnderTestPath reads it.
			if arm.model.referencesProduction() {
				base.testProductionPath, base.testProductionName = "example/chk", "chk"
				base.testMetadataAnchorName = getSanitizedImport("chk_test" + PackageSuffix)
			} else {
				base.testPackagePath = "example/chk"
			}

			testTypeRenames = make(map[types.Object]bool)
			t.Cleanup(func() { testTypeRenames = nil })

			outputPath := t.TempDir()

			if _, _, err := convertTestVariant(external, testFileEntries(external), outputPath, "go", productionSeed{}, testVariantOptions(base, arm.model, true, "")); err != nil {
				t.Fatal(err)
			}

			if cs := readConvertedTestFile(t, outputPath, "chk_test.cs"); !strings.Contains(cs, arm.want) {
				t.Errorf("the conversion must read %s:\n%s", arm.want, cs)
			}

			if targets := implicitConversions["chk.Named"]; !targets.Contains("chk.Twin") {
				t.Errorf("the pair must be recorded for go2cs-gen: %v", implicitConversions)
			}
		})
	}
}

// The C# type of an unnamed struct or interface that the package under test writes out lies in that package's class. An
// external test package that is compiled together with the package's sources has a class of its own, so it names the type
// in full (J441), in its code and not in the records, whose file opens the class. An own type is named as ever.
func TestARecompiledSuiteNamesThePackagesUnnamedTypesInFull(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module fixture through go/packages")
	}

	isolateConverterPathGlobals(t)

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/chk\n\ngo 1.23\n",
		"chk.go": "package chk\n\ntype Lit struct{ V struct{ X int } }\n\nfunc Visit(n interface{ ID() int }) int { return n.ID() }\n",
		"chk_test.go": "package chk_test\n\nimport \"example/chk\"\n\ntype ider int\n\nfunc (i ider) ID() int { return int(i) }\n\n" +
			"func lit() chk.Lit { return chk.Lit{V: struct{ X int }{3}} }\n\nfunc visit() int { return chk.Visit(ider(1)) }\n\n" +
			"func own() int { v := struct{ Y int }{4}; return v.Y }\n",
	})

	_, external := loadBothTestVariantsForDir(t, dir)

	if external == nil {
		t.Fatal("the external test variant must load")
	}

	testTypeRenames = make(map[types.Object]bool)
	t.Cleanup(func() { testTypeRenames = nil })

	outputPath := t.TempDir()
	lift := func(signature, name string) string {
		return fmt.Sprintf("[assembly: GoDynamicTypeLift(\"%x\", \"%s\")]\n", signature, name)
	}

	// The two records the package's own conversion publishes.
	if err := os.WriteFile(filepath.Join(outputPath, "package_info.cs"), []byte("// <ExportedTypeAliases>\n"+
		lift("struct{X int}", "Lit_V")+lift("interface{ID() int}", "Visit_n")+"// </ExportedTypeAliases>\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	base := Options{indentSpaces: 4, preferVarDecl: true, useChannelOperators: true, testPackagePath: "example/chk", testPackageName: "chk"}

	if _, _, err := convertTestVariant(external, testFileEntries(external), outputPath, "go", productionSeed{}, testVariantOptions(base, testProjectRecompile, true, "")); err != nil {
		t.Fatal(err)
	}

	cs := readConvertedTestFile(t, outputPath, "chk_test.cs")

	if want := "global::" + packageNamespace + ".chk_package.Lit_V(3)"; !strings.Contains(cs, want) {
		t.Errorf("the literal must name the package's type in full, %s:\n%s", want, cs)
	}

	if strings.Contains(cs, "chk_package.own") {
		t.Errorf("a type this package writes out is its own:\n%s", cs)
	}

	for iface := range interfaceImplementations {
		if strings.Contains(stripLocalTypeQualifier(iface, ""), "global::") {
			t.Errorf("the record keeps a root without its class: %s", stripLocalTypeQualifier(iface, ""))
		}
	}
}
