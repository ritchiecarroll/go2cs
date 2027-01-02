// cgoRecurseSubstitution_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// P3's INC 1 review, finding 1 (MUST; COORD's ruling): under -recurse=nuget a module SUBSTITUTED by a published package
// leaves the convert-set, so no per-package rule of the seat reads it, while the closure type-checks cgo-ON and the
// published package was converted cgo-OFF. A //go:build cgo / !cgo pair in it would type-check against the cgo-on file
// and bind the published cgo-off one: silently, with the same exported names.
//
// The check is driven here against a REAL closure: example.com/dep (its q package holds the pair) is loaded through the
// module driver's own loadClosure and partition, and named substituted. Producing a substitution end to end needs a
// feed whose published package qualifies (nugetSubstitution.go); the decision this row holds is the check's.
func cgoSplitClosure(t *testing.T, cgo bool, pair bool) (*ModuleConverter, string) {
	return cgoSplitClosureTagged(t, cgo, pair, false)
}

// cgoSplitClosureTagged is cgoSplitClosure; tagged puts the pair under the run's own build tag (-tags cgosplittag) and
// adds a plain file for the build without it, so the split exists only for a `go list` that carries the run's tags.
func cgoSplitClosureTagged(t *testing.T, cgo, pair, tagged bool) (*ModuleConverter, string) {
	t.Helper()

	return cgoSplitClosureOf(t, cgo, pair, tagged, "package main\n\nimport (\n\t\"fmt\"\n\n\tq \"example.com/dep/q\"\n)\n\nfunc main() {\n\tfmt.Println(q.Mode())\n}\n")
}

// cgoSplitClosureOf is cgoSplitClosureTagged with the program's own main.go.
func cgoSplitClosureOf(t *testing.T, cgo, pair, tagged bool, program string) (*ModuleConverter, string) {
	t.Helper()

	return cgoSplitClosureWith(t, cgo, pair, tagged, program, nil)
}

// cgoSplitClosureWith is cgoSplitClosureOf with more files below example.com/dep, each by its path there.
func cgoSplitClosureWith(t *testing.T, cgo, pair, tagged bool, program string, sources map[string]string) (*ModuleConverter, string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	depDir := filepath.Join(root, "dep")

	writeModuleFile(t, filepath.Join(depDir, "go.mod"), "module example.com/dep\n\ngo 1.23\n")

	switch {
	case tagged:
		writeModuleFile(t, filepath.Join(depDir, "q", "q_cgo.go"), strings.Replace(cgoRecursePairOn, "//go:build cgo", "//go:build cgo && cgosplittag", 1))
		writeModuleFile(t, filepath.Join(depDir, "q", "q_nocgo.go"), strings.Replace(cgoRecursePairOff, "//go:build !cgo", "//go:build !cgo && cgosplittag", 1))
		writeModuleFile(t, filepath.Join(depDir, "q", "q_plain.go"), "//go:build !cgosplittag\n\npackage pair\n\n// Mode names the build.\nfunc Mode() string { return \"untagged\" }\n")
	case pair:
		writeModuleFile(t, filepath.Join(depDir, "q", "q_cgo.go"), cgoRecursePairOn)
		writeModuleFile(t, filepath.Join(depDir, "q", "q_nocgo.go"), cgoRecursePairOff)
	default:
		writeModuleFile(t, filepath.Join(depDir, "q", "q.go"), "package pair\n\n// Mode names the build.\nfunc Mode() string { return \"one file\" }\n")
	}

	for path, source := range sources {
		writeModuleFile(t, filepath.Join(depDir, filepath.FromSlash(path)), source)
	}

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/app\n\ngo 1.23\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), program)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = goRoot

	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "out"), recurse: true, nugetRefs: true,
		parseCgoTargets: cgo, targetPlatform: runtime.GOOS + "/" + runtime.GOARCH, indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}

	if tagged {
		options.buildTags = []string{"cgosplittag"}
	}

	m := NewModuleConverter(options)

	closure, err := m.loadClosure(appDir)

	if err != nil {
		t.Fatal(err)
	}

	m.partition(closure)

	return m, appDir
}

func TestASubstitutedModuleWithACgoSplitPackageIsRefusedUnderRecurseCgo(t *testing.T) {
	m, appDir := cgoSplitClosure(t, true, true)
	err := m.refuseCgoSplitSubstitutions(appDir, map[string]*nugetSubstitution{"example.com/dep": {module: "example.com/dep", nugetID: "dep.nuget"}})

	if err == nil {
		t.Fatal("a substituted module whose package q Go builds from different files with cgo on was not refused")
	}

	for _, want := range []string{"example.com/dep", "example.com/dep/q", "dep.nuget"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q: %v", want, err)
		}
	}
}

// The controls: the same split without -cgo (the closure is cgo-off, as the published package is), and a substituted
// module whose package has one file for both builds.
func TestASubstitutedModuleIsKeptWhereTheCgoBuildsAgree(t *testing.T) {
	for _, c := range []struct {
		name      string
		cgo, pair bool
	}{
		{"without -cgo", false, true},
		{"no split", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, appDir := cgoSplitClosure(t, c.cgo, c.pair)

			if err := m.refuseCgoSplitSubstitutions(appDir, map[string]*nugetSubstitution{"example.com/dep": {module: "example.com/dep", nugetID: "dep.nuget"}}); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}

// P3's INC 1 CLEAR, one SHOULD (COORD's ruling): the check's `go list` carries the run's build flags, as the closure
// load does. Here the split exists only under the run's own tag, and the untagged file is the same both ways, so a
// listing without the run's tags reads no difference.
func TestASubstitutedModuleWhoseCgoSplitIsUnderTheRunsTagIsRefused(t *testing.T) {
	m, appDir := cgoSplitClosureTagged(t, true, false, true)
	err := m.refuseCgoSplitSubstitutions(appDir, map[string]*nugetSubstitution{"example.com/dep": {module: "example.com/dep", nugetID: "dep.nuget"}})

	if err == nil || !strings.Contains(err.Error(), "example.com/dep/q") {
		t.Fatalf("a substituted module whose package splits on cgo under the run's tag was not refused: %v", err)
	}
}

// A package made by nugetgo-pack.ps1 -Cgo was converted with cgo on, so it is the run WITHOUT -cgo that sees other files. A
// program that names the package is refused there, by the file that names it. One that imports it for its registration
// alone is served, as a run with -cgo is, and so is a package that has one file for both builds.
func TestAPackageMadeWithCgoIsServedWhereItsFilesAreTheRunsOrNothingOfItIsNamed(t *testing.T) {
	const (
		naming = "package main\n\nimport \"example.com/dep/q\"\n\nfunc main() { println(pair.Mode()) }\n"
		dotted = "package main\n\nimport . \"example.com/dep/q\"\n\nfunc main() { println(Mode()) }\n"
		blank  = "package main\n\nimport _ \"example.com/dep/q\"\n\nfunc main() {}\n"
	)

	for _, c := range []struct {
		name, program string
		cgo, pair     bool
		refused       bool
	}{
		{"with -cgo, named", naming, true, true, false},
		{"without -cgo, named", naming, false, true, true},
		{"without -cgo, by a dot import", dotted, false, true, true},
		{"without -cgo, for its registration alone", blank, false, true, false},
		{"without -cgo, one file for both builds", naming, false, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, appDir := cgoSplitClosureOf(t, c.cgo, c.pair, false, c.program)
			err := m.refuseCgoSplitSubstitutions(appDir, map[string]*nugetSubstitution{"example.com/dep": {module: "example.com/dep", nugetID: "dep.nuget", cgo: true}})

			if !c.refused {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}

				return
			}

			if err == nil {
				t.Fatal("a program that names a package whose files differ with cgo was not refused")
			}

			for _, want := range []string{"example.com/dep/q", "dep.nuget", "example.com/app/main.go", "convert with -cgo"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the refusal does not name %q: %v", want, err)
				}
			}
		})
	}
}

// H's reading of the seat, point 1: the program names a second package that is built over the split one. It is type-checked
// against the cgo-off files two packages down and bound to an assembly compiled over the cgo-on ones, so it is refused as if it
// named the split package. A blank import anywhere on the way serves the registration alone, and stays.
func TestAPackageBuiltOverACgoSplitOneIsRefusedWithoutCgo(t *testing.T) {
	const program = "package main\n\nimport \"example.com/dep/p\"\n\nfunc main() { println(p.Mode()) }\n"

	for _, c := range []struct {
		name    string
		sources map[string]string // below example.com/dep, beside q with its cgo / !cgo pair
		cgo     bool
		refused bool
	}{
		{"one package up", map[string]string{"p/p.go": "package p\n\nimport pair \"example.com/dep/q\"\n\nfunc Mode() string { return pair.Mode() }\n"}, false, true},
		{"two packages up", map[string]string{
			"p/p.go": "package p\n\nimport \"example.com/dep/r\"\n\nfunc Mode() string { return r.Mode() }\n",
			"r/r.go": "package r\n\nimport pair \"example.com/dep/q\"\n\nfunc Mode() string { return pair.Mode() }\n"}, false, true},
		{"for its registration alone", map[string]string{"p/p.go": "package p\n\nimport _ \"example.com/dep/q\"\n\nfunc Mode() string { return \"p\" }\n"}, false, false},
		{"with -cgo", map[string]string{"p/p.go": "package p\n\nimport pair \"example.com/dep/q\"\n\nfunc Mode() string { return pair.Mode() }\n"}, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, appDir := cgoSplitClosureWith(t, c.cgo, true, false, program, c.sources)
			err := m.refuseCgoSplitSubstitutions(appDir, map[string]*nugetSubstitution{"example.com/dep": {module: "example.com/dep", nugetID: "dep.nuget", cgo: true}})

			if !c.refused {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}

				return
			}

			if err == nil {
				t.Fatal("a program that names a package built over one whose files differ with cgo was not refused")
			}

			for _, want := range []string{"example.com/dep/p is built over example.com/dep/q", "dep.nuget", "main.go"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the refusal does not name %q: %v", want, err)
				}
			}
		})
	}
}

// H's reading, point 2: a package made with other build tags than the run's is taken only where Go builds the same files under both.
// go-sqlite3 chooses what its SQLite can do by tags, which the package has not set.
func TestAPackageMadeWithOtherBuildTagsConvertsLocallyWhereItsFilesDiffer(t *testing.T) {
	const program = "package main\n\nimport pair \"example.com/dep/q\"\n\nfunc main() { println(pair.Mode()) }\n"
	feature := map[string]string{"q/feature.go": "//go:build feature\n\npackage pair\n\n// Feature is there under the tag alone.\nconst Feature = true\n"}

	for _, c := range []struct {
		name      string
		packed    []string
		run       []string
		sources   map[string]string
		wantUnfit bool
	}{
		{"the same tags in another order", []string{"safe", "purego"}, []string{"purego", "safe"}, feature, false},
		{"a tag of the run selects a file", []string{"safe", "purego", "noasm"}, []string{"safe", "purego", "noasm", "feature"}, feature, true},
		{"a tag of the package selected a file", []string{"feature"}, nil, feature, true},
		{"a tag that selects nothing", []string{"safe", "purego", "noasm"}, []string{"other"}, feature, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, appDir := cgoSplitClosureWith(t, true, true, false, program, c.sources)
			m.options.buildTags = c.run
			reason, err := m.buildTagsUnfit(appDir, &nugetSubstitution{module: "example.com/dep", nugetID: "dep.nuget", packageVersion: "1.0.0", cgo: true, tags: c.packed})

			if err != nil {
				t.Fatal(err)
			}

			if (reason != "") != c.wantUnfit {
				t.Fatalf("unfit %t, want %t: %s", reason != "", c.wantUnfit, reason)
			}

			if c.wantUnfit && !(strings.Contains(reason, "dep.nuget 1.0.0") && strings.Contains(reason, "example.com/dep/q")) {
				t.Errorf("the reason does not name the package and its version: %s", reason)
			}
		})
	}
}
