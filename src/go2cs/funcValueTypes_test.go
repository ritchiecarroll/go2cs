// funcValueTypes_test.go - Gbtc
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

// TestFuncValuesKeepTheirTypeIntoAny pins the three emissions the behavioral program FuncValueTypes runs: a method
// value converted straight to any is one operand of the cast; a variadic func argument for an any parameter carries its Go
// func type; and a value receiver's variadic method value takes a variadic tail wherever it stands.
func TestFuncValuesKeepTheirTypeIntoAny(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fnval\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type T struct{ n int }

func (t T) M(x int)            { fmt.Println(t.n, x) }
func (t T) N()                 { fmt.Println(t.n) }
func (t T) V(xs ...int) string { return fmt.Sprint(t.n, xs) }

type I interface{ M(int) }

func sum(xs ...int) int  { return len(xs) }
func plain(xs []int) int { return len(xs) }
func take(v any) bool    { _, ok := v.(func(...int) int); return ok }

func give(t T) func(...int) string { return t.V }

func main() {
	t := T{1}
	var i I = t
	any(t.M).(func(int))(1)
	any(t.N).(func())()
	any(i.M).(func(int))(2)
	any(t.V).(func(...int) string)(4)
	f := sum
	fmt.Println(take(sum), take(plain), take(f), take(func(xs ...int) int { return 0 }))
	fmt.Println(give(t)(3), []any{sum}[0] != nil)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "fnval", "main.cs"))

	for _, want := range []string{
		`((any)([GoWrapper("T.M-fm")] (nint p1) => tʗ1.M(p1)))._ᶠ<Action<nint>>()(1);`,
		`((any)([GoWrapper("T.N-fm")] () => tʗ2.N()))._ᶠ<Action>()();`,
		// A variadic one is one operand already, through the cast to its Go func type.
		`((any)((Funcꓸꓸꓸ<nint, @string>)([GoWrapper("T.V-fm")] (params ꓸꓸꓸnint p1) => tʗ3.V(p1))))._ᶠ<Funcꓸꓸꓸ<nint, @string>>()(4);`,
		// An interface's method value is a method group, which needs no parentheses.
		"((any)i.M)._ᶠ<Action<nint>>()(2);",
		`take(((Funcꓸꓸꓸ<nint, nint>)(sum))), take(plain), take((f).OrTypedNilFunc()), take(((Funcꓸꓸꓸ<nint, nint>)([GoFunc("`,
		`return [GoWrapper("T.V-fm")] (params ꓸꓸꓸnint p1) => tʗ1.V(p1);`,
		// The element's own cast is not written twice.
		"slice<any>([(Funcꓸꓸꓸ<nint, nint>)(sum)])",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("expected %q in the emission:\n%s", want, mainCs)
		}
	}
}
