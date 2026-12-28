// receiverPointerValue_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const receiverPointerValueSource = `package p

type incr interface{ Inc() int }

type ctr struct{ n int }

func (c *ctr) Inc() int { return 0 }

func (c *ctr) holdSliceIface() []incr              { return []incr{c} }
func (c *ctr) holdSliceAny() []any                 { return []any{c} }
func (c *ctr) holdArrayIface() [1]incr             { return [1]incr{c} }
func (c *ctr) holdMapValueIface() map[string]incr  { return map[string]incr{"v": c} }
func (c *ctr) holdMapKeyIface() map[incr]int       { return map[incr]int{c: 1} }
func (c *ctr) holdMapKeyAny() map[any]int          { return map[any]int{c: 1} }
func (c *ctr) holdMapKeyPointer() map[*ctr]int     { return map[*ctr]int{c: 1} }
func (c *ctr) holdIndexIface(m map[incr]int) int   { return m[c] }
func (c *ctr) holdIndexAny(m map[any]int) int      { return m[c] }
func (c *ctr) holdIndexPointer(m map[*ctr]int) int { return m[c] }
func (c *ctr) holdAssign() { d := c; _ = d }
func (c *ctr) holdDeclaration() { var i incr = c; _ = i }
func (c *ctr) holdReAddressed() *ctr { return &*c }
func (c *ctr) holdReAddressedParens(f func(*ctr)) { f((&(*(c)))) }

func (c *ctr) holdSwitchLabel(i incr) int { switch i { case nil, c: return 1 }; return 0 }
func (c *ctr) holdSwitchLabelAny(i any) int { switch i { case (c): return 1 }; return 0 }
func (c *ctr) holdSwitchTag(i *ctr) int { switch c { case i: return 1 }; return 0 }

func (c *ctr) notSliceShadow() []incr { { c := &ctr{}; return []incr{c} } }
func (c *ctr) notIndexShadow(m map[incr]int) int { { c := &ctr{}; return m[c] } }
func (c *ctr) notKeyShadow() map[incr]int { { c := &ctr{}; return map[incr]int{c: 1} } }
func (c *ctr) notAssignShadow() { { c := &ctr{}; d := c; _ = d } }
func (c *ctr) notSliceIndex(s []int) int { { c := 0; return s[c] } }
func (c *ctr) notReAddressedShadow() *ctr { { c := &ctr{}; return &*c } }
func (c *ctr) notReAddressedField() *int { return &(*c).n }
func (c *ctr) notSwitchField(k int) int { switch k { case c.n: return 1 }; switch { case c.n == 1: return 1 }; return 0 }
func (c *ctr) notSwitchShadow(i incr) int { { c := &ctr{}; switch i { case c: return 1 } }; return 0 }
func (c *ctr) notFieldKey(m map[int]int) int { return m[c.n] }
`

// TestReceiverUsedAsPointerValue holds bodyUsesReceiverAsPointerValue to the slots that store the receiver's pointer:
// an interface slot (receiverHoldingSlot) as well as a pointer one, in a literal and in a map index, and to the
// receiver variable: another variable of its name does not promote the method.
func TestReceiverUsedAsPointerValue(t *testing.T) {
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "p.go", receiverPointerValueSource, 0)

	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}

	if _, err := (&types.Config{Importer: importer.Default()}).Check("p", fileSet, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	checked := 0

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)

		if !ok || !strings.HasPrefix(fn.Name.Name, "hold") && !strings.HasPrefix(fn.Name.Name, "not") {
			continue
		}

		checked++
		want := strings.HasPrefix(fn.Name.Name, "hold")

		if got := bodyUsesReceiverAsPointerValue(fn.Body, "c", info); got != want {
			t.Errorf("bodyUsesReceiverAsPointerValue(%s) = %v, want %v", fn.Name.Name, got, want)
		}
	}

	if checked != 27 {
		t.Fatalf("checked %d methods, want 27", checked)
	}
}
