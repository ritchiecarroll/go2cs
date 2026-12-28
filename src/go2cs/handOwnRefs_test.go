// handOwnRefs_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestHandOwnRefsAreDeclaredByRef checks both ends of refLoweringHandOwnRefs in the library: a hand-owned file declares
// each named function with its pointers by `ref`, and the package's converted calls pass a place and no pointer object.
func TestHandOwnRefsAreDeclaredByRef(t *testing.T) {
	core := filepath.Join("..", "core")

	for key := range refLoweringHandOwnRefs {
		dot := strings.LastIndex(key, ".")
		pkgPath, name := key[:dot], key[dot+1:]
		files, err := filepath.Glob(filepath.Join(core, filepath.FromSlash(pkgPath), "*.cs"))

		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no C# files in the library (%v)", key, err)
		}

		declaration := regexp.MustCompile(`(?m)^[^/\n]*\bstatic [^=(\n]*\b` + name + `\(([^)]*)\) *(\{|=>)`)
		call := regexp.MustCompile(`= ` + name + `\(([^\n]*)\);`)
		declared, calls := 0, 0

		for _, file := range files {
			if strings.HasSuffix(file, "_test.cs") {
				continue
			}

			content, err := os.ReadFile(file)

			if err != nil {
				t.Fatal(err)
			}

			text := strings.ReplaceAll(string(content), "\r\n", "\n")

			for _, match := range declaration.FindAllStringSubmatch(text, -1) {
				declared++

				if !strings.Contains(text, "[module: go.GoManualConversion]") {
					t.Errorf("%s is declared in %s, which is not hand-owned", key, path.Base(filepath.ToSlash(file)))
				}

				if strings.Contains(match[1], "ж<") || !strings.Contains(match[1], "ref ") {
					t.Errorf("%s is declared as (%s): every pointer must be a ref", key, match[1])
				}
			}

			for _, match := range call.FindAllStringSubmatch(text, -1) {
				calls++

				if strings.Contains(match[1], AddressPrefix) || strings.Count(match[1], "ref ") != 2 {
					t.Errorf("a call of %s passes (%s): want the two places by ref", key, match[1])
				}
			}
		}

		if declared != 1 {
			t.Errorf("%s has %d declarations in the library's hand-owned files, want 1", key, declared)
		}

		if calls == 0 {
			t.Errorf("%s has no call in the library: the row is not needed, or this test no longer reads the calls", key)
		}
	}
}

// TestHandOwnRefsLowerWhateverTheBodyDoes: a registered function takes every pointer by ref, though its Go body hands the
// pointer to unsafe.Slice and the function is used as a value. The same function without the row keeps its boxes.
func TestHandOwnRefsLowerWhateverTheBodyDoes(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	pkg := loadRefLoweringFixture(t, map[string]string{
		"go.mod": "module example.com/handownrefs\n\ngo 1.23\n",
		"rows.go": `package handownrefs

import "unsafe"

func registered(z, x *uint, y uint) uint { return unsafe.Slice(z, 2)[1] + unsafe.Slice(x, 2)[1] + y }

func other(z, x *uint, y uint) uint { return unsafe.Slice(z, 2)[1] + unsafe.Slice(x, 2)[1] + y }

var values = []func(z, x *uint, y uint) uint{registered, other}

func use(s []uint) uint { return registered(&s[0], &s[2], 1) + other(&s[0], &s[2], 1) + values[0](&s[0], &s[2], 1) }
`,
	}, false)

	if len(pkg.Errors) > 0 {
		t.Fatalf("fixture did not type-check cleanly: %v", pkg.Errors)
	}

	key := pkg.Types.Path() + ".registered"
	refLoweringHandOwnRefs[key] = true
	defer delete(refLoweringHandOwnRefs, key)

	result := analyzeRefLowering(pkg.Fset, pkg.Syntax, pkg.Types, pkg.TypesInfo, censusLinknameHandles(pkg.Syntax),
		map[*ast.File]bool{pkg.Syntax[0]: true})

	for name, want := range map[string]bool{"registered": true, "other": false} {
		verdict := result.Funcs[name]

		if verdict == nil || len(verdict.Params) != 2 {
			t.Fatalf("%s: want a verdict with two pointer parameters, got %+v", name, verdict)
		}

		for _, param := range verdict.Params {
			if param.LoweredA != want {
				t.Errorf("%s, parameter %d: lowered=%v, want %v", name, param.Index, param.LoweredA, want)
			}
		}
	}
}
