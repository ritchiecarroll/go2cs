// promotedPointerBoxGroup_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards pointerPromotedBoxGroup and pointerPromotedBox: a deferred or spawned call of a pointer method promoted
// through an embedded pointer is made on that pointer, which Go evaluates at the statement. A void method binds the
// pointer's box method group; a method with a result takes the pointer as the thunk's `ᴛ0`. Before, the group bound
// the outer value (CS1503, CS1620, CS1615, or CS1113 at arity zero), and the thunk of a method with a result read the
// embed when it ran (`() => Ꮡop.Value.Show()`), so a write to the embed after the statement moved the call. A method on
// a VALUE embed below a pointer embed takes that value's address as `ᴛ0` the same way, and past two pointer embeds, or in
// a method value, the box of the LAST pointer, whose pointee holds the value at a fixed place: Go evaluates every
// pointer on the path at the statement, the receiver variable's own pointer too when the function re-points it: by an
// assignment, a range clause, or a return into a named result.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAPromotedPointerMethodIsBoundToItsEmbeddedPointer(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/ppd\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Reset() { p.x = 0 }

func (p *point) Show() int { return p.x }

type outer struct{ *point }

type twoPtr struct{ *outer }

func groupArg(o outer) { defer o.Move(7) }

func groupNullary(o outer) { defer o.Reset() }

func groupPointer(op *outer) { defer op.Move(2) }

func groupGo(o outer) { go o.Reset() }

func resultPointer(op *outer) { defer op.Show() }

func resultElement(os []outer) { defer os[0].Show() }

func resultTwoPointers(t twoPtr) { defer t.Show() }

func resultGo(op *outer) { go op.Show() }

type midv struct{ point }

type ptrThenValue struct{ *midv }

func valueBelowPointer(op *ptrThenValue) { defer op.Show() }

func valueBelowPointerElement(vs []ptrThenValue) { defer vs[0].Show() }

type twoPtrValue struct{ *ptrThenValue }

func twoPointersValue(t twoPtrValue) { defer t.Show() }

func twoPointersValueVoid(t twoPtrValue) { defer t.Move(3) }

func methodValueOfValue(o outer) { f := o.Show; o.point = nil; _ = f }

func methodValueOfPointer(op *outer) { f := op.Show; op.point = nil; _ = f }

func methodValueBelowTwoPointers(t twoPtrValue) { f := t.Show; t.ptrThenValue = nil; _ = f }

func reassignedPointer(p, q *point) { defer p.Show(); p = q; _ = p }

func rangeAssignedPointer(q *point, qs []*point) { defer q.Show(); for _, q = range qs {}; _ = q }

func namedResultPointer(b *point) (r *point) { defer r.Show(); return b }

func main() {}
`)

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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "ppd", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"defer(oʗ1.point.Move, (nint)7, ref ᒐ);",
		"defer(oʗ1.point.Reset, ref ᒐ);",
		"defer(op.Value.point.Move, (nint)2, ref ᒐ);",
		"goǃ(oʗ1.point.Reset);",
		"defer(ᴛ0 => ᴛ0.Show(), op.Value.point, ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), osʗ1[0].point, ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), tʗ1.outer.Value.point, ref ᒐ);",
		"goǃ(ᴛ0 => ᴛ0.Show(), op.Value.point);",
		"defer(ᴛ0 => ᴛ0.Show(), op.Value.midv.of(midv.Ꮡpoint), ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), vsʗ1[0].midv.of(midv.Ꮡpoint), ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint), ref ᒐ);",
		"defer(tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint).Move, (nint)3, ref ᒐ);",
		"var recvʗ1 = o.point;",
		"var recvʗ1 = op.point;",
		"var recvʗ1 = t.ptrThenValue.Value.midv.of(midv.Ꮡpoint);",
		"defer(ᴛ0 => ᴛ0.Show(), Ꮡp, ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), Ꮡq, ref ᒐ);",
		"defer(ᴛ0 => ᴛ0.Show(), r, ref ᒐ);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %s in:\n%s", want, mainCs)
		}
	}
}
