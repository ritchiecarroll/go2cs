// vendoredRemapRace_test.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// TestModuleTwinOfVendoredPathWinsEveryWalk guards captureImportDirs' tie-break (packageStateOperations.go). A
// module's own golang.org/x/net/idna and the standard library's vendored copy share one import-path SPELLING:
// net/http imports "golang.org/x/net/idna" and the loader resolves it to GOROOT/src/vendor. importPackageDirs is
// keyed by that spelling and filled by a walk over Go maps, whose order is random, so first-writer-wins gave the
// key to whichever side the walk reached first. When the vendored side won, getRecurseDependencyInfo took the
// module's package for stdlib, the -recurse reference fell through to a path nothing writes, and the build failed
// CS0234 (x/crypto/ssh's cryptobyte, echo's autocert over idna, quic-go's chacha20poly1305) in some runs only.
//
// The fixture is the real shape, offline: an app that imports net/http and its own golang.org/x/net/idna, the
// latter a local `replace`. The graph is loaded once; the walk then runs many times over it, and every run must
// give the key to the module's package, in both maps and in the reference -recurse emits. The count of runs that
// did not is reported, so the race shows at the base (first-writer-wins) as a number, not a hunch.
func TestModuleTwinOfVendoredPathWinsEveryWalk(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads net/http's closure via go/packages")
	}

	const key = "golang.org/x/net/idna"
	const walks = 400

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	twinDir := filepath.Join(root, "xnet")

	writeModuleFile(t, filepath.Join(twinDir, "go.mod"), "module golang.org/x/net\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(twinDir, "idna", "idna.go"),
		"package idna\n\nfunc ToASCII(s string) (string, error) {\n\treturn s, nil\n}\n")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"),
		"module example.com/app\n\ngo 1.23\n\nrequire golang.org/x/net v0.0.0\n\nreplace golang.org/x/net => "+filepath.ToSlash(twinDir)+"\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport (\n\t\"net/http\"\n\n\t\"golang.org/x/net/idna\"\n)\n\nfunc main() {\n\ts, _ := idna.ToASCII(\"x\")\n\t_ = http.MethodGet + s\n}\n")

	loaded, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedImports | packages.NeedDeps | packages.NeedFiles,
		Dir:  appDir,
		Env:  converterLoaderEnv("GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local"),
	}, ".")

	if err != nil || len(loaded) != 1 {
		t.Fatalf("fixture load failed: err=%v packages=%d", err, len(loaded))
	}

	if len(loaded[0].Errors) > 0 {
		t.Fatalf("fixture loaded with errors: %v", loaded[0].Errors)
	}

	app := loaded[0]
	twin := app.Imports[key]

	if twin == nil || twin.PkgPath != key || filepath.Clean(twin.Dir) != filepath.Join(twinDir, "idna") {
		t.Fatalf("the app's own %s did not load from the twin module: %+v", key, twin)
	}

	// Control: the graph must also hold the vendored remap under the same spelling, or there is no race to lose and
	// the walk below proves nothing.
	var remap *packages.Package

	packages.Visit([]*packages.Package{app}, func(p *packages.Package) bool {
		if imported := p.Imports[key]; imported != nil && imported.PkgPath == "vendor/"+key {
			remap = imported
		}

		return true
	}, nil)

	if remap == nil {
		t.Fatalf("no package in net/http's closure imports %s as the GOROOT-vendored remap: the fixture no longer races", key)
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:            goRoot,
		go2csPath:         filepath.Join(root, "runtime"),
		recurseOutputRoot: filepath.Join(root, "out"),
		recurse:           true,
		mainModulePath:    "example.com/app",
	}

	wantDir := filepath.Join(options.recurseOutputRoot, "pkg", filepath.FromSlash(key))

	// The walk only: no Dir and no files, so resetPackageState reads no package doc from disk.
	walkRoot := *app
	walkRoot.Dir, walkRoot.GoFiles = "", nil

	var lost []string

	for range walks {
		resetPackageState(&walkRoot)

		dir := filepath.Clean(importPackageDirs[key].Dir)
		owner := importedPackages[key]
		info, ok := getRecurseDependencyInfo(key, options)

		switch {
		case dir != filepath.Clean(twin.Dir):
			lost = append(lost, "importPackageDirs dir "+dir)
		case owner != twin:
			lost = append(lost, "importedPackages holds "+owner.PkgPath)
		case !ok || filepath.Dir(info.ProjectReference) != wantDir:
			lost = append(lost, "reference "+info.ProjectReference)
		}
	}

	t.Logf("%d of %d walks gave %s to the vendored remap", len(lost), walks, key)

	if len(lost) > 0 {
		t.Fatalf("%d of %d walks did not give %s to the module's own package (want dir %s, reference under %s); first: %s",
			len(lost), walks, key, twin.Dir, wantDir, strings.Join(lost[:min(3, len(lost))], "; "))
	}
}
