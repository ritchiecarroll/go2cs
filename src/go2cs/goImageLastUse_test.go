// goImageLastUse_test.go - Gbtc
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

// A byte view of a struct that holds a Go pointer, kept in a variable, is the struct's Go-layout image where nothing
// names the struct after the view (goImageLastUse). Each function below is one shape; its name begins with `image`
// where the image is right, and with `keep` where a later or a hidden use could tell the image from the struct.
const goImageLastUseSource = `package main

import (
	"fmt"
	"unsafe"
)

type filter struct {
	Code uint16
	K    uint32
}

type prog struct {
	Len    uint16
	Pad    [6]byte
	Filter *filter
}

type wrap struct {
	p prog
	n int
}

type plain struct{ A, B uint32 }

const size = unsafe.Sizeof(prog{})

func (p *prog) grow()     { p.Len++ }
func (p prog) len() uint16 { return p.Len }

func use(b []byte) int { return len(b) }

// golang.org/x/net's setAttachFilter.
func imageLiteral(f []filter) int {
	p := prog{Len: uint16(len(f)), Filter: &f[0]}
	b := (*[size]byte)(unsafe.Pointer(&p))[:size]
	return use(b)
}

func imageSizeofItself(f *filter) int {
	p := prog{Len: 1, Filter: f}
	return use((*[size]byte)(unsafe.Pointer(&p))[:unsafe.Sizeof(p)])
}

func imageFieldWrites(f *filter) int {
	var p prog
	p.Len = 1
	p.Pad[2] = 7
	p.Filter = f
	p.Filter.K = 9
	fmt.Println(p.Len, p.Pad, len(p.Pad))
	return use((*[size]byte)(unsafe.Pointer(&p))[:])
}

func imageParam(p prog) []byte {
	return (*[size]byte)(unsafe.Pointer(&p))[2:8]
}

func imageInLoopBody(f []filter) (n int) {
	for i := range f {
		p := prog{Len: 1, Filter: &f[i]}
		n += use((*[size]byte)(unsafe.Pointer(&p))[:])
	}
	return n
}

func imageInLiteral(f *filter) func() int {
	return func() int {
		p := prog{Filter: f}
		return use((*[size]byte)(unsafe.Pointer(&p))[:])
	}
}

func keepReadLater(f *filter) uint16 {
	p := prog{Filter: f}
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0] = 5
	return p.Len
}

func keepLoopOutside(f *filter) (n int) {
	p := prog{Filter: f}
	for i := 0; i < 2; i++ {
		b := (*[size]byte)(unsafe.Pointer(&p))[:]
		b[0]++
		n += int(b[0])
	}
	return n
}

func keepLoopClause(f *filter) (n int) {
	for p := (prog{Filter: f}); n < 3; {
		b := (*[size]byte)(unsafe.Pointer(&p))[:]
		b[0]++
		n = int(b[0])
	}
	return n
}

func keepFieldAddress(f *filter) uint16 {
	p := prog{Filter: f}
	n := &p.Len
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0] = 5
	return *n
}

func keepPointerFieldAddress(f *filter) bool {
	p := prog{Filter: f}
	q := &p.Filter
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[8] = 0
	return *q == f
}

func keepArraySlice(f *filter) byte {
	p := prog{Filter: f}
	pad := p.Pad[:]
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[2] = 5
	return pad[0]
}

func keepAddress(f *filter) uint16 {
	p := prog{Filter: f}
	q := &p
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0] = 5
	return q.Len
}

func keepPointerMethod(f *filter) int {
	p := prog{Filter: f}
	p.grow()
	return use((*[size]byte)(unsafe.Pointer(&p))[:])
}

func keepCaptured(f *filter) uint16 {
	p := prog{Filter: f}
	read := func() uint16 { return p.Len }
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0] = 5
	return read()
}

func keepLiteralOutside(f *filter) func() byte {
	p := prog{Filter: f}
	return func() byte {
		b := (*[size]byte)(unsafe.Pointer(&p))[:]
		b[0]++
		return b[0]
	}
}

func keepResult(f *filter) (p prog) {
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0] = 5
	return
}

func keepGoto(f *filter) (n int) {
	i := 0
	p := prog{Filter: f}
again:
	b := (*[size]byte)(unsafe.Pointer(&p))[:]
	b[0]++
	n = int(b[0])
	if i++; i < 3 {
		goto again
	}
	return n
}

func keepThroughPointer(p *prog) int {
	return use((*[size]byte)(unsafe.Pointer(p))[:])
}

func keepField(w wrap) int {
	return use((*[size]byte)(unsafe.Pointer(&w.p))[:])
}

func keepShort(f *filter) int {
	p := prog{Filter: f}
	return use((*[8]byte)(unsafe.Pointer(&p))[:])
}

func keepPlain() uint32 {
	p := plain{A: 1}
	return uint32(use((*[8]byte)(unsafe.Pointer(&p))[:]))
}

func main() {
	f := []filter{{1, 2}}
	fmt.Println(imageLiteral(f), imageFieldWrites(&f[0]), len(imageParam(prog{})), imageInLoopBody(f), imageInLiteral(&f[0])())
	fmt.Println(prog{}.len())
	_, _, _, _, _ = keepReadLater, keepLoopOutside, keepLoopClause, keepFieldAddress, keepPointerFieldAddress
	_, _, _, _, _ = keepArraySlice, keepAddress, keepPointerMethod, keepCaptured, keepLiteralOutside
	_, _, _, _, _, _ = keepResult, keepGoto, keepThroughPointer, keepField, keepShort, keepPlain
}
`

func TestGoImageBytesIsTheLastUse(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lastuse\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), goImageLastUseSource)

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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lastuse", "main.cs"))
	shapes := 0

	for _, line := range strings.Split(goImageLastUseSource, "\n") {
		name, found := strings.CutPrefix(line, "func ")

		if !found {
			continue
		}

		name, _, _ = strings.Cut(name, "(")
		image := strings.HasPrefix(name, "image")

		if !image && !strings.HasPrefix(name, "keep") {
			continue
		}

		shapes++
		body := emittedFunctionBody(t, mainCs, name)

		if got := strings.Contains(body, "@unsafe.GoImageBytes(Ꮡp)"); got != image {
			t.Errorf("%s: GoImageBytes emitted: %t, want %t, got:\n%s", name, got, image, body)
		}
	}

	if shapes != 22 {
		t.Fatalf("read %d shapes of the fixture, want 22", shapes)
	}
}
