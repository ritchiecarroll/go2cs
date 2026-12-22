// aliasedForeignErrorField_test.go - Gbtc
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

// aliasedForeignErrorFieldModule declares another package's error type under its own name, as a fork of a standard
// library package does (sigs.k8s.io/json, k8s.io/utils' forked net). A pointer to the alias's composite literal in an
// `error` field was written bare, `Ꮡ(new ParseError(…))`, where the field's type wants the original type's error
// adapter (CS1503): the field-cast pass read the pointee as the alias, not the named type it stands for.
const aliasedForeignErrorFieldModule = `package main

import (
	"fmt"
	"net"
)

type ParseError = net.ParseError

type IP = net.IP

type named struct {
	in  string
	err error
}

func main() {
	elided := []struct {
		in  string
		err error
	}{
		{"a", &ParseError{Type: "IP address", Text: "a"}},
	}
	ptrs := []*struct{ err error }{{&ParseError{Type: "CIDR", Text: "d"}}}
	typed := named{"e", &ParseError{Type: "MAC", Text: "e"}}
	control := named{"f", &net.ParseError{Type: "MAC", Text: "f"}}
	addrs := []struct{ s fmt.Stringer }{{IP{127, 0, 0, 1}}}
	fmt.Println(elided[0].err, ptrs[0].err, typed.err, control.err, addrs[0].s)
}
`

func TestAliasedForeignErrorFieldTakesTheOriginalsAdapter(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/aliaserr\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), aliasedForeignErrorFieldModule)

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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "aliaserr", "main.cs"))

	for _, want := range []string{
		`new("a", new net_ParseErrorжerror(Ꮡ(new ParseError(Type: "IP address", Text: "a"))))`,
		`Ꮡ(new main_ptrs(new net_ParseErrorжerror(Ꮡ(new ParseError(Type: "CIDR", Text: "d")))))`,
		`new named("e", new net_ParseErrorжerror(Ꮡ(new ParseError(Type: "MAC", Text: "e"))))`,
		// The control: the original type's own name took the adapter before the cure too.
		`new named("f", new net_ParseErrorжerror(Ꮡ(new net.ParseError(Type: "MAC", Text: "f"))))`,
		// A value of an alias of a named non-struct type takes the original's value adapter: the element read, not
		// the pointee read.
		`new(new net_IPᴠStringer(new IP(new byte[]{127, 0, 0, 1}.slice())))`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("main.cs: want %q:\n%s", want, mainCs)
		}
	}
}
