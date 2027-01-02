// variableAtNumber_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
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

// The variable that `(*T)(unsafe.Pointer(n))` points to, n a uintptr, is `@unsafe.Pointer.At<T>(n)` however it is used, and
// each control keeps the conversion: the pointer itself, a pointer that carries its source, and a T with a rule of its own.
func TestTheVariableAtANumberIsAReference(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/atnumber\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"unsafe"
)

type point struct{ X, Y int32 }

func (p point) sum() int32 {
	return p.X + p.Y
}


func (p *point) move() {
	p.X++
}


type entry struct {
	At   point
	Next uintptr
}

type named struct {
	Name string
	N    int32
}

type empty struct{}

type hollow struct {
	_ empty
	N int32
}

type address uintptr

func read(n uintptr) int32 {
	return *(*int32)(unsafe.Pointer(n))
}

func write(n uintptr, v int32) {
	*(*int32)(unsafe.Pointer(n + 4)) = v
}

func add(n uintptr) {
	*(*int32)(unsafe.Pointer(n))++
}

func whole(n uintptr) point {
	return *(*point)(unsafe.Pointer(n))
}

func field(n uintptr) int32 {
	return (*entry)(unsafe.Pointer(n)).At.X
}

func stored(n uintptr) {
	(*(*entry)(unsafe.Pointer(n))).At.Y = 1
}

func chain(n uintptr) int32 {
	return (*point)(unsafe.Pointer((*entry)(unsafe.Pointer(n)).Next)).Y
}

func value(n uintptr) int32 {
	return (*point)(unsafe.Pointer(n)).sum()
}

func pointer(n uintptr) *int32 {
	return (*int32)(unsafe.Pointer(n))
}

func method(n uintptr) {
	(*point)(unsafe.Pointer(n)).move()
}

func inner(n uintptr) *int32 {
	return &(*point)(unsafe.Pointer(n)).Y
}

func carried(p unsafe.Pointer) int32 {
	return *(*int32)(p)
}

func moved(p unsafe.Pointer) int32 {
	return *(*int32)(unsafe.Pointer(uintptr(p) + 4))
}

func twice(n uintptr) *int32 {
	return *(**int32)(unsafe.Pointer(n))
}

func text(n uintptr) string {
	return (*named)(unsafe.Pointer(n)).Name
}

func beside(n uintptr) int32 {
	return (*hollow)(unsafe.Pointer(n)).N
}

func defined(n address) int32 {
	return *(*int32)(unsafe.Pointer(n))
}


func main() {
	r := entry{}
	n := uintptr(unsafe.Pointer(&r))
	write(n, 1)
	add(n)
	stored(n)
	method(n)
	fmt.Println(read(n), whole(n), field(n), value(n), *pointer(n), *inner(n), carried(unsafe.Pointer(&r)), moved(unsafe.Pointer(&r)))
	fmt.Println(chain != nil, twice != nil, text != nil, beside != nil, defined(address(n)))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "atnumber", "main.cs"))

	for function, want := range map[string]string{
		"read":    "return @unsafe.Pointer.At<int32>(n);",
		"write":   "@unsafe.Pointer.At<int32>(n + 4) = v;",
		"add":     "@unsafe.Pointer.At<int32>(n)++;",
		"whole":   "return @unsafe.Pointer.At<point>(n);",
		"field":   "return @unsafe.Pointer.At<entry>(n).At.X;",
		"stored":  "@unsafe.Pointer.At<entry>(n).At.Y = 1;",
		"chain":   "return @unsafe.Pointer.At<point>(@unsafe.Pointer.At<entry>(n).Next).Y;",
		"defined": "return @unsafe.Pointer.At<int32>((uintptr)n);",
		"value":   "return @unsafe.Pointer.At<point>(n).sum();",
	} {
		if body := emittedFunctionBody(t, mainCs, function); !strings.Contains(body, want) || strings.Contains(body, typedPointerDoor+"<") {
			t.Errorf("%s: want %q and no pointer made, got:\n%s", function, want, body)
		}
	}

	for _, function := range []string{"pointer", "method", "inner", "carried", "moved", "twice", "text", "beside"} {
		if body := emittedFunctionBody(t, mainCs, function); strings.Contains(body, numberDoor+"<") || !strings.Contains(body, typedPointerDoor+"<") {
			t.Errorf("%s: want the conversion to a pointer, got:\n%s", function, body)
		}
	}
}
