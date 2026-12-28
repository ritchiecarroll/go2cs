// whiteboxGenericInstance_integration_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeWhiteboxGenericInstanceModule writes the fixture for an internal test's cast of a CLOSED instance of a
// production generic that production's records do not carry as an open pair. Each package is one shape; all pass
// under go test.
//   - sf1: production records the pair by a CLOSED instance (`var Default Getter = &box[int]{v: 1}`), and the test
//     converts two instances. Before the cure the test recorded both again, which go2cs-gen gave one closed class name
//     (CS0102/CS0111/CS0579/CS8646), and the cast trailed type arguments on it (CS0308).
//   - n2iface: the interface is declared by the test.
//   - n2never: the interface is production's, but production never converts the type to it.
//   - n3: a generic interface whose method does not mention its parameter (`Tagged[string]`).
//   - n4: production converts to that interface too, and the test does it in a generic function as well.
//
// Each of n2iface, n2never and n3 failed with CS0308: the test recorded a closed pair, a closed class, and the cast named it
// with the arguments trailing.
func writeWhiteboxGenericInstanceModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "wbf")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/wbf\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "sf1", "p.go"), `package sf1

// Getter mentions no type parameter.
type Getter interface{ Get() any }

type box[T any] struct{ v T }

func (b *box[T]) Get() any { return b.v }

// Default makes production record the pair by a CLOSED instance.
var Default Getter = &box[int]{v: 1}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "sf1", "p_internal_test.go"), `package sf1

import "testing"

func TestTwoInstances(t *testing.T) {
	var g Getter = &box[int]{v: 2}
	var h Getter = &box[string]{v: "a"}
	if g.Get() != 2 || h.Get() != "a" || Default.Get() != 1 {
		t.Fatalf("got %v %v %v", g.Get(), h.Get(), Default.Get())
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n2iface", "p.go"), `package n2iface

type box[T any] struct{ v []T }

func (b *box[T]) Size() int { return len(b.v) }

// Use keeps box reachable in production without converting it to any interface.
func Use() int { b := &box[int]{v: []int{1, 2}}; return b.Size() }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n2iface", "p_internal_test.go"), `package n2iface

import "testing"

type sizer interface{ Size() int }

func TestTestDeclaredInterface(t *testing.T) {
	var s sizer = &box[int]{v: []int{1}}
	if s.Size() != 1 || Use() != 2 {
		t.Fatalf("got %v %v", s.Size(), Use())
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n2never", "p.go"), `package n2never

// Sizer is declared in production, but production never converts box to it.
type Sizer interface{ Size() int }

type box[T any] struct{ v []T }

func (b *box[T]) Size() int { return len(b.v) }

func Use() int { b := &box[int]{v: []int{1, 2}}; return b.Size() }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n2never", "p_internal_test.go"), `package n2never

import "testing"

func TestNeverConverted(t *testing.T) {
	var s Sizer = &box[int]{v: []int{1}}
	if s.Size() != 1 || Use() != 2 {
		t.Fatalf("got %v %v", s.Size(), Use())
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n3", "p.go"), `package n3

// Tagged never uses its parameter.
type Tagged[U any] interface{ Name() string }

type tbox[T any] struct{ v T }

func (b *tbox[T]) Name() string { return "tbox" }

func Use() string { b := &tbox[int]{v: 1}; return b.Name() }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n3", "p_internal_test.go"), `package n3

import "testing"

func TestUnusedParameter(t *testing.T) {
	var a Tagged[string] = &tbox[int]{v: 1}
	if a.Name() != "tbox" || Use() != "tbox" {
		t.Fatalf("got %v", a.Name())
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n4", "p.go"), `package n4

// Tagged never uses its parameter.
type Tagged[U any] interface{ Name() string }

type tbox[T any] struct{ v T }

func (b *tbox[T]) Name() string { return "tbox" }

type none struct{}

func (none) Name() string { return "none" }

var Default Tagged[string] = &tbox[int]{v: 1}

func None[T any]() Tagged[T] { return none{} }

func NonePointer[T any]() Tagged[T] { return &none{} }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "n4", "p_internal_test.go"), `package n4

import "testing"

func box[T, U any](v T) Tagged[U] { return &tbox[T]{v: v} }

func empty[U any](pointer bool) Tagged[U] {
	if pointer {
		return &none{}
	}

	return none{}
}

func TestProductionConvertsToo(t *testing.T) {
	var a Tagged[string] = &tbox[int]{v: 1}
	var b Tagged[bool] = &tbox[string]{v: "b"}
	names := Default.Name() + a.Name() + b.Name() + box[int, bool](1).Name()
	names += None[int]().Name() + NonePointer[int]().Name() + empty[int](true).Name() + empty[bool](false).Name()

	if want := "tboxtboxtboxtboxnonenonenonenone"; names != want {
		t.Fatalf("got %v, want %v", names, want)
	}

	if box[int, bool](1) == box[int, bool](1) || empty[int](false) != None[int]() {
		t.Fatal("two pointers are equal, or two values are not")
	}

	if _, isBox := box[int, bool](1).(*tbox[int]); !isBox {
		t.Fatal("the value is not the pointer that was converted")
	}
}
`)

	return moduleDir
}

// TestTestsRecurseWhiteboxGenericInstanceAdapters asserts each shape's record and cast:
//   - sf1 reuses production's ONE generic adapter, whose closed record production's loader now reads as the open pair,
//     and records nothing of its own;
//   - n2iface and n2never record the pair by its DEFINITION and name the test's one generic adapter, as the foreign
//     open route does;
//   - n3, whose interface is generic, records both definitions, and its one adapter takes the interface's argument too;
//   - n4 has such an adapter of its own beside production's.
//
// Production's own cast is the control.
func TestTestsRecurseWhiteboxGenericInstanceAdapters(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := writeWhiteboxGenericInstanceModule(t, root)
	outRoot := filepath.Join(root, "out")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	pkgDir := func(name string) string { return filepath.Join(outRoot, "src", "example.test", "wbf", name) }

	sf1Test := readGenerated(t, filepath.Join(pkgDir("sf1"), "p_internal_test.cs"))

	for _, want := range []string{
		"new global::go.example.test.wbf.sf1_package.boxжGetter<nint>(",
		"new global::go.example.test.wbf.sf1_package.boxжGetter<@string>(",
	} {
		if !strings.Contains(sf1Test, want) {
			t.Errorf("sf1: the internal test does not name production's generic adapter, %s:\n%s", want, sf1Test)
		}
	}

	for _, line := range strings.Split(readGenerated(t, filepath.Join(pkgDir("sf1"), "package_test_info.cs")), "\n") {
		if strings.Contains(line, "GoImplement") && strings.Contains(line, "box<") {
			t.Errorf("sf1: the test assembly records the production pair again: %s", strings.TrimSpace(line))
		}
	}

	if production := readGenerated(t, filepath.Join(pkgDir("sf1"), "p.cs")); !strings.Contains(production, "new boxжGetter<nint>(") {
		t.Errorf("control: production's cast no longer names its generic adapter:\n%s", production)
	}

	for _, arm := range []struct {
		pkg, record, cast string
	}{
		{"n2iface", "[assembly: GoImplement(typeof(global::go.example.test.wbf.n2iface_package.box<>), typeof(sizer), Pointer = true)]",
			"new n2iface_boxжsizer<nint>("},
		{"n2never", "[assembly: GoImplement(typeof(global::go.example.test.wbf.n2never_package.box<>), typeof(global::go.example.test.wbf.n2never_package.Sizer), Pointer = true)]",
			"new n2never_boxжSizer<nint>("},
		{"n3", "[assembly: GoImplement(typeof(global::go.example.test.wbf.n3_package.tbox<>), typeof(global::go.example.test.wbf.n3_package.Tagged<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]",
			"new n3_tboxжTagged<nint, @string>(Ꮡ("},
		{"n4", "[assembly: GoImplement(typeof(global::go.example.test.wbf.n4_package.none), typeof(global::go.example.test.wbf.n4_package.Tagged<>), Pointer = true",
			"new n4_internal_test_package.n4_noneжTagged<U>(Ꮡ("},
	} {
		if info := readGenerated(t, filepath.Join(pkgDir(arm.pkg), "package_test_info.cs")); !strings.Contains(info, arm.record) {
			t.Errorf("%s: missing the record %s in:\n%s", arm.pkg, arm.record, info)
		}

		if emitted := readGenerated(t, filepath.Join(pkgDir(arm.pkg), "p_internal_test.cs")); !strings.Contains(emitted, arm.cast) {
			t.Errorf("%s: missing the cast %s in:\n%s", arm.pkg, arm.cast, emitted)
		}
	}
}

// TestTestsRecurseWhiteboxGenericInstanceBuildsAndRuns is the same fixture built and run against go test: every
// package failed to compile before the cure.
func TestTestsRecurseWhiteboxGenericInstanceBuildsAndRuns(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	moduleDir := writeWhiteboxGenericInstanceModule(t, root)

	output, err := runTestsRecurseAction(t, "all", moduleDir, filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}

	for _, pkg := range []string{"sf1", "n2iface", "n2never", "n3", "n4"} {
		if want := "-tests example.test/wbf/" + pkg + ": validated"; !strings.Contains(output, want) {
			t.Errorf("missing %q\n%s", want, output)
		}
	}
}
