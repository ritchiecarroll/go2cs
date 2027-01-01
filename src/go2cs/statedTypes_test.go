// statedTypes_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards where a Go type is stated that its C# type does not say (statedTypes.go), and that no other type is: a program without such a
// type is to pay nothing for it. The answers are compared with Go by the ChannelDirectionInTypes and SliceOfDefinedInterface rows.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestStatedTypeForms(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/stt\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Any interface{}

type Named []<-chan int

func into(v any) {}

func conversions(r <-chan int, rs []<-chan int, cs []chan int, as []Any, ps []any, n Named) {
	into(rs)
	into(cs)
	into(as)
	into(ps)
	into(n)
	into(r)
	var x any = map[string]chan<- int{}
	_ = append([]any{func([]Any) {}}, x, &rs)
	_ = append(as, 5)
}

func arms(v any) int {
	switch x := v.(type) {
	case []chan int:
		return len(x)
	case []<-chan int:
		return len(x)
	case []any:
		return len(x)
	case []Any:
		return len(x)
	case any:
		into(x)
	}
	_ = v.([]chan int)
	_ = v.([]<-chan int)
	return 0
}

func main() {
	conversions(nil, nil, nil, nil, nil, nil)
	println(arms(nil))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "stt", "main.cs"))
	infoCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "stt", "package_info.cs"))

	for _, want := range []string{
		"into(global::go.golib.DeclaredType.Of(rs, typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));",
		"into(cs);",
		"into(global::go.golib.DeclaredType.Of(@as, typeof(slice<Anyᴅ>)));",
		"into(ps);",
		"into(n);",
		"into(r.AsRecvOnly());",
		"typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))",
		"typeof(Action<slice<Anyᴅ>>))",
		"typeof(ж<slice<global::go.golib.RecvChanᴅ<nint>>>))",
		"(Any)((nint)5)",
		"case slice<channel<nint>> x: {",
		".AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<nint>>))._<slice</*<-*/channel<nint>>>(out var x): {",
		"case slice<any> x: {",
		".AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(out var x): {",
		"any x = v;",
		"v._<slice<channel<nint>>>();",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("main.cs lacks %s", want)
		}
	}

	if want := "[GoDescriptorType(Self = typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct Named {}"; !strings.Contains(infoCs, want) {
		t.Errorf("package_info.cs lacks %s", want)
	}

	if t.Failed() {
		t.Log(mainCs)
	}
}
