// blankTypeParams_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

const blankTypeParamSource = `package m

type Box[T any] struct{ v T }

func (b Box[_]) Kind(_ int) string { return "box" }

func (b *(Box[_])) Count() int { _ = b; return 3 }

type Pair[K comparable, V any] struct {
	k K
	v V
}

func (p Pair[_, _]) Name() string { return "pair" }

func (p Pair[_, V]) Value() V { return p.v }

func first[_ any, T any](_ int, v T) T { return v }

func pair[_, _ any]() string { return "pair" }

type Tag[_ any] struct{ name string }

type Fn[_ any] func(int) int
`

// Each blank type parameter is renamed _ΔtN by its position in its own list, where the file is parsed; a blank VALUE
// parameter keeps its name, and the file still type-checks.
func TestBlankTypeParamsAreNamedWhereTheFileIsParsed(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parseFileUnparenAddressOperands(fset, "m.go", []byte(blankTypeParamSource))

	if err != nil {
		t.Fatal(err)
	}

	names := func(idents []*ast.Ident) []string {
		var out []string

		for _, ident := range idents {
			out = append(out, ident.Name)
		}

		return out
	}

	got := map[string][]string{}
	var valueBlanks []*ast.Ident

	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			key := decl.Name.Name

			if decl.Recv != nil {
				key = "recv " + key
				got[key] = names(receiverTypeParamIdents(decl.Recv.List[0].Type))
			} else {
				got[key] = names(fieldListIdents(decl.Type.TypeParams))
			}

			for _, field := range decl.Type.Params.List {
				valueBlanks = append(valueBlanks, field.Names...)
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if typeSpec, isType := spec.(*ast.TypeSpec); isType {
					got["type "+typeSpec.Name.Name] = names(fieldListIdents(typeSpec.TypeParams))
				}
			}
		}
	}

	want := map[string][]string{
		"type Box":   {"T"},
		"recv Kind":  {"_Δt0"},
		"recv Count": {"_Δt0"},
		"type Pair":  {"K", "V"},
		"recv Name":  {"_Δt0", "_Δt1"},
		"recv Value": {"_Δt0", "V"},
		"first":      {"_Δt0", "T"},
		"pair":       {"_Δt0", "_Δt1"},
		"type Tag":   {"_Δt0"},
		"type Fn":    {"_Δt0"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("type parameter names:\n got %v\nwant %v", got, want)
	}

	for _, ident := range valueBlanks {
		if ident.Name == "_" && isBlankTypeParamDef(ident) {
			t.Errorf("the blank value parameter at %v is recorded as a renamed type parameter", fset.Position(ident.Pos()))
		}
	}

	var renamed int

	ast.Inspect(file, func(node ast.Node) bool {
		if ident, isIdent := node.(*ast.Ident); isIdent && isBlankTypeParamDef(ident) {
			renamed++
		}

		return true
	})

	if renamed != 10 {
		t.Errorf("want the 10 renamed type parameters recorded, got %d", renamed)
	}

	config := types.Config{Importer: importer.Default()}

	if _, err := config.Check("m", fset, []*ast.File{file}, nil); err != nil {
		t.Errorf("the renamed file does not type-check: %v", err)
	}
}

// A blank type parameter's generated name is not refused, while a Go identifier spelled like one is.
func TestBlankTypeParamNamesAreRefusedOnlyInSource(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	load := func(source string) *markerGlyphRefusal {
		dir := t.TempDir()
		writeModuleFiles(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.23\n", "m.go": source})

		loaded, err := packages.Load(&packages.Config{
			Mode:      packages.LoadAllSyntax,
			Dir:       dir,
			ParseFile: parseFileUnparenAddressOperands,
		}, ".")

		if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
			t.Fatalf("load: %v %v", err, loaded)
		}

		return refuseMarkerGlyphIdentifiers(loaded[0])
	}

	if refusal := load(blankTypeParamSource); refusal != nil {
		t.Fatalf("the generated blank type parameter names were refused: %v", refusal.sites)
	}

	refusal := load(blankTypeParamSource + "\nfunc g[_Δt0 any]() {}\n\nvar _Δt7 int\n")

	if refusal == nil {
		t.Fatal("a source identifier spelled _ΔtN was not refused")
	}

	var refused []string

	for _, site := range refusal.sites {
		if !strings.Contains(site.text, "is the name go2cs gives a blank type parameter (_ΔtN)") {
			t.Errorf("refused with the wrong reason: %s", site.text)
		}

		refused = append(refused, strings.Fields(strings.TrimPrefix(site.text, "example.com/m."))[0])
	}

	if !reflect.DeepEqual(refused, []string{"_Δt0", "_Δt7"}) {
		t.Errorf("want the source _Δt0 and _Δt7 refused, and only those; got %q", refused)
	}
}
