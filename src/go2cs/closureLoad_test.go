// closureLoad_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the one load that every package of a -recurse run converts from (closureLoad.go). The risk of a shared load is a
// package that reads what the conversion of an earlier one did to the syntax of a dependency, so several packages here import
// one dependency that holds every form the load rewrites: a range over a function, a field and an element off an explicit
// dereference, and parentheses around a type, a target, a pointer's name and a method call. The files have to be those of a
// load for each package.

package main

import (
	"bytes"
	"go/build"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// writeSharedDependencyModule writes a module of five packages in which three import one dependency.
func writeSharedDependencyModule(t *testing.T, dir string) {
	t.Helper()

	files := map[string]string{
		"go.mod": "module example.com/shared\n\ngo 1.23\n",
		"lib/lib.go": `package lib

import "iter"

type Point struct{ X, Y int }

func (p *Point) Move(by int) { p.X += by; p.Y += by }

type (
	Row  ([3]Point)
	Grid struct {
		rows [2]Row
		at   (*Point)
	}
)

func (g *Grid) All() iter.Seq2[int, *Point] {
	return func(yield func(int, *Point) bool) {
		for r := range g.rows {
			for c := range g.rows[r] {
				if !yield(r*3+c, &(*g).rows[r][c]) {
					return
				}
			}
		}
	}
}

func (g *Grid) First(sum int) (at int) {
	for i, p := range g.All() {
		if p.X+p.Y == sum {
			return i
		}
	}

	return -1
}

func (g *Grid) Fill() {
	for i, p := range g.All() {
		x := &(*p).X
		(*x) = i
		(p.Y) = i * 2
		(&(*p)).Move(1)
		g.at = (p)
	}
}

func Sum[T ~int](values iter.Seq[T]) (sum T) {
	for value := range values {
		(sum) += value
	}

	return sum
}

func Last(points *[3]Point) *int { return &(*points)[2].Y }
`,
		"left/left.go": `package left

import "example.com/shared/lib"

type Named struct{ lib.Grid }

func Fill() int {
	n := &Named{}
	(*n).Fill()

	for i, p := range n.All() {
		if p.X > 3 {
			return i
		}
	}

	return -1
}
`,
		"right/right.go": `package right

import "example.com/shared/lib"

type mover interface{ Move(int) }

func Move() int {
	points := [3]lib.Point{{1, 2}, {3, 4}, {5, 6}}
	var m mover = &points[2]
	m.Move(2)

	return lib.Sum(func(yield func(int) bool) { _ = yield(*lib.Last(&points)) && yield(1) })
}
`,
		"both/both.go": `package both

import (
	"example.com/shared/left"
	"example.com/shared/lib"
	"example.com/shared/right"
)

func Both() (int, int, int) {
	var g lib.Grid
	(&g).Fill()

	return left.Fill(), right.Move(), g.First(9)
}
`,
		"main.go": `package main

import (
	"example.com/shared/both"
	"example.com/shared/lib"
)

func main() {
	var g lib.Grid

	for i, p := range g.All() {
		defer func() { (*p).Move(i) }()
	}

	println(both.Both())
}
`,
	}

	for name, text := range files {
		writeModuleFile(t, filepath.Join(dir, filepath.FromSlash(name)), text)
	}
}

func sharedLoadOptions(outputDir string) Options {
	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	return Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           outputDir,
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}
}

func generatedFiles(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)

	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		content, err := os.ReadFile(path)
		relative, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(relative)] = content

		return err
	}); err != nil {
		t.Fatal(err)
	}

	return files
}

func TestSharedClosureLoadWritesWhatALoadPerPackageWrites(t *testing.T) {
	compareSharedClosureLoad(t, func(root string) { writeSharedDependencyModule(t, filepath.Join(root, "app")) }, nil,
		"src/example.com/shared/lib/lib.cs", "src/example.com/shared/both/both.cs")
}

// A dependency that converts from its portable files (portableFiles.go) gives every package above it other types than the
// closure's first load held. A package read from that load would meet two sets of them: a value of the changed package's
// type, embedded, asserted and passed on, does not type-check then. So the shared closure is the one with those files in place.
func TestSharedClosureLoadReadsAModulesPortableFiles(t *testing.T) {
	listPortable(t, "example.com/asmlib", "internal/bits")
	files := followFixture()

	files["asmlib/internal/bits/set.go"] = "package bits\n\ntype Set struct{ Words [2]uint64 }\n\n" +
		"func (s *Set) Add(x uint64) *Set { s.Words[0] = x; return s }\n\nfunc (s *Set) Len() int { return Count(s.Words[:]) }\n"
	files["asmlib/set.go"] = "package asmlib\n\nimport \"example.com/asmlib/internal/bits\"\n\ntype Set = bits.Set\n\n" +
		"type Lener interface{ Len() int }\n\nfunc Grow(s *Set) Lener { return s.Add(3) }\n"
	files["app/named/named.go"] = "package named\n\nimport (\n\t\"errors\"\n\n\t\"example.com/asmlib\"\n)\n\nvar Err = errors.New(\"none\")\n\ntype Named struct {\n\tasmlib.Set\n\tName string\n}\n\n" +
		"func New() *Named { return &Named{Name: \"n\"} }\n"
	files["app/main.go"] = "package main\n\nimport (\n\t\"example.com/app/named\"\n\t\"example.com/asmlib\"\n)\n\nfunc main() {\n\tn := named.New()\n" +
		"\tvar l asmlib.Lener = n\n\t_, grown := asmlib.Grow(&n.Set).(*asmlib.Set)\n\tprintln(asmlib.Engine(1), l.Len(), grown)\n}\n"

	compareSharedClosureLoad(t, func(root string) {
		for name, content := range files {
			writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
		}
	}, func(options *Options) {
		options.targetPlatform = "linux/amd64"
	}, "pkg/example.com/asmlib/internal/bits/count_others.cs", "src/example.com/app/named/named.cs")
}

// compareSharedClosureLoad converts the module in app/ of the tree that write makes with a load for each package and with the
// one load, and compares every file. The named files have to be among them.
func compareSharedClosureLoad(t *testing.T, write func(root string), change func(options *Options), named ...string) {
	t.Helper()
	isolateConverterPathGlobals(t)
	t.Cleanup(resetPortablePackages)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	write(root)

	// One output directory, moved away between the two runs: its path is in some of the generated files.
	outputDir := filepath.Join(root, "out")

	convert := func(reload string) map[string][]byte {
		t.Setenv(reloadPackagesVariable, reload)

		options := sharedLoadOptions(outputDir)

		if change != nil {
			change(&options)
		}

		build.Default.GOROOT = options.goRoot
		build.Default.GOPATH = options.goPath
		converter := NewModuleConverter(options)

		var warnings bytes.Buffer
		log.SetOutput(&warnings)
		err := converter.ConvertModule(appDir)
		log.SetOutput(os.Stderr)

		if err != nil {
			t.Fatalf("ConvertModule: %v\n%s", err, &warnings)
		}

		// What does not type-check from the shared load takes a load of its own, so the files alone would not show it.
		if strings.Contains(warnings.String(), "loading its closure again") {
			t.Errorf("a package did not convert from the shared load:\n%s", &warnings)
		}

		if shared := converter.options.closure != nil; shared != (reload == "") {
			t.Fatalf("%s=%q: the run shares its load: %t", reloadPackagesVariable, reload, shared)
		}

		files := generatedFiles(t, outputDir)

		if err := os.Rename(outputDir, filepath.Join(root, "done"+reload)); err != nil {
			t.Fatal(err)
		}

		return files
	}

	each, shared := convert("1"), convert("")

	for _, name := range named {
		if len(each[name]) == 0 {
			t.Fatalf("%s is not among the %d files", name, len(each))
		}
	}

	for name, content := range each {
		if got, ok := shared[name]; !ok {
			t.Errorf("%s: only a load per package writes it", name)
		} else if !bytes.Equal(got, content) {
			t.Errorf("%s: with a load per package\n%s\nfrom the shared load\n%s", name, content, got)
		}
	}

	for name := range shared {
		if _, ok := each[name]; !ok {
			t.Errorf("%s: only the shared load writes it", name)
		}
	}
}

func TestSharedClosureLoadGivesAPackageItsOwnSyntax(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeSharedDependencyModule(t, appDir)

	options := sharedLoadOptions(filepath.Join(root, "out"))
	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath
	converter := NewModuleConverter(options)

	loaded, err := converter.loadClosure(appDir)

	if err != nil {
		t.Fatal(err)
	}

	closure := converter.sharedClosureLoad(loaded)

	if closure == nil {
		t.Fatal("the closure is not shared")
	}

	const lib, both = "example.com/shared/lib", "example.com/shared/both"
	cfg := &packages.Config{ParseFile: parseFileUnparenAddressOperands}
	own := closure.packageToConvert(lib, closure[lib].Dir, cfg)

	if own == nil {
		t.Fatal("the package takes a load of its own")
	}

	if own.Types == closure[lib].Types || own.TypesInfo == closure[lib].TypesInfo || own.Syntax[0] == closure[lib].Syntax[0] {
		t.Error("the package converts from the syntax or the types that the packages above it read")
	}

	above := closure.packageToConvert(both, closure[both].Dir, cfg)

	if above == nil || above.Imports[lib] != closure[lib] {
		t.Error("a package above does not import the shared package")
	}

	// A package whose directory is not the one asked for, and one the closure does not hold, take a load of their own.
	if closure.packageToConvert(lib, closure[both].Dir, cfg) != nil || closure.packageToConvert("example.com/other", appDir, cfg) != nil {
		t.Error("a package that the closure does not hold came from it")
	}

	closure[lib].IllTyped = true

	if closure.packageToConvert(lib, closure[lib].Dir, cfg) != nil {
		t.Error("a package with an error came from the shared load, which does not report it")
	}
}
