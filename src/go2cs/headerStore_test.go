// headerStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the converter half of a store through a slice's or string's header (headerStore.go): each such store is
// emitted through golib's committing HeaderStore or through the generated field property, whatever pointer it goes
// through, and a store that is not one keeps its emission. The runtime half is the HeaderStoreCommits behavioral row.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSliceAndStringHeaderStoresCommit(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertHeaderStoreFixture(t, `package main

import (
	"reflect"
	"unsafe"
)

type sliceHeader struct {
	Data     unsafe.Pointer
	Len, Cap int
}

// Not a header: the pointer second, a typed pointer, and a word too many.
type reversed struct {
	Len  int
	Data unsafe.Pointer
}
type typed struct {
	Data     *byte
	Len, Cap int
}
type four struct {
	Data       unsafe.Pointer
	Len, Cap, N int
}

func castWhole(p unsafe.Pointer, o sliceHeader)  { *(*sliceHeader)(p) = o }
func castCopy(p, q unsafe.Pointer)               { *(*sliceHeader)(p) = *(*sliceHeader)(q) }
func paramWhole(h *sliceHeader, o sliceHeader)   { *h = o }
func paramField(h *sliceHeader)                  { h.Len = 1 }
func paramStep(h *sliceHeader)                   { h.Len++ }
func paramStar(h *sliceHeader)                   { (*h).Len = 1 }
func (h *sliceHeader) recvField()                { h.Len = 1 }
func paramSwap(a, b *sliceHeader)                { *a, *b = *b, *a }
func numberField(b *[]byte)                      { (*reflect.SliceHeader)(unsafe.Pointer(b)).Len = 1 }
func paramRead(h *sliceHeader) int               { return h.Len }

func controls(r *reversed, ty *typed, f *four, v sliceHeader) int {
	*r = reversed{}
	r.Len = 1
	*ty = typed{}
	ty.Len = 1
	*f = four{}
	f.Len = 1
	v.Len = 1
	return v.Len
}

func main() {
	var b, c []byte
	h := (*sliceHeader)(unsafe.Pointer(&b))
	castWhole(unsafe.Pointer(&c), *h)
	castCopy(unsafe.Pointer(&c), unsafe.Pointer(&b))
	paramWhole(h, *h)
	paramField(h)
	paramStep(h)
	paramStar(h)
	h.recvField()
	paramSwap(h, h)
	numberField(&b)
	println(paramRead(h), controls(&reversed{}, &typed{}, &four{}, *h))
}
`)

	const store, copyStore = headerStoreClass + ".Store(", headerStoreClass + ".Copy("

	// A store lost its commit when it went through the box's value (`.Value`) or through the parameter's `ref` alias.
	for name, want := range map[string]string{
		"castWhole":   store,
		"castCopy":    copyStore,
		"paramWhole":  store + "h, o)",
		"paramField":  "h.Len = 1",
		"paramStep":   "h.Len++",
		"paramStar":   "h.Len = 1",
		"recvField":   "h.Len = 1",
		"numberField": "SliceHeader>().Len = 1",
	} {
		body := funcBody(t, mainCs, " "+name+"(")

		if !strings.Contains(body, want) || strings.Contains(body, ".Value.Len") || strings.Contains(body, "DerefOrNull") {
			t.Errorf("%s does not store through the committing form %q:\n%s", name, want, body)
		}
	}

	if body := funcBody(t, mainCs, " paramSwap("); strings.Count(body, store) != 2 {
		t.Errorf("each header of a parallel assignment is stored by %s:\n%s", store, body)
	}

	// A parameter the body only reads keeps the `ref` form.
	if body := funcBody(t, mainCs, " paramRead("); !strings.Contains(body, "ref sliceHeader h") {
		t.Errorf("a header parameter that is only read lost its ref form:\n%s", body)
	}

	if body := funcBody(t, mainCs, " controls("); strings.Contains(body, headerStoreClass) || strings.Contains(body, "heap(") {
		t.Errorf("a struct that is not a slice or string header took the committing store:\n%s", body)
	}
}

func convertHeaderStoreFixture(t *testing.T, source string) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/headerstore\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "headerstore", "main.cs"))
}
