// pointerWordDeref_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizePointerWordDerefsInLoad: a pointer read out of an unsafe.Pointer or uintptr variable by the variable's
// own address emits what the conversion of the variable emits. The behavioral row PointerWordDeref compares the values
// with Go.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAPointerReadByItsVariablesAddressEmitsAsTheConversion(t *testing.T) {
	const prologue = `package main

import "unsafe"

type rec struct {
	next *rec
	name string
	word unsafe.Pointer
}

type R = rec

type held struct {
	name [4]uint8
	n    int32
}

func up(n uintptr) unsafe.Pointer { return unsafe.Pointer(&n) }

func upPointer(p unsafe.Pointer) unsafe.Pointer { return (unsafe.Pointer(&p)) }

func other(n uintptr) unsafe.Pointer { return unsafe.Pointer(&word) }

func change() int32 { word++; return 1 }

func wide(n int32) int64 { return int64(n) }

func sign(b bool) int { if b { return 1 }; return -1 }

func next(n int32) int64 { word++; return int64(n) }

var word uintptr

func main() {}

`

	// Each pair is the long spelling and the short one.
	pairs := [][2]string{
		{`func f(p unsafe.Pointer) { **(**bool)(unsafe.Pointer(&p)) = true }`, `func f(p unsafe.Pointer) { *(*bool)(p) = true }`},
		{`func f(p unsafe.Pointer) string { return **(**string)(unsafe.Pointer(&p)) }`, `func f(p unsafe.Pointer) string { return *(*string)(p) }`},
		{`func f(p unsafe.Pointer) *R { return *(**R)(unsafe.Pointer(&p)) }`, `func f(p unsafe.Pointer) *R { return (*R)(p) }`},
		{`func f(p, w unsafe.Pointer) { **(**unsafe.Pointer)(unsafe.Pointer(&p)) = w }`, `func f(p, w unsafe.Pointer) { *(*unsafe.Pointer)(p) = w }`},
		{`func f(p unsafe.Pointer) { **(**unsafe.Pointer)(unsafe.Pointer(&p)) = nil }`, `func f(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = nil }`},
		{`func f(r *rec) *rec { return *((**rec))((unsafe.Pointer)(&(r.word))) }`, `func f(r *rec) *rec { return (*rec)(r.word) }`},
		{`func f(u uintptr) *rec { return *(**rec)(unsafe.Pointer(&u)) }`, `func f(u uintptr) *rec { return (*rec)(unsafe.Pointer(u)) }`},
		{`func f(w unsafe.Pointer) int8 { return (**(**[70]int8)(w))[3] }`, `func f(w unsafe.Pointer) int8 { return (*(*[70]int8)(*(*unsafe.Pointer)(w)))[3] }`},
		{`func f(w unsafe.Pointer) *[2]rec { return *(**[2]rec)(w) }`, `func f(w unsafe.Pointer) *[2]rec { return (*[2]rec)(*(*unsafe.Pointer)(w)) }`},
		{`func f(w unsafe.Pointer) uint8 { return (**(**held)(w)).name[1] }`, `func f(w unsafe.Pointer) uint8 { return (*(*held)(*(*unsafe.Pointer)(w))).name[1] }`},
		{`func f(p unsafe.Pointer) { (*(**rec)(unsafe.Pointer(&p))).name = "a" }`, `func f(p unsafe.Pointer) { ((*rec)(p)).name = "a" }`},
		{`func f(bp uintptr) int32 { return **(**int32)(up(bp + 8)) }`, `func f(bp uintptr) int32 { return *(*int32)(unsafe.Pointer(bp + 8)) }`},
		{`func f(bp uintptr) { **(**int32)(up(bp)) += 2 }`, `func f(bp uintptr) { *(*int32)(unsafe.Pointer(bp)) += 2 }`},
		{`func f(bp uintptr) *rec { return *(**rec)((up)(bp)) }`, `func f(bp uintptr) *rec { return (*rec)(unsafe.Pointer(bp)) }`},
		{`func f(bp uintptr) uint8 { return (**(**held)(up(bp))).name[1] }`, `func f(bp uintptr) uint8 { return (*(*held)(unsafe.Pointer(bp))).name[1] }`},
		{`func f(p unsafe.Pointer) string { return **(**string)(upPointer(p)) }`, `func f(p unsafe.Pointer) string { return *(*string)(p) }`},

		// No call changes bp, or none follows the read of word.
		{`func f(bp uintptr) { **(**int32)(up(bp + 8)) = change() }`, `func f(bp uintptr) { *(*int32)(unsafe.Pointer(bp + 8)) = change() }`},
		{`func f(bp uintptr) int32 { return **(**int32)(up(bp)) + **(**int32)(up(bp + 4)) + change() }`,
			`func f(bp uintptr) int32 { return *(*int32)(unsafe.Pointer(bp)) + *(*int32)(unsafe.Pointer(bp + 4)) + change() }`},
		{`func f() { println(**(**int32)(up(word)), **(**int32)(up(word + 4)), len(rec{}.name)) }`,
			`func f() { println(*(*int32)(unsafe.Pointer(word)), *(*int32)(unsafe.Pointer(word + 4)), len(rec{}.name)) }`},
		{`func g() uintptr { return word }; func f() { **(**int32)(up(g() + 4)) = change() }`,
			`func g() uintptr { return word }; func f() { *(*int32)(unsafe.Pointer(g() + 4)) = change() }`},
		{`func f() int64 { return wide(**(**int32)(up(word)))<<8 | wide(**(**int32)(up(word + 4))) }`,
			`func f() int64 { return wide(*(*int32)(unsafe.Pointer(word)))<<8 | wide(*(*int32)(unsafe.Pointer(word + 4))) }`},
		{`func f() int { return sign(**(**int32)(up(word)) != 0) + sign(word == 0) }`,
			`func f() int { return sign(*(*int32)(unsafe.Pointer(word)) != 0) + sign(word == 0) }`},
		{`func f() bool { return **(**int32)(up(word)) > 0 && change() > 0 || change() < 0 }`,
			`func f() bool { return *(*int32)(unsafe.Pointer(word)) > 0 && change() > 0 || change() < 0 }`},
		{`func f() { if **(**int32)(up(word)) > 0 { change() } }`, `func f() { if *(*int32)(unsafe.Pointer(word)) > 0 { change() } }`},
	}

	emission := func(text string) string {
		return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "word", map[string]string{"main.go": prologue + text}), "main.cs"))
	}

	for _, pair := range pairs {
		if long, short := emission(pair[0]), emission(pair[1]); long != short {
			t.Errorf("%s emits\n%s\nwant, as %s,\n%s", pair[0], long, pair[1], short)
		}
	}

	// A store through the pointer to a pointer is into the word, and a struct without an array is read as it was.
	for text, want := range map[string]string{
		`func f(w unsafe.Pointer, q *[4]int) { *(**[4]int)(w) = q }`:     "array<nint>",
		`func f(w unsafe.Pointer) string { return (**(**rec)(w)).name }`: "To<\u0436<rec>>(w)",
		`func f() int32 { return **(**int32)(up(0)) }`:                   "To<\u0436<int32>>(up(0))",
		`func f(n uintptr) int32 { return **(**int32)(other(n)) }`:       "To<\u0436<int32>>(other(n))",

		// Go reads the word before the call that follows, which can change it.
		`func f() int32 { return **(**int32)(up(word)) + change() }`:                                          "= up(word)",
		`func f(r *rec) int32 { return **(**int32)(upPointer(r.word)) + change() }`:                           "= upPointer(r.word)",
		`func f() int64 { return wide(**(**int32)(up(word))) + next(0) }`:                                     "(up(word))",
		`func f() int32 { if a, b := **(**int32)(up(word)) > 0 && true, change(); a { return b }; return 0 }`: "up(word)",
		`func f(c chan int32) int32 { return **(**int32)(up(word)) + <-c }`:                                   "up(word)",
		`func f(n uintptr) int32 { g := func() int32 { n++; return 1 }; return **(**int32)(up(n)) + g() }`:    "= up(n",
		`func f(n uintptr) int32 { p := &n; _ = p; return **(**int32)(up(n)) + change() }`:                    "= up(n",
	} {
		if text := emission(text); !strings.Contains(text, want) || strings.Contains(text, "LoadWord") {
			t.Errorf("want %s and no load of a word:\n%s", want, text)
		}
	}

	// These are the variable p, not a value read out of it, or a variable of a type that is no address.
	for _, text := range []string{
		`func f(p unsafe.Pointer, q *rec) unsafe.Pointer { *(**rec)(unsafe.Pointer(&p)) = q; return p }`,
		`func f(p unsafe.Pointer) **rec { return &*(**rec)(unsafe.Pointer(&p)) }`,
		`func f(p *rec) *R { return *(**R)(unsafe.Pointer(&p)) }`,
	} {
		if text := emission(text); !strings.Contains(text, "\u13d1p") {
			t.Errorf("the address of p is gone:\n%s", text)
		}
	}
}
