// arrayValueHandedOutCopies_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the copy of an array value at the two places that handed out the storage itself: `panic(arr)`, whose value a
// recover reads after a later write to arr, and `return t, t` in a generic function, whose two results shared one array
// (a type parameter's own local moves out of a return, which only one result can take).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAnArrayValueHandedOutIsCopied(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/arrhanded\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type holder struct{ a [2]int }

func hoPanic(a [2]int) { panic(a) }

func hoPanicStruct(h holder) { panic(h) }

func hoPanicField(h *holder) { panic(h.a) }

func hoPanicDefer(a [2]int) {
	defer panic(a)
	a[0] = 9
}

func hoPanicInt(n int) { panic(n) }

func hoPanicLit() { panic([2]int{1, 2}) }

func hoTwice[T any](t T) (T, T) { return t, t }

func hoThrice[T any](t T, n int) (T, int, T, T) { return t, n, t, t }

func hoBoxed[T any](t T) (T, any) { return t, any(t) }

func hoOnce[T any](t T, n int) (T, int) { return t, n }

func hoApart[T any](t, u T) (T, T) { return t, u }

func main() {
	_, _ = hoTwice([2]int{1, 2})
	_, _, _, _ = hoThrice([2]int{1, 2}, 3)
	_, _ = hoBoxed([2]int{1, 2})
	_, _ = hoOnce([2]int{1, 2}, 3)
	_, _ = hoApart([2]int{1, 2}, [2]int{3, 4})
	defer func() { recover() }()
	hoPanic([2]int{1, 2})
	hoPanicStruct(holder{})
	hoPanicField(&holder{})
	hoPanicDefer([2]int{1, 2})
	hoPanicInt(1)
	hoPanicLit()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "arrhanded", "main.cs"))

	arms := []struct {
		function string
		want     string
		copies   int
	}{
		{"hoPanic", "throw panic(a.Clone())", 1},
		{"hoPanicStruct", "throw panic(h." + ValueCloneMethod + "())", 1},
		{"hoPanicField", ".a.Clone())", 1},
		{"hoPanicDefer", "a.Clone()", 1},
		// Nothing to copy: a value with no array, and a literal, which is storage of its own.
		{"hoPanicInt", "throw panic(n)", 0},
		{"hoPanicLit", "throw panic(", 0},
		// The local moves out in its LAST result; each result before it takes a copy.
		{"hoTwice", "return (t.ΔCopy(), t);", 1},
		{"hoThrice", "return (t.ΔCopy(), n, t.ΔCopy(), t);", 2},
		{"hoBoxed", "return (t.ΔCopy(), ", 1},
		{"hoOnce", "return (t, n);", 0},
		{"hoApart", "return (t, u);", 0},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		// A parameter's own entry copy (`a = a.Clone();`) is not under test.
		lines := []string{}

		for _, line := range strings.Split(body, "\n") {
			for _, name := range []string{"a", "h", "t", "u"} {
				for _, copy := range []string{"Clone", ValueCloneMethod, ValueCopyMethod} {
					line = strings.ReplaceAll(line, name+" = "+name+"."+copy+"();", "")
				}
			}

			lines = append(lines, line)
		}

		body = strings.Join(lines, "\n")

		if !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}

		copies := strings.Count(body, ".Clone()") + strings.Count(body, "."+ValueCloneMethod+"()") + strings.Count(body, "."+ValueCopyMethod+"()")

		if copies != arm.copies {
			t.Errorf("%s: want %d copies, got %d in\n%s", arm.function, arm.copies, copies, body)
		}
	}
}
