// chanTypeParamGapsPin_test.go - Gbtc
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

// TestChanTypeParamSelectAndConversionPinned pins what the converter writes today for a `select` over a type parameter
// with a channel core (`[C ~chan E]`) and for its conversion to the plain channel type. Neither compiles (CS1061 and
// CS0411 at the select's operations, CS0030 at the conversion), and docs/KnownIssues.md discloses both: a select needs
// its operands on IChannel<E>, which declares the typed send and receive and none of the select forms, and C# has no
// conversion from a type parameter to channel<E>. The pin exists so a change to this emission, the fix included,
// fails here and points at the entry, which must then be updated or retired. The send, receive and nil comparison
// beside them are the parts that convert and run (ApproxChanConstraint).
func TestChanTypeParamSelectAndConversionPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/chanparam\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type IntCh chan int

func pick[C ~chan E, E any](in, out C, v E) (E, bool) {
	select {
	case out <- v:
		return v, true
	case x, ok := <-in:
		return x, ok
	}
}

func plain[C ~chan E, E any](c C) chan E { return (chan E)(c) }

func send[C ~chan E, E any](c C, v E) { c <- v }

func main() {
	in, out := make(IntCh, 1), make(IntCh, 1)
	send(in, 1)
	fmt.Println(pick(in, out, 3))
	fmt.Println(len(plain(in)))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "chanparam")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	const entry = "docs/KnownIssues.md#a-select-or-a-conversion-to-a-plain-channel-on-a-channel-type-parameter-does-not-compile"

	for _, arm := range []struct {
		name, want string
	}{
		{"the select's send operand is the operator member IChannel<E> does not declare", "@out.ᐸꟷ(v.ΔCopy(), ꓸꓸꓸ)"},
		{"the select's receive operand binds only channel<T>", "ᐸꟷ(inᴛ1, ꓸꓸꓸ)"},
		{"the conversion to the plain channel type is a cast", "{ return (channel<E>)(c); }"},
		{"the send beside them converts", "c.Send(v.ΔCopy());"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("this emission is disclosed at %s; if it changed, update or retire that entry with this test\nmain.cs:\n%s",
			entry, main)
	}
}
