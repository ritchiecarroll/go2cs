// nestedMapStoreValue_test.go - Gbtc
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

// A store into a map held in a map is written `m["a"].Set("b", v)` and rendered its value by itself, with two of the
// conversions the single-index store makes. `m["a"]["b"] = 5` into a map[string]map[string]any therefore stored a C#
// int, which is Go's int32: a later `.(int)` failed and `== any(5)` was false, without a message. A pointer stored as an
// error was CS1503. The value now goes through the same code as every assigned value, and each nested store below must
// read as its single-index twin does, its key too.
//
// And `go func(x any) {…}(s)`, s a string: the lambda fits golib's goǃ of a WaitCallback too, whose next parameter is the
// caller's file, a C# string that a Go string converts to, so the goroutine ran with x nil.
//
// Both were wrong in every release before. The behavioral rows are NestedMapStore and GoStmtValueReturn.
func TestANestedMapStoreAndAStartedLiteralTakeTheGoValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/nested\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type failure struct{ code int }

func (f *failure) Error() string { return "failure" }

const limit = 7

func main() {
	config, one := map[string]map[string]any{"s": {}}, map[string]any{}
	config["s"]["int"] = 8080
	one["int"] = 8080
	config["s"]["float"] = 0.5
	one["float"] = 0.5
	config["s"]["const"] = limit
	one["const"] = limit
	config["s"]["string"] = "n"
	one["string"] = "n"
	config["s"]["pointer"] = (*failure)(nil)
	one["pointer"] = (*failure)(nil)

	failures, last := map[string]map[int]error{"x": {}}, map[int]error{}
	failures["x"][1] = &failure{1}
	last[1] = &failure{1}

	keyed, plain := map[string]map[any]int{"k": {}}, map[any]int{}
	keyed["k"][2] = 11
	plain[2] = 11
	keyed["k"][limit] = 12
	plain[limit] = 12
	keyed["k"]["s"] = 13
	plain["s"] = 13

	n := byte(250)
	narrow, flat := map[string]map[int]byte{"x": {}}, map[int]byte{}
	narrow["x"][1] = n + 10
	flat[1] = n + 10
	fmt.Println(config, one, failures, last, narrow, flat, keyed, plain)

	text := "text"
	go func(first any) { fmt.Println(first) }(text)
	go func(second any) { fmt.Println(second) }("constant")
	go func(third any, m int) { fmt.Println(third) }(text, 1)
	go func(fourth string) { fmt.Println(fourth) }(text)
	go func(fifth any) { fmt.Println(fifth) }(n)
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

	mainCS := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "nested", "main.cs")), "\r\n", "\n")

	// between is what stands between open and close, in the one place open stands.
	between := func(open, close string) string {
		t.Helper()

		_, rest, found := strings.Cut(mainCS, open)

		if !found || strings.Contains(rest, open) {
			t.Errorf("%s does not stand in exactly one place", open)
			return ""
		}

		value, _, found := strings.Cut(rest, close)

		if !found {
			t.Errorf("no %s after %s", close, open)
		}

		return value
	}

	for _, key := range []string{"int", "float", "const", "string", "pointer"} {
		nested, single := between(`config["s"].Set("`+key+`", `, ");\n"), between(`one["`+key+`"] = `, ";\n")

		if nested != single || nested == "" {
			t.Errorf("%s: the nested store writes %q, the single-index store %q", key, nested, single)
		}
	}

	// The key converts as the key between brackets does: `m["k"][2] = v` under an any key stored a C# int as the key, which
	// a later `m["k"][2]` did not find.
	for _, value := range []string{"11", "12", "13"} {
		before, _, _ := strings.Cut(mainCS, ", "+value+");\n")
		nested := before[strings.LastIndex(before, `keyed["k"].Set(`)+len(`keyed["k"].Set(`):]

		before, _, _ = strings.Cut(mainCS, "] = "+value+";\n")
		single := before[strings.LastIndex(before, "plain[")+len("plain["):]

		if nested != single || nested == "" {
			t.Errorf("the key of %s: the nested store writes %q, the single-index store %q", value, nested, single)
		}
	}

	if nested, single := between(`failures["x"].Set(1, `, ");\n"), between("last[1] = ", ";\n"); nested != single {
		t.Errorf("a pointer into an error: the nested store writes %q, the single-index store %q", nested, single)
	}

	if nested, single := between(`narrow["x"].Set(1, `, ");\n"), between("flat[1] = ", ";\n"); nested != single {
		t.Errorf("a narrow sum: the nested store writes %q, the single-index store %q", nested, single)
	}

	for _, arm := range []struct {
		name, open, want string
	}{
		{"a string started into an any", "fmt.Println(first);\n    }, ", "(any)text"},
		{"a constant string started into an any", "fmt.Println(second);\n    }, ", `(any)((@string)"constant")`},
		{"control: a second parameter", "fmt.Println(third);\n    }, ", "text, (nint)1"},
		{"control: a string parameter", "fmt.Println(fourth);\n    }, ", "text"},
		{"control: a value that is not a string", "fmt.Println(fifth);\n    }, ", "n"},
	} {
		if got := between(arm.open, ");\n"); got != arm.want {
			t.Errorf("%s: %q, want %q", arm.name, got, arm.want)
		}
	}

	if t.Failed() {
		t.Log(mainCS)
	}
}
