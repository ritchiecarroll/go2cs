// sameNameDeepInterfaceEmbed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the method-set entries the converter writes for a method a struct gets from an INTERFACE embedded
// one struct embed down, when that interface's field shares the struct's own name: golang.org/x/net's ipv4 and
// ipv6 `PacketConn{…; payloadHandler}` over `payloadHandler{net.PacketConn; …}`. go2cs-gen declares the
// promoted member `ΔPacketConn` (a C# member cannot share its struct's name, CS0542), and the entry called
// `recvᴛ.PacketConn.LocalAddr()`, which binds nothing (CS1929 in all four x/net packages).
//
// The fixture's struct declares its own Close on the pointer, as x/net's does, so its value does not implement
// the interface on its own and Read is left to the converter's entry. Plain is the control: the same depth,
// a field name that collides with nothing, read the same before and after.

package main

import (
	"strings"
	"testing"
)

const sameNameDeepInterfaceEmbedFixture = `package main

import "io"

type handler struct {
	io.ReadCloser
	n int
}

type opt struct{ ttl int }

type ReadCloser struct {
	opt
	handler
}

func (r *ReadCloser) Close() error { return nil }

type plainHandler struct{ io.ReadCloser }

type Plain struct{ plainHandler }

func (p *Plain) Close() error { return nil }

func main() {}
`

func TestSameNameDeepInterfaceEmbedEntryReachesTheRenamedField(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/samedeep", "samedeep", sameNameDeepInterfaceEmbedFixture)

		if !strings.Contains(mainCs, "ReadCloser recvᴛ, slice<byte> p) => recvᴛ.ΔReadCloser.Read(p);") {
			t.Errorf("ReadCloser's promoted Read does not reach the renamed member ΔReadCloser:\n%s", mainCs)
		}

		if strings.Contains(mainCs, "ReadCloser recvᴛ, slice<byte> p) => recvᴛ.ReadCloser.Read(p);") {
			t.Errorf("ReadCloser's promoted Read still names the struct's own type as its field (CS1929):\n%s", mainCs)
		}

		// Control: Plain's promoted field is ReadCloser, which collides with nothing.
		if !strings.Contains(mainCs, "Plain recvᴛ, slice<byte> p) => recvᴛ.ReadCloser.Read(p);") {
			t.Errorf("control: Plain's promoted Read no longer reaches its plain field:\n%s", mainCs)
		}
	})
}

const directBesideDeepInterfaceFixture = `package main

import "io"

type app struct{ io.ReadCloser }

type request struct {
	*app
	io.ReadCloser
}

func (r *request) Close() error { return nil }

type deepOnly struct{ *app }

func (d *deepOnly) Close() error { return nil }

func main() {}
`

// A struct that embeds an interface itself, after a struct that embeds the same one, gets one entry for each method:
// distribution's `Context{ *App; context.Context }`, whose Deadline, Done and Err were written twice (CS0111).
func TestDirectInterfaceEmbedBesideADeeperOneHasOneEntry(t *testing.T) {
	isolateConverterPathGlobals(t)
	withDynamicTypeRegistry(t, func() {
		mainCs := convertFunnelFixture(t, "example.com/directdeep", "directdeep", directBesideDeepInterfaceFixture)

		for _, name := range []string{"request", "deepOnly"} {
			if entries := strings.Count(mainCs, name+" recvᴛ, slice<byte> p) => recvᴛ.ReadCloser.Read(p);"); entries != 1 {
				t.Errorf("%s has %d entries for the promoted Read, want 1:\n%s", name, entries, mainCs)
			}
		}
	})
}
