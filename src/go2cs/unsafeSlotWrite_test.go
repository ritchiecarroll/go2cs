// unsafeSlotWrite_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func writeUnsafeSlotWriteModule(t *testing.T, body string) string {
	t.Helper()

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module example/usw\n\ngo 1.24\n",
		"main.go": "package main\n\nimport (\n\t\"sync/atomic\"\n\t\"unsafe\"\n)\n\nvar _ = atomic.LoadPointer\n\nvar _ unsafe.Pointer\n\n" + body + "\n",
	})

	return dir
}

// TestUnsafeSlotWriteRefusedThroughTheCommandLine: a write the cure does not take is refused by name at the conversion,
// not converted into a write that lands in a box over a copy, and the run exits non-zero.
func TestUnsafeSlotWriteRefusedThroughTheCommandLine(t *testing.T) {
	dir := writeUnsafeSlotWriteModule(t, "type s struct{ p *int }\n\nfunc main() {\n\tvar v s\n\tx := 1\n\t*(*unsafe.Pointer)(unsafe.Pointer(&v)) = unsafe.Pointer(&x)\n}")

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("a store through (*unsafe.Pointer)(unsafe.Pointer(&v)) over a struct would be lost; the conversion must be refused with a non-zero exit\nstderr:\n%s", stderr)
	}

	if !strings.Contains(stderr, "Refusing to convert: package example/usw") {
		t.Errorf("the human-readable refusal line is missing\nstderr:\n%s", stderr)
	}

	requireStderrLine(t, stderr, dir, "main.go", "(17,2): error GO2CS2027: a store through (*unsafe.Pointer)(unsafe.Pointer(&v)) is not converted: "+
		"the converted conversion is a box over a copy of the word &v points at, so the write would be lost. go2cs writes such a slot when it "+
		"holds an unnamed pointer *T, in a single assignment or an atomic StorePointer, SwapPointer or CompareAndSwapPointer, and in a single "+
		"assignment when it holds a uintptr, or a map or a channel stored nil or the word of another variable of its type; write the slot "+
		"through its own type instead (docs/KnownIssues.md#unsafe-pointer-slot-write)")
}

// TestUnsafeSlotWriteSites: each write through the carrying form the cure does not take is refused, and each shape the
// cure writes, every read, and every conversion that is not the carrying form converts.
func TestUnsafeSlotWriteSites(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		refused int
	}{
		// Refused: a slot of a kind no form writes.
		{"store into a struct", `type s struct{ p *int }; func main() { var v s; x := 1; *(*unsafe.Pointer)(unsafe.Pointer(&v)) = unsafe.Pointer(&x) }`, 1},
		{"store into an int64", `func set(x int64, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(&x)) = w }; func main() { set(0, nil) }`, 1},
		{"store into a string", `func set(x string, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(&x)) = w }; func main() { set("", nil) }`, 1},
		{"store into a slice", `func set(x []int, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(&x)) = w }; func main() { set(nil, nil) }`, 1},
		{"StorePointer into a struct", `type s struct{ p *int }; func main() { var v s; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&v)), nil) }`, 1},
		{"CompareAndSwapPointer into a struct", `type s struct{ p *int }; func main() { var v s; atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&v)), nil, nil) }`, 1},

		// Refused: a named pointer type is a C# struct over the box, which neither a store nor the overloads take.
		{"store into a named pointer type", `type P *int; func main() { var q P; x := 1; *(*unsafe.Pointer)(unsafe.Pointer(&q)) = unsafe.Pointer(&x) }`, 1},
		{"StorePointer into a named pointer type", `type P *int; func main() { var q P; x := 1; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&q)), unsafe.Pointer(&x)) }`, 1},
		{"StorePointer into a field of a named pointer type", `type P *int; type n struct{ next P }; func main() { v := &n{}; x := 1; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&v.next)), unsafe.Pointer(P(&x))) }`, 1},
		{"SwapPointer into a named pointer type", `type P *int; func main() { var q P; atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q)), nil) }`, 1},
		{"CompareAndSwapPointer into a named pointer type", `type P *int; func main() { var q P; atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q)), nil, nil) }`, 1},

		// Refused: an atomic write into a word that is no pointer, and a map or a channel stored any other word.
		{"StorePointer into a uintptr", `func main() { var u uintptr; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u)), nil) }`, 1},
		{"StorePointer into a map", `func main() { var m map[string]int; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&m)), nil); _ = m }`, 1},
		{"store of any word into a map", `func set(m map[string]int, w unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(&m)) = w }; func main() { set(nil, nil) }`, 1},
		{"store of another type's word into a chan", `func set(c chan int, d chan string) { *(*unsafe.Pointer)(unsafe.Pointer(&c)) = *(*unsafe.Pointer)(unsafe.Pointer(&d)) }; func main() { set(nil, nil) }`, 1},

		// Refused: a store that is not a single plain assignment, or is below the conversion's first level.
		{"tuple store", `func main() { var ip, jp *int; x := 1; *(*unsafe.Pointer)(unsafe.Pointer(&ip)), jp = unsafe.Pointer(&x), nil; _ = jp }`, 1},
		{"two refused stores", `func main() { var x, y int64; *(*unsafe.Pointer)(unsafe.Pointer(&x)) = nil; *(*unsafe.Pointer)(unsafe.Pointer(&y)) = nil }`, 2},
		{"store of a two-level conversion's first word", `func set(x *int, w *unsafe.Pointer) { *(**unsafe.Pointer)(unsafe.Pointer(&x)) = w }; func main() { set(nil, nil) }`, 1},
		{"read below the first level", `func get(f func()) unsafe.Pointer { return **(**unsafe.Pointer)(unsafe.Pointer(&f)) }; func main() { get(nil) }`, 0},
		{"store below the first level", `func set(f func(), w unsafe.Pointer) { **(**unsafe.Pointer)(unsafe.Pointer(&f)) = w }; func main() { set(nil, nil) }`, 1},

		// Converts: the shapes the cure writes.
		{"plain store through a field", `type n struct{ next *int }; func main() { v := &n{}; x := 1; *(*unsafe.Pointer)(unsafe.Pointer(&v.next)) = unsafe.Pointer(&x) }`, 0},
		{"plain store of nil through a local", `func main() { x := 1; ip := &x; *(*unsafe.Pointer)(unsafe.Pointer(&ip)) = nil }`, 0},
		{"plain store through a parameter", `func set(p **int, v *int) { *(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(v) }; func main() { set(nil, nil) }`, 0},
		{"StorePointer through a parameter", `func set(p **[]byte, v *[]byte) { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v)) }; func main() { set(nil, nil) }`, 0},
		{"SwapPointer through a field", `type n struct{ next *int }; func main() { v := &n{}; x := 1; _ = atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&v.next)), unsafe.Pointer(&x)) }`, 0},
		{"CompareAndSwapPointer from nil through a parameter", `func cas(p **[]byte, v *[]byte) { atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), nil, unsafe.Pointer(v)) }; func main() { cas(nil, nil) }`, 0},

		// Converts: any unsafe.Pointer into an unnamed pointer, by a store and by the atomic functions.
		{"store of an unsafe.Pointer variable", `func main() { var ip *int; var up unsafe.Pointer; *(*unsafe.Pointer)(unsafe.Pointer(&ip)) = up }`, 0},
		{"SwapPointer of another pointer type", `func main() { var ip *int; f := 1.0; atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(&f)) }`, 0},
		{"StorePointer of an unsafe.Pointer through a parameter", `func set(p **int, o unsafe.Pointer) { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), o) }; func main() { set(nil, nil) }`, 0},
		{"CompareAndSwapPointer with an unsafe.Pointer old", `func cas(p **int, o unsafe.Pointer) bool { return atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), o, nil) }; func main() { cas(nil, nil) }`, 0},

		// Converts: a plain store into a uintptr, and of nil or a variable's own word into a map or a channel.
		{"store into a uintptr", `func main() { var u uintptr; *(*unsafe.Pointer)(unsafe.Pointer(&u)) = nil }`, 0},
		{"store of nil into a map", `func set(m map[string]int) { *(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil }; func main() { set(nil) }`, 0},
		{"store of another map's word", `func set(m, o map[string]int) { *(*unsafe.Pointer)(unsafe.Pointer(&m)) = *(*unsafe.Pointer)(unsafe.Pointer(&o)) }; func main() { set(nil, nil) }`, 0},
		{"store of another chan's word", `func set(c, d chan int) { *(*unsafe.Pointer)(unsafe.Pointer(&c)) = *(*unsafe.Pointer)(unsafe.Pointer(&d)) }; func main() { set(nil, nil) }`, 0},

		// Converts: reads, the alias of an unsafe.Pointer slot, and a defined type over unsafe.Pointer.
		{"LoadPointer from a struct", `type s struct{ p *int }; func main() { var v s; _ = atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&v))) }`, 0},
		{"LoadPointer from a named pointer type", `type P *int; func main() { var q P; _ = atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&q))) }`, 0},
		{"LoadPointer through a parameter", `func get(p **int) *int { return (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(p)))) }; func main() { _ = get(nil) }`, 0},
		{"read of a uintptr's word", `func main() { var u uintptr; _ = *(*unsafe.Pointer)(unsafe.Pointer(&u)) }`, 0},
		{"store through an unsafe.Pointer slot", `func main() { var up unsafe.Pointer; *(*unsafe.Pointer)(unsafe.Pointer(&up)) = nil }`, 0},
		{"store into a func variable (funcWordOperations' w4)", `func set(f func(), v unsafe.Pointer) { *(*unsafe.Pointer)(unsafe.Pointer(&f)) = v }; func main() { set(nil, nil) }`, 0},
		{"StorePointer into a defined type over unsafe.Pointer", `type P unsafe.Pointer; func main() { var q P; atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&q)), nil) }`, 0},

		// unsafe.Pointer(nil) is the nil literal, through a parameter as through a local.
		{"plain store of unsafe.Pointer(nil) through a parameter", `func clear(p **int) { *(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(nil) }; func main() { clear(nil) }`, 0},
		{"StorePointer of unsafe.Pointer(nil) through a parameter", `func clear(p **int) { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(nil)) }; func main() { clear(nil) }`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refusal := refuseUnsafeSlotWrites(loadProductionForDir(t, writeUnsafeSlotWriteModule(t, c.body)))

			got := 0

			if refusal != nil {
				got = len(refusal.sites)
			}

			if got != c.refused {
				var texts []string

				if refusal != nil {
					for _, site := range refusal.sites {
						texts = append(texts, site.position.String()+": "+site.text)
					}
				}

				t.Fatalf("refused %d site(s), want %d\n%s", got, c.refused, strings.Join(texts, "\n"))
			}

			if refusal != nil && !strings.Contains(refusal.sites[0].text, "docs/KnownIssues.md#unsafe-pointer-slot-write") {
				t.Errorf("the diagnostic does not point at its known issue: %s", refusal.sites[0].text)
			}
		})
	}
}

const unsafeSlotWriteStatementFixture = `package main

import (
	"sync/atomic"
	"unsafe"
)

type node struct{ next *int }

func deferCAS(v *int) (ip *int) {
	defer atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), nil, unsafe.Pointer(v))
	return nil
}

func deferStoreField(n *node, v *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(v))
}

func goStore(p **int, v *int) {
	go atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v))
}

func forPost(p **int, v *int) {
	for i := 0; i < 1; *(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(v) {
		i++
	}
}

func deferStoreWord(p **int, w unsafe.Pointer) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), w)
}

func storeWord(p **int, w unsafe.Pointer) {
	*(*unsafe.Pointer)(unsafe.Pointer(p)) = w
}

func storeUintptr(p *uintptr, w unsafe.Pointer) (u uintptr) {
	*(*unsafe.Pointer)(unsafe.Pointer(p)) = w
	*(*unsafe.Pointer)(unsafe.Pointer(&u)) = w
	return u
}

func storeMap(m, o map[string]int) map[string]int {
	*(*unsafe.Pointer)(unsafe.Pointer(&m)) = *(*unsafe.Pointer)(unsafe.Pointer(&o))
	return m
}

func storeMapThrough(p, q *map[string]int) {
	*(*unsafe.Pointer)(unsafe.Pointer(p)) = *(*unsafe.Pointer)(unsafe.Pointer(q))
}

func clearChan(c chan int) chan int {
	*(*unsafe.Pointer)(unsafe.Pointer(&c)) = nil
	return c
}

func main() {
	var ip *int
	x := 1
	deferStoreWord(&ip, nil)
	storeWord(&ip, nil)
	var u uintptr
	_ = storeUintptr(&u, nil)
	m := storeMap(nil, nil)
	storeMapThrough(&m, &m)
	_ = clearChan(nil)
	_ = deferCAS(&x)
	deferStoreField(&node{}, &x)
	goStore(&ip, &x)
	forPost(&ip, &x)
}
`

// TestUnsafeSlotWriteStatementForms: a cured write under defer and go takes the statement's temp-parameter form, its
// operands in the eager-argument slots (a nil typed as the slot's pointer), and a for loop's post statement carries a
// cured plain store without the statement's semicolon. Each of these left an argument slot empty or a semicolon in the
// for header (CS0839, CS1003). The plain stores beside them pin one form for each kind of slot.
func TestUnsafeSlotWriteStatementForms(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	cs := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "uswstmt", map[string]string{"main.go": unsafeSlotWriteStatementFixture}), "main.cs"))

	for _, want := range []string{
		"defer((ᴛ1, ᴛ2, ᴛ3) => atomic.CompareAndSwapPointer(ᴛ1, ᴛ2, ᴛ3), Ꮡip, default(ж<nint>), v, ref ᒐ);",
		"defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), n.Ꮡnext, v, ref ᒐ);",
		"goǃ((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), p, v);",
		"for (nint i = 0; i < 1; p.ValueSlot = v) {",
		"defer((ᴛ1, ᴛ2) => atomic.StorePointer(ᴛ1, ᴛ2), p, @unsafe.Pointer.To<nint>(w), ref ᒐ);",
		"p.ValueSlot = @unsafe.Pointer.To<nint>(w);",
		"p.Value = (uintptr)w;",
		"u = (uintptr)w;",
		"m = o;",
		"p.ValueSlot = q.ValueSlot;",
		"c = default;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("the emission lacks %q\n%s", want, cs)
		}
	}
}

// TestUnsafeSlotPointerKept: a conversion the program keeps is a slot over the pointee's own box, and one that is read at
// once keeps the carrying form.
func TestUnsafeSlotPointerKept(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	const slot = "@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox("

	cases := []struct {
		name string
		body string
		kept int
	}{
		{"a variable", `func f(p **int) { w := (*unsafe.Pointer)(unsafe.Pointer(p)); *w = nil }; func main() { f(nil) }`, 1},
		{"a uintptr, in parentheses", `func f(p *uintptr) { w := ((*unsafe.Pointer)(unsafe.Pointer(p))); *w = nil }; func main() { f(nil) }`, 1},
		{"an argument", `func set(w *unsafe.Pointer) { *w = nil }; func main() { var p *int; set((*unsafe.Pointer)(unsafe.Pointer(&p))) }`, 1},
		{"a result", `func f(p **int) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(p)) }; func main() { f(nil) }`, 1},
		{"a package variable", `var p *int; var w = (*unsafe.Pointer)(unsafe.Pointer(&p)); func main() { *w = nil }`, 1},
		{"a dereference", `func f(p **int) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(p)) }; func main() { f(nil) }`, 0},
		{"LoadPointer of a uintptr", `func f(p *uintptr) unsafe.Pointer { return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(p))) }; func main() { f(nil) }`, 0},
		{"a named pointer type", `type P *int; func main() { var p P; w := (*unsafe.Pointer)(unsafe.Pointer(&p)); _ = *w }`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			main := "package main\n\nimport (\n\t\"sync/atomic\"\n\t\"unsafe\"\n)\n\nvar _ = atomic.LoadPointer\n\n" + c.body + "\n"
			emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "uswkept", map[string]string{"main.go": main}), "main.cs"))

			if got := strings.Count(emitted, slot); got != c.kept {
				t.Errorf("%d slot(s) over the pointee's box, want %d\n%s", got, c.kept, emitted)
			}
		})
	}
}
