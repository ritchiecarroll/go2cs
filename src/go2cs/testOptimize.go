// testOptimize.go - Gbtc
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
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// A converted test assembly is compiled without optimization so runtime.Caller reads per-call lines (go.lib.symbols.targets).
// The cost is liveness: a spill slot of the unoptimized frame keeps a value alive that Go lets the collector take, so a test
// that drops an object, collects and counts what is left can fail. The standard library's hosts that need optimization are
// named in GoOptimizedTestHosts, and testOptimizedHosts_test.go holds that list to its admission rule. -test-optimize is the
// same opt-in for any other package, a module row above all (COORD 2026-12-20): client-go's transport tests drop a
// *tls.Config and count its TLS transport cache, and 7 of them fail as built and pass optimized.
//
// Each entry is <import path>=<Test>, the test that needs the optimized host, and the converter refuses an entry its own
// rule would refuse: the test must exist, and no _test.go file of the package may read caller lines.

var testOptimizeEntryPattern = regexp.MustCompile(`^([^=\s]+)=(Test\w*)$`)

// parseTestOptimizeList reads -test-optimize's comma-separated <import path>=<Test> entries.
func parseTestOptimizeList(value string) (map[string]string, error) {
	entries := map[string]string{}

	if strings.TrimSpace(value) == "" {
		return entries, nil
	}

	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		match := testOptimizeEntryPattern.FindStringSubmatch(entry)

		if match == nil {
			return nil, fmt.Errorf("entry %q is not <import path>=Test<Name>", entry)
		}

		if _, listed := entries[match[1]]; listed {
			return nil, fmt.Errorf("package %s is listed twice", match[1])
		}

		entries[match[1]] = match[2]
	}

	return entries, nil
}

// testOptimizeProperty is the test csproj's opt-in line for importPath when -test-optimize lists it, or "". An explicit
// -p:GoTestOptimize=false is a global property, so it still builds the host unoptimized, for an A/B arm.
func testOptimizeProperty(importPath string, options Options) string {
	if _, listed := options.testOptimize[importPath]; listed {
		return "\r\n    <GoTestOptimize>true</GoTestOptimize>"
	}

	return ""
}

var expectedTestLinePattern = regexp.MustCompile(`_test\.go:[0-9]+`)

// callerLineReadersOf answers where a _test.go file reads caller lines, as file:line positions, and which top-level
// functions it declares.
func callerLineReadersOf(fileSet *token.FileSet, file *ast.File) (readers []string, funcs []string) {
	runtimeName := ""

	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == "runtime" {
			runtimeName = "runtime"

			if spec.Name != nil {
				runtimeName = spec.Name.Name
			}
		}
	}

	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
			funcs = append(funcs, fn.Name.Name)
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if ident, ok := n.X.(*ast.Ident); ok && runtimeName != "" && ident.Name == runtimeName {
				switch n.Sel.Name {
				case "Caller", "Callers", "CallersFrames":
					readers = append(readers, fileSet.Position(n.Pos()).String()+" runtime."+n.Sel.Name)
				}
			}
		case *ast.BasicLit:
			if n.Kind == token.STRING && expectedTestLinePattern.MatchString(n.Value) {
				readers = append(readers, fileSet.Position(n.Pos()).String()+" expected line "+n.Value)
			}
		}

		return true
	})

	return readers, funcs
}

// testOptimizeReach records, for the end-of-run warning, whether any -tests conversion ran and which -test-optimize
// entries one reached. Guarded, since one run's conversions can be concurrent.
var testOptimizeReach struct {
	sync.Mutex
	ran     bool
	reached map[string]bool
}

// noteTestConversion records that a -tests conversion reached importPath (testConversion.go, at the admission check).
func noteTestConversion(importPath string, options Options) {
	testOptimizeReach.Lock()
	defer testOptimizeReach.Unlock()

	testOptimizeReach.ran = true

	if _, listed := options.testOptimize[importPath]; listed {
		if testOptimizeReach.reached == nil {
			testOptimizeReach.reached = map[string]bool{}
		}

		testOptimizeReach.reached[importPath] = true
	}
}

// unreachedTestOptimizeEntries answers, sorted, the -test-optimize entries that no -tests conversion of this run
// reached, such as a mistyped import path. It answers none when no -tests conversion ran: then no entry could have.
func unreachedTestOptimizeEntries(options Options) []string {
	testOptimizeReach.Lock()
	defer testOptimizeReach.Unlock()

	var unreached []string

	if !testOptimizeReach.ran {
		return unreached
	}

	for importPath := range options.testOptimize {
		if !testOptimizeReach.reached[importPath] {
			unreached = append(unreached, importPath)
		}
	}

	sort.Strings(unreached)

	return unreached
}

// admitOptimizedTestHost applies the admission rule to a -test-optimize entry, over the _test.go files of the package's
// test variants, the external test package's included. It reads those files only: a package whose tests read caller
// lines through a helper in a non-test file or in another package, or build the expected text at run time, is
// admitted, and must not be listed (docs/KnownIssues.md, converted-tests-that-check-collection).
func admitOptimizedTestHost(importPath, test string, variants []*packages.Package) error {
	seen := map[string]bool{}
	found := false
	var readers []string

	for _, variant := range variants {
		if variant == nil || variant.Fset == nil {
			continue
		}

		for _, file := range variant.Syntax {
			name := variant.Fset.Position(file.Pos()).Filename

			if !strings.HasSuffix(name, "_test.go") || seen[name] {
				continue
			}

			seen[name] = true
			fileReaders, funcs := callerLineReadersOf(variant.Fset, file)
			readers = append(readers, fileReaders...)

			for _, fn := range funcs {
				found = found || fn == test
			}
		}
	}

	if !found {
		return fmt.Errorf("-test-optimize: package %s has no test %s, the test its entry names", importPath, test)
	}

	if len(readers) > 0 {
		sort.Strings(readers)

		return fmt.Errorf("-test-optimize: package %s reads caller lines in its tests (%s); an optimized host loses them",
			importPath, strings.Join(readers, "; "))
	}

	return nil
}
