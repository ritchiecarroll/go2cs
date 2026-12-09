// aliasDirectionalChan_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A `global using` alias whose target holds a send-only or receive-only channel below a slice, an array, a generic
// type's arguments or a map (P4-ALIAS-DIRCHAN). The target is built from a Go-spelled string, and two steps of the
// renderer mangled the channel's arrow: the import-path sanitizer turned the `-` of `chan<-`/`<-chan` into `_` when a
// leading `[]`/`[N]` or a generic argument list ended its scan region (`go.slice<go.chan<_ T>`), and the generic
// argument pass counted the arrow's `<` as a bracket, so `Box<chan<- T>` never balanced and its arguments were not
// rendered. Seat 3b's map arm declined every map that nested such a channel; the cure renders those per depth too.
// The forms asserted here build and run as in Go (behavioral row AliasDirectionalChanTargets).
const aliasDirectionalChanFixture = `package main

type Local struct{ n int }

type Box[T any] struct{ v T }

type Two[A, B any] struct {
	a A
	b B
}

// A slice or an array whose element is a send-only or receive-only channel.
type C2 = []chan<- Local
type C3 = []<-chan Local
type A2 = [2]chan<- Local

// A slice of send-only channels of receive-only channels: two arrows nested in one element.
type NC = []chan<- <-chan Local

// A directional channel as a generic type argument, alone, beside another argument and inside a map.
type AB = Box[chan<- Local]
type TW = Two[chan<- Local, <-chan Local]
type MN = map[string]Box[chan<- Local]

// A generic type whose argument is a slice of directional channels.
type BL = Box[[]chan<- Local]

// Controls: a directional channel at the top, as a map's value, behind a pointer, and a map of slices of them.
type C1 = <-chan Local
type C4 = map[string]<-chan Local
type P2 = *<-chan Local
type M5 = map[string][]chan<- Local
type M6 = map[string][]<-chan Local

func main() {
	var c2 C2
	var c3 C3
	var a2 A2
	var nc NC
	var ab AB
	var tw TW
	var mn MN
	var bl BL
	var c1 C1
	var c4 C4
	var p2 P2
	var m5 M5
	var m6 M6
	println(len(c2), len(c3), len(a2), len(nc), ab.v == nil, tw.a == nil, len(mn), bl.v == nil, c1 == nil, len(c4), p2 == nil, len(m5), len(m6))
}
`

func TestAliasOfNestedDirectionalChan(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	cs := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "adc", map[string]string{"main.go": aliasDirectionalChanFixture}), "main.cs"))

	const local = "example.com.main_package.Local"

	line := func(name string) string {
		for _, l := range strings.Split(cs, "\n") {
			if strings.HasPrefix(l, "global using "+name+" = ") {
				return strings.TrimRight(l, "\r")
			}
		}

		t.Fatalf("premise: no global using for %s:\n%s", name, cs)
		return ""
	}

	want := map[string]string{
		"C2": "global using C2 = go.slice<go.channel/*<-*/<go.%[1]s>>;",
		"C3": "global using C3 = go.slice<go./*<-*/channel<go.%[1]s>>;",
		"A2": "global using A2 = go.array<go.channel/*<-*/<go.%[1]s>>;",
		"AB": "global using AB = go.example.com.main_package.Box<go.channel/*<-*/<go.%[1]s>>;",
		"TW": "global using TW = go.example.com.main_package.Two<go.channel/*<-*/<go.%[1]s>, go./*<-*/channel<go.%[1]s>>;",
		"NC": "global using NC = go.slice<go.channel/*<-*/<go./*<-*/channel<go.%[1]s>>>;",
		"BL": "global using BL = go.example.com.main_package.Box<go.slice<go.channel/*<-*/<go.%[1]s>>>;",
		"MN": "global using MN = go.map<go.@string, go.example.com.main_package.Box<go.channel/*<-*/<go.%[1]s>>>;",
		"C1": "global using C1 = go./*<-*/channel<go.%[1]s>;",
		"C4": "global using C4 = go.map<go.@string, go./*<-*/channel<go.%[1]s>>;",
		"P2": "global using P2 = go.ж<go./*<-*/channel<go.%[1]s>>;",
		"M5": "global using M5 = go.map<go.@string, go.slice<go.channel/*<-*/<go.%[1]s>>>;",
		"M6": "global using M6 = go.map<go.@string, go.slice<go./*<-*/channel<go.%[1]s>>>;",
	}

	for name, form := range want {
		if form = fmt.Sprintf(form, local); line(name) != form {
			t.Errorf("%s:\n got %s\nwant %s", name, line(name), form)
		}
	}
}
