// foreignCarrierOpenCast_test.go - Gbtc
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
	"strings"
	"testing"
)

// TestForeignCarrierOpenCastNamesClosedAdapter pins a known issue (docs/KnownIssues.md, "Another package's generic
// type converted to its generic interface inside a generic function does not build"). An importer's generic function
// converts another package's witness carrier, instantiated at the function's own type parameter, to that package's
// generic interface. No record names the open pair, so the cast names the CLOSED adapter the importer's closed casts
// use, with no type arguments, and C# rejects the argument (CS1503). The control: the closed cast in the same package
// keeps its record, witness argument included. A cure for the open cast (an open record of the foreign pair and an
// adapter the generator mints in the importer) turns the first assertion red and retires the entry.
func TestForeignCarrierOpenCastNamesClosedAdapter(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/opencast\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "cache", "cache.go"), `package cache

type Object interface{ GetName() string }

type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return i.Obj.GetName() }

type Handler[T Object] interface {
	OnAdd(obj T)
	Wrap(obj T) Item[T]
}

type HandlerFuncs[T Object] struct{ AddFunc func(obj T) }

func (r HandlerFuncs[T]) OnAdd(obj T)        { r.AddFunc(obj) }
func (r HandlerFuncs[T]) Wrap(obj T) Item[T] { return Item[T]{Obj: obj} }

type Informer[T Object] struct{ handlers []Handler[T] }

func (s *Informer[T]) Add(handler Handler[T]) { s.handlers = append(s.handlers, handler) }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/opencast/cache"

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

func register[T cache.Object](inf *cache.Informer[T]) {
	inf.Add(cache.HandlerFuncs[T]{AddFunc: func(obj T) { println(obj.GetName()) }})
}

func main() {
	inf := &cache.Informer[*pod]{}
	inf.Add(cache.HandlerFuncs[*pod]{AddFunc: func(obj *pod) { println(obj.GetName()) }})
	register(inf)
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "opencast")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	// The open cast inside register: the closed adapter's name, then the carrier at the function's own parameters.
	openCast := regexp.MustCompile(`new cache_HandlerFuncsᴠHandler\(new cache\.HandlerFuncs<T, TΔObject>\(`)

	if !openCast.MatchString(mainCS) {
		t.Errorf("main.cs no longer names the closed adapter at the open cast; if the cast now converts, retire the "+
			"Known issue and this pin\n%s", mainCS)
	}

	if strings.Contains(info, "typeof(go.example.com.opencast.cache_package.HandlerFuncs<,>)") || strings.Contains(info, "typeof(cache.HandlerFuncs<,>)") {
		t.Errorf("package_info.cs now records the open foreign pair; retire the Known issue and this pin")
	}

	// The control: the closed cast's record names the carrier's witness argument (the L4d cure).
	if want := "HandlerFuncs<ж<pod>, go.example.com.opencast.cache_package.ObjectΔshapeDyn<ж<pod>>>"; !strings.Contains(info, want) {
		t.Errorf("package_info.cs is missing the closed record's witness argument %s\n%s", want, info)
	}
}
