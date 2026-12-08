// aliasDirectionalChanPin_test.go - Gbtc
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

// docs/KnownIssues.md, "An alias of a slice or array of send-only or receive-only channels does not compile": the
// `global using` target of such an alias is written from the type's Go string, and the renderer that turns `chan<- `
// and `<-chan ` into C# reaches only one constructor deep, so `[]chan<- T` and `[2]chan<- T` keep `chan<_`,
// `[]<-chan T` keeps `<_chan`, and a type argument (`Box[chan<- T]`, alone or inside a declined map) keeps `chan<_`. This pin asserts the forms written today and fails when they change: build the shapes,
// compare them with go run, retire the entry and turn this test around. The cure is queued as its own seat
// (P4-ALIAS-DIRCHAN). The controls hold the forms that build, including the two map targets the map arm declines.
const aliasDirectionalChanFixture = `package main

type Local struct{ n int }

type Box[T any] struct{ v T }

// Pinned: a slice or an array whose element is a send-only or receive-only channel.
type C2 = []chan<- Local
type C3 = []<-chan Local
type A2 = [2]chan<- Local

// Pinned: a directional channel as a generic type argument, alone and inside a map the map arm declines.
type AB = Box[chan<- Local]
type MN = map[string]Box[chan<- Local]

// Controls. A directional channel at the top, as a map's value or behind a pointer converts. A map that nests a
// directional channel deeper is declined by the map arm (nestsDirectionalChan) and keeps the Go-string path, which
// renders these two in a form that builds and runs as in Go (measured with a C# build at the seat 3b fix).
type C1 = <-chan Local
type C4 = map[string]<-chan Local
type P2 = *<-chan Local
type M5 = map[string][]chan<- Local
type M6 = map[string][]<-chan Local

func main() {
	var c2 C2
	var c3 C3
	var a2 A2
	var c1 C1
	var c4 C4
	var p2 P2
	var m5 M5
	var m6 M6
	var ab AB
	var mn MN
	println(len(c2), len(c3), len(a2), c1 == nil, len(c4), p2 == nil, len(m5), len(m6), ab.v == nil, len(mn))
}
`

func TestAliasOfNestedDirectionalChanPinned(t *testing.T) {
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

	pinned := map[string]string{
		"C2": "global using C2 = go.slice<go.chan<_ %[1]s>;",
		"C3": "global using C3 = go.slice<go.<_chan %[1]s>;",
		"A2": "global using A2 = go.array<go.chan<_ %[1]s>;",
		"AB": "global using AB = go.example.com.main_package.Box<chan<_ %[1]s>;",
		"MN": "global using MN = go.map<go.@string, go.example.com.main_package.Box<chan<_ %[1]s>>;",
	}

	for name, want := range pinned {
		if want = fmt.Sprintf(want, local); line(name) != want {
			t.Errorf("%s changed from the disclosed form; build it, compare with go run, and retire the Known issue:\n got %s\nwant %s", name, line(name), want)
		}
	}

	controls := map[string]string{
		"C1": "global using C1 = go./*<-*/channel<go.%[1]s>;",
		"C4": "global using C4 = go.map<go.@string, go./*<-*/channel<go.%[1]s>>;",
		"P2": "global using P2 = go.ж<go./*<-*/channel<go.%[1]s>>;",
		"M5": "global using M5 = go.map<go.@string, go.slice<go.channel/*<-*/<go.%[1]s>>>;",
		"M6": "global using M6 = go.map<go.@string, go.slice<go./*<-*/channel<go.%[1]s>>>;",
	}

	for name, want := range controls {
		if want = fmt.Sprintf(want, local); line(name) != want {
			t.Errorf("control %s:\n got %s\nwant %s", name, line(name), want)
		}
	}
}
