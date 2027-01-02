// inlineArrayShapes_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"testing"
)

// The address of an array that another package's struct holds inline, in every shape that G's review of J684 tried
// (2027-01-02): through an alias, a defined type and an embedded struct, out of a struct in a struct, in an array, in a generic
// struct, behind a map's pointer and in a package variable, and handed to a function, a generic one, a method, an interface's
// method, a variadic, a func value, a func literal and a go statement.

const inlineShapesLib = `package lib

import "unsafe"

type IP4 [4]byte

func (p *IP4) Set(b byte) { p[0] = b }
func (p IP4) Sum() (n int) { for _, b := range p { n += int(b) }; return }

type Addr struct {
	Port uint16
	IP   [4]byte
	Name IP4
	Rows [2][3]int32
}

type Alias = Addr

func View(p unsafe.Pointer) *Addr { return (*Addr)(p) }
`

const inlineShapesMain = `package main

import (
	"fmt"

	"example.com/app/lib"
)

type A = lib.Addr
type quad [4]byte
type mine lib.Addr
type embeds struct { lib.Addr; N int }
type embedsPtr struct { *lib.Addr; N int }
type holds struct { N int; In embeds; List [2]lib.Addr }
type box[T any] struct { V T }

func fill(a *[4]byte, v byte) { a[3] = v; a[0]++ }
func fillQuad(a *quad, v byte) { a[2] = v }
func fillName(a *lib.IP4, v byte) { a[1] = v }
func put[T any](p *T, v T) { *p = v }
func two(a, b *[4]byte) { a[0], b[1] = 31, 32 }
func get(a *[4]byte) *[4]byte { a[2]++; return a }
func many(ps ...*[4]byte) { for i, p := range ps { p[0] = byte(i + 50) } }
func whole(a *lib.Addr) { fill(&a.IP, 21); a.Name.Set(22); fillName(&a.Name, 23); fillQuad((*quad)(&a.IP), 24) }

type filler interface{ do(a *[4]byte) }
type impl struct{ v byte }

func (i impl) do(a *[4]byte) { a[1] = i.v }

var global embeds

func main() {
	var al A
	fill(&al.IP, 1)
	fmt.Println("alias", al.IP)
	var m mine
	fill(&m.IP, 2)
	m2 := m
	fill(&m2.IP, 3)
	fmt.Println("defined", m.IP, m2.IP)
	var e embeds
	fill(&e.IP, 4)
	e.Name.Set(9)
	fill(&e.Addr.IP, 5)
	e2 := e
	fill(&e2.IP, 6)
	fmt.Println("embedded", e.IP, e.Name, e2.IP, e.Name.Sum())
	p := embedsPtr{&e.Addr, 1}
	fill(&p.IP, 7)
	fmt.Println("embedded pointer", e.IP, p.IP)
	var h holds
	fill(&h.In.IP, 8)
	fill(&h.List[1].IP, 9)
	h2 := h
	fill(&h2.In.Addr.IP, 10)
	fill(&h2.List[1].IP, 11)
	fmt.Println("held", h.In.IP, h.List[1].IP, h2.In.IP, h2.List[1].IP, h == h2)
	fill(&global.IP, 12)
	fmt.Println("global", global.IP)
	whole(&al)
	fmt.Println("whole", al.IP, al.Name)
	fillQuad((*quad)(&al.IP), 13)
	fmt.Println("converted", al.IP)
	cq := (*quad)(&al.IP)
	cq[1] = 77
	fillQuad((*quad)(&e.Addr.IP), 78)
	fillQuad((*quad)((&al.IP)), 79)
	fmt.Println("converted", al.IP, e.IP, *cq, [4]byte(quad(al.IP)))
	put(&al.IP, [4]byte{9, 9, 9, 9})
	put(&al.Name, lib.IP4{8, 8})
	fmt.Println("generic", al.IP, al.Name)
	two(&al.IP, &al.IP)
	fmt.Println("two", al.IP)
	fmt.Println("result", get(get(&al.IP))[2], al.IP)
	many(&al.IP, &e.IP)
	fmt.Println("variadic", al.IP, e.IP)
	f := fill
	f(&al.IP, 14)
	func(q *[4]byte) { q[1] = 15 }(&al.IP)
	var fi filler = impl{16}
	fi.do(&al.IP)
	impl{17}.do(&e.IP)
	fmt.Println("calls", al.IP, e.IP)
	q := &al.IP
	fill(q, 18)
	fill(&al.IP, 19)
	fmt.Println("kept", *q, al.IP, q == &al.IP)
	b := box[lib.Addr]{al}
	fill(&b.V.IP, 20)
	fmt.Println("generic struct", b.V.IP, al.IP)
	mp := map[string]*lib.Addr{"a": &al}
	fill(&mp["a"].IP, 25)
	fmt.Println("map", al.IP)
	done := make(chan bool)
	go func(a *[4]byte) { a[2] = 26; done <- true }(&al.IP)
	<-done
	for i := range &al.IP { al.IP[i]++ }
	fmt.Println("go", al.IP, al == e.Addr)
	var la lib.Alias = al
	fill(&la.IP, 27)
	c := la.IP
	fill(&c, 28)
	fmt.Println("copy", la.IP, c, al.IP)
}
`

func TestShapesOfAnInlineArraysAddressReadAsGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	files := map[string]string{"lib/lib.go": inlineShapesLib, "main.go": inlineShapesMain}
	want := goRunInlineModule(t, "app", files)
	out := convertInlineModuleWith(t, "app", files, "")

	if built, err := buildConvertedInlineModule(t, dotnet, out); err != nil {
		t.Fatalf("the converted module does not build: %v\n%s\n%s", err, built, readGenerated(t, filepath.Join(out, "main.cs")))
	}

	if got := runConvertedInlineModule(t, dotnet, out); got != want || want == "" {
		t.Fatalf("go2cs differs from go:\n   go: %s\ngo2cs: %s", want, got)
	}
}
