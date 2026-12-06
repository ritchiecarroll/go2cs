// byteSeqTypeParamConversion_test.go - Gbtc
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
	"regexp"
	"runtime"
	"testing"
)

// charmbracelet/x/ansi's FirstGraphemeCluster[T string | []byte] (C2's root list, under lipgloss and bubbletea):
// `return T(cluster)` from a string and from a []byte. A conversion to a type parameter cannot be a C# cast (CS0030);
// an integer target already took golib's ConvertToType<T> and a ~string target StringToType<T>, while the
// string-or-bytes union fell through to the cast. It now takes golib's ByteSeqToType<T>, its argument passed as
// @string or slice<byte>: a defined string or []byte argument as its underlying, and a constant as @string,
// so the overload is never ambiguous.
//
// Control: a ~string target keeps StringToType<T>.

func TestAConversionToAStringOrBytesTypeParameterTakesByteSeqToType(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/bsq\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Label string

type Raw []byte

func fromString[T string | []byte](s string) T { return T(s) }

func fromBytes[T ~string | ~[]byte](b []byte) T { return T(b) }

func constant[T string | []byte]() T { return T("k") }

func fromLabel[T string | []byte](l Label) T { return T(l) }

func fromRaw[T string | []byte](r Raw) T { return T(r) }

func onlyString[T ~string](s string) T { return T(s) }

func main() {
	fmt.Println(fromString[string]("a"), string(fromBytes[[]byte]([]byte("b"))), constant[string](),
		fromLabel[string]("c"), fromRaw[string](Raw("d")), onlyString[Label]("e"))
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

	mainCS := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "bsq", "main.cs"))

	for _, arm := range []struct {
		name, want string
	}{
		{"a string argument", `return builtin.ByteSeqToType<T>(s);`},
		{"a []byte argument, through a tilde union", `return builtin.ByteSeqToType<T>(b);`},
		{"a constant passes as @string, never as a span both overloads accept", `return builtin.ByteSeqToType<T>((@string)("k"u8));`},
		{"a defined string argument passes as its underlying", `return builtin.ByteSeqToType<T>((@string)(l));`},
		{"a defined []byte argument passes as its underlying", `return builtin.ByteSeqToType<T>((slice<byte>)(r));`},
		{"control: a ~string target keeps StringToType", `return builtin.StringToType<T>(s);`},
	} {
		if !regexp.MustCompile(regexp.QuoteMeta(arm.want)).MatchString(mainCS) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}
}
