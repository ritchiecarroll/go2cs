// headerValueStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A pointer converted from a header the program built is warned about (GO2CS2029) where it goes on to code that may store
// a slice or a string through it: P3's six forms, found on train 39's row 171, where each lost the store with no word, and
// the header's own address going to a function of the package that stores through it, declared, a literal, a method value or
// what a variable was given of these. A variable given another address before the header's is followed to both. A pointer
// that is only read here, or whose header is not seen, is not.
func TestHeaderValuePointerPassedOnIsWarned(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/repro\n\ngo 1.24\n",
		"stores.go": `package repro

import (
	"reflect"
	"unsafe"
)

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

type buffer []byte

func (b *buffer) set(v []byte) { *b = v }

func (h *sliceHeader) store(v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }

func (h *sliceHeader) read() []byte { return *(*[]byte)(unsafe.Pointer(h)) }

func set(p *[]byte, v []byte) { *p = v }

func setString(p *string, v string) { *p = v }

func setRaw(p unsafe.Pointer, v []byte) {
	q := (*[]byte)(p)
	*q = v
}

func setTwice(v []byte, p unsafe.Pointer) { setRaw(p, v) }

func setSelf(p unsafe.Pointer, n int) {
	if n > 0 {
		setSelf(p, n-1)
	}
}

func readRaw(p unsafe.Pointer) []byte { return *(*[]byte)(p) }

func setHeader(h *reflect.SliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }
`,
		"repro.go": `package repro

import (
	"reflect"
	"unsafe"
)

type holder struct{ p *[]byte }

func returned(h *sliceHeader) *[]byte {
	var own sliceHeader
	_ = h
	return (*[]byte)(unsafe.Pointer(&own))
}

func passes(b []byte, ch chan *[]byte, held *holder) any {
	var h sliceHeader
	var s reflect.StringHeader
	set((*[]byte)(unsafe.Pointer(&h)), b)
	setString((*string)(unsafe.Pointer(&s)), "a")
	p := (*[]byte)(unsafe.Pointer(&h))
	set(p, b)
	x := holder{p}
	y := holder{p: p}
	held.p = p
	ch <- p
	var i any = p
	_, _ = x, y
	pp := &p
	**pp = b
	(*buffer)(unsafe.Pointer(&h)).set(b)
	return any(i)
}

func raw(b []byte) {
	var h sliceHeader
	var r reflect.SliceHeader
	setRaw(unsafe.Pointer(&h), b)
	setTwice(b, unsafe.Pointer(&h))
	setHeader(&r, b)
	h.store(b)
	(&h).store(b)
	func() { setRaw(unsafe.Pointer(&h), b) }()
}

var kept *[]byte

func named() (p *[]byte) {
	var h sliceHeader
	p = (*[]byte)(unsafe.Pointer(&h))
	kept = p
	return
}

var setter = setHeader

func values(b []byte, up bool) {
	var h sliceHeader
	var r reflect.SliceHeader
	p := &b
	if up {
		p = (*[]byte)(unsafe.Pointer(&h))
	}
	*p = b
	set(p, b)
	func(h *sliceHeader) { *(*[]byte)(unsafe.Pointer(h)) = b }(&h)
	f := func(h *sliceHeader, v []byte) { *(*[]byte)(unsafe.Pointer(h)) = v }
	f(&h, b)
	setter(&r, b)
	g := h.store
	g(b)
	(*sliceHeader).store(&h, b)
	func(h *sliceHeader) { b = h.read() }(&h)
	k := (*buffer)(unsafe.Pointer(&h)).set
	k(b)
}

func silent(b []byte, h *sliceHeader, up unsafe.Pointer) []byte {
	var own sliceHeader
	set(&b, b)
	set((*[]byte)(up), b)
	setRaw(unsafe.Pointer(&b), b)
	setRaw(up, b)
	setSelf(unsafe.Pointer(&own), 1)
	h.store(b)
	b = append(own.read(), readRaw(unsafe.Pointer(&own))...)
	p := (*[]byte)(unsafe.Pointer(&own))
	(*p)[0] = 1
	return append(b, *p...)
}
`,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, t.TempDir())
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	var got []string

	for _, warning := range regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2029: a store (?:to|through) ([^\n]*?) does not reach the header it points to, ([^\n]*?):`).FindAllStringSubmatch(stderr.String(), -1) {
		got = append(got, strings.Join(warning[1:], " "))
	}

	want := []string{
		"13 (*[]byte)(unsafe.Pointer(&own)) own",
		"19 (*[]byte)(unsafe.Pointer(&h)) h",
		"20 (*string)(unsafe.Pointer(&s)) s",
		"22 p h", "23 p h", "24 p h", "25 p h", "26 p h", "27 p h", "29 p h",
		"31 (*buffer)(unsafe.Pointer(&h)) h",
		"38 unsafe.Pointer(&h) h",
		"39 unsafe.Pointer(&h) h",
		"40 &r r",
		"41 &h h",
		"42 (&h) h",
		"43 unsafe.Pointer(&h) h",
		"50 (*[]byte)(unsafe.Pointer(&h)) h",
		"51 p h",
		"64 *p h",
		"65 p h",
		"66 &h h",
		"68 &h h",
		"69 &r r",
		"70 &h h",
		"72 &h h",
		"74 (*buffer)(unsafe.Pointer(&h)) h",
	}

	slices.Sort(got)

	if !slices.Equal(got, want) || strings.Count(stderr.String(), diagnosticHeaderStoreLost) != len(want) {
		t.Errorf("warnings\n got %q\nwant %q\n%s", got, want, stderr.String())
	}
}

// An interface stored into a header the program built is written to the header by golib's InterfaceSlot, alone and in a
// tuple, whatever the type word's type; one stored through a pointer that goes on is warned about (GO2CS2029). A struct that
// is not an interface's header, and the standard library's own headers, keep their emission.
func TestInterfaceStoredIntoAHeaderIsWritten(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/repro\n\ngo 1.24\n",
		"repro.go": `package repro

import "unsafe"

type rtype struct{ size uintptr }

type typed struct {
	typ *rtype
	ptr unsafe.Pointer
}

type words struct{ typ, ptr unsafe.Pointer }

type other struct {
	n   int
	ptr unsafe.Pointer
}

func direct(v any) (h typed, w words, o other) {
	*(*any)(unsafe.Pointer(&h)) = v
	*(*any)(unsafe.Pointer(&h)), *(*any)(unsafe.Pointer(&w)) = v, v
	*(*any)(unsafe.Pointer(&o)) = v
	return
}

func read(h typed) any {
	p := (*any)(unsafe.Pointer(&h))
	return *p
}

func set(p *any, v any) { *p = v }

func kept(h typed, v any) *any {
	p := (*any)(unsafe.Pointer(&h))
	*p = v
	set(p, v)
	return p
}

func filled(v any) (h typed) {
	e := (*typed)(unsafe.Pointer(&v))
	e.typ = h.typ
	return *e
}
`,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	output := t.TempDir()

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, output)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	var got []string

	for _, warning := range regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2029: a store (?:to|through) ([^\n]*?) does not reach the header it points to, ([^\n]*?):`).FindAllStringSubmatch(stderr.String(), -1) {
		got = append(got, strings.Join(warning[1:], " "))
	}

	if want := []string{"35 *p h", "36 p h", "37 p h"}; !slices.Equal(got, want) {
		t.Errorf("warnings\n got %q\nwant %q\n%s", got, want, stderr.String())
	}

	emission := readGenerated(t, filepath.Join(output, "repro.cs"))

	for text, count := range map[string]int{
		"HeaderStore.Into(\u13d1h.Reinterpret<typed, any>()).Value": 2,
		"HeaderStore.Into(\u13d1w.Reinterpret<words, any>()).Value": 1,
		"HeaderStore.Into(":   3,
		"HeaderStore.Commit(": 1,
	} {
		if got := strings.Count(emission, text); got != count {
			t.Errorf("%s: %d times, want %d\n%s", text, got, count, emission)
		}
	}
}
