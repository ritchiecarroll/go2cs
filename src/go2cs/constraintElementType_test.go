// constraintElementType_test.go - Gbtc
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

// TestConstraintNamesALocalElementType pins the C# constraint of a slice or map set whose element is a type of this
// package. Read off the constraint's text, `[S ~[]Dot]` in package main named the class app_package after the import
// path (CS0246). The behavioral program TypeParamLocalElement runs each form.
func TestConstraintNamesALocalElementType(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/app\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Dot struct{ id int }

func last[S ~[]Dot](dots S) S                 { return dots[len(dots)-1:] }
func boxes[S ~[]*Dot](dots S) int             { return dots[0].id }
func at[M ~map[Dot][]Dot](m M, k Dot) int     { return len(m[k]) }
func grid[M ~map[[2]int]string](m M) string   { return m[[2]int{1, 2}] }
func plain[S ~[]E, E any](s S) int           { return len(s) }

func main() {
	fmt.Println(last([]Dot{{1}}), boxes([]*Dot{{2}}), at(map[Dot][]Dot{}, Dot{}), grid(map[[2]int]string{}))
}
`)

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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "app", "main.cs"))

	for _, want := range []string{
		"ISlice<Dot>, ISupportMake<S>, ISliceWrap<S, Dot>, new()",
		"ISlice<ж<Dot>>, ISupportMake<S>, ISliceWrap<S, ж<Dot>>, new()",
		"IMap<Dot, slice<Dot>>, ISupportMake<M>, new()",
		// The key's own bracket does not end the key.
		"IMap<array<nint>, @string>, ISupportMake<M>, new()",
		"ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}
}
