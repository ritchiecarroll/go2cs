// interfaceAdapterNilFrom_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the interface-to-interface conversion whose target the source's C# type does not inherit (Reader1 has
// io.Reader's methods without embedding it): every site calls the generated adapter's ᐧFrom, never its constructor.
// `new io_ReaderᴠReader1(r)` wrapped a nil r in a non-nil adapter, so `l == nil` read false at every implicit site
// (var, assignment, argument, return, struct field, slice element), and the explicit `io.Reader(l)` was a plain cast
// that threw InvalidCastException on the adapter it was handed back. ᐧFrom keeps nil nil and returns the level of the
// value's adapter chain that already is the target (golib builtin.AdaptInterface).
//
// Controls: a func-typed source keeps its value adapter's constructor (a nil func in an interface is a typed non-nil
// in Go), and an explicit conversion C# inheritance covers keeps its plain cast.

package main

import (
	"strings"
	"testing"
)

const interfaceAdapterNilFromFixture = `package main

import "io"

type Reader1 interface {
	Read(p []byte) (int, error)
}

type holder struct{ R Reader1 }

type Runner interface{ Run() string }

type F func() string

func (f F) Run() string { return "F" }

func take(l Reader1) bool { return l == nil }

func give(r io.Reader) Reader1 { return r }

func main() {
	var r io.Reader
	var l Reader1 = r
	l = r
	_ = take(r)
	h := holder{R: r}
	s := []Reader1{r}
	back := io.Reader(l)
	var back2 io.Reader = l

	var f F
	var x Runner = f

	var rw io.ReadWriter
	covered := io.Reader(rw)
	_, _, _, _, _, _ = h, s, back, back2, x, covered
}
`

func TestInterfaceToInterfaceAdapterSitesCallFrom(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/adapterfrom", "adapterfrom", interfaceAdapterNilFromFixture)

		for _, want := range []string{
			`Reader1 l = io_ReaderᴠReader1.ᐧFrom(r);`,      // var
			`l = io_ReaderᴠReader1.ᐧFrom(r);`,              // assignment
			`take(io_ReaderᴠReader1.ᐧFrom(r))`,             // argument
			`return io_ReaderᴠReader1.ᐧFrom(r);`,           // return
			`new holder(R: io_ReaderᴠReader1.ᐧFrom(r))`,    // struct field
			`slice<Reader1>([io_ReaderᴠReader1.ᐧFrom(r)])`, // slice element
			`var back = Reader1ᴠReader.ᐧFrom(l);`,          // the explicit way back
			`io.Reader back2 = Reader1ᴠReader.ᐧFrom(l);`,   // the implicit way back
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("missing %q:\n%s", want, mainCs)
			}
		}

		for _, bare := range []string{`new io_ReaderᴠReader1(`, `new Reader1ᴠReader(`, `((io.Reader)l)`} {
			if strings.Contains(mainCs, bare) {
				t.Errorf("an interface-sourced conversion still constructs or casts %q (a nil wraps non-nil; the way back throws):\n%s", bare, mainCs)
			}
		}

		// Controls.
		for _, want := range []string{
			`Runner x = new FᴠRunner(f);`, // a func source is a typed non-nil: its value adapter keeps the constructor
			`((io.Reader)rw)`,             // C# inheritance covers io.ReadWriter -> io.Reader: the plain cast stays
		} {
			if !strings.Contains(mainCs, want) {
				t.Errorf("control: missing %q:\n%s", want, mainCs)
			}
		}
	})
}
