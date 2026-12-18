// interfaceLiteralPostfix.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "go/ast"

// A conversion to an interface TYPE LITERAL, `interface{}(m)` or `interface{ M() }(m)`, renders as a cast, `(any)(m)`.
// A C# postfix binds tighter than a cast, so with a postfix after it, `(any)(m)._<T>(ᐧ)` reads as
// `(any)((m)._<T>(ᐧ))`: m is asserted, and the RESULT is cast. The comma-ok tuple then deconstructs an `object`
// (CS8130), the `out` form's bool is an `object` (CS0266; grpc's generated *.pb.validate.go, an `if v, ok :=
// interface{}(m.GetX()).(interface{ Validate() error }); ok` on every message field), and a selected method's result
// is cast to the interface. A conversion to a NAMED interface already renders wrapped, `((any)m)`, and so does a
// struct literal's; the interface literal's arm wraps only when a postfix applies, so every other use keeps its form.
//
// Go applies two postfixes to an interface value, a type assertion and a selector: an interface cannot be indexed,
// sliced or called. A parenthesized conversion, `(interface{}(m)).(T)`, renders its own parentheses and is not marked.
// A type switch's `.(type)` is a postfix too, and is wrapped: for the empty literal `(any)((m).type())` would ask the
// same dynamic value, but a NON-empty literal's cast converts a value to its adapter, so `(I)((v).type())` casts
// type()'s result and fails at run time (`interface{ String() string }(&p{5}).(type)`, row ConversionOnlyInterfaceLiteral).

// markInterfaceLiteralPostfixOperand records operand when it is an interface-literal conversion that a type assertion
// or selector applies to.
func (v *Visitor) markInterfaceLiteralPostfixOperand(operand ast.Expr) {
	call, ok := operand.(*ast.CallExpr)

	if !ok || len(call.Args) != 1 || interfaceTypeLiteralTarget(call.Fun) == nil {
		return
	}

	if v.postfixConversions == nil {
		v.postfixConversions = make(map[*ast.CallExpr]bool)
	}

	v.postfixConversions[call] = true
}

// interfaceLiteralPostfixCast wraps the cast an interface-literal conversion renders when a postfix applies to it.
func (v *Visitor) interfaceLiteralPostfixCast(call *ast.CallExpr, cast string) string {
	if v.postfixConversions[call] {
		return "(" + cast + ")"
	}

	return cast
}
