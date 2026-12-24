// goDeferConstArgs.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// Go evaluates a go or defer statement's function value and arguments when the statement runs, so
// the converter passes each argument EAGERLY and the thunk receives it back as a temp:
// `goǃ(ᴛ1 => fmt.Println(ᴛ1), firstˢ)`. A CONSTANT argument has the same value whenever it is
// evaluated, so evaluating it inside the thunk keeps Go's rule, and the call then reads as the Go
// source does: `goǃ(() => fmt.Println("First"))`, `goǃ(ᴛ1 => fmt.Println("square:", ᴛ1), n * n)`.
// Every constant go/types reports qualifies: string, numeric, rune, bool and typed constants
// (seat #33, owner rulings 2026-10-27).
//
// A constant moves only into a thunk that CALLS the callee. A method-group or delegate-value launch
// hands the callee over with no call to move into, and keeps its form; a string constant there renders
// `(@string)"…"` at the site (see the plain-mode go/defer arm of hoistCollector.consider). The standard
// library keeps its hoisted literals and its eager arguments (literalsHoistedFor).

// goDeferInlineConstArgs reports which arguments of a go/defer call are constants that may render inside
// the thunk's call, or nil when none may. It answers for a callee that is a declared function or method:
// a func literal takes its arguments as its own parameters, a builtin has its own go/defer forms, and a
// func value is evaluated at the statement and handed over as a delegate. A spread call (`f(xs...)`)
// keeps its eager form. The caller still decides the FORM: a constant moves only when the statement
// takes the temp-parameter thunk with no receiver snapshot (goDeferInlineForm).
func (v *Visitor) goDeferInlineConstArgs(call *ast.CallExpr) []bool {
	if packageHoistsLiterals || call.Ellipsis.IsValid() || len(call.Args) == 0 {
		return nil
	}

	if _, isLit := ast.Unparen(call.Fun).(*ast.FuncLit); isLit {
		return nil
	}

	// golib's defer and go forms take at most 16 arguments, and a print or println of constants alone needs none.
	if calleeFunc(v.info, call) == nil && !(goDeferIsWide(call) && v.callFunIsUniversePrint(call) && v.allConstant(call.Args)) {
		return nil
	}

	var inline []bool

	for i, arg := range call.Args {
		if tv, ok := v.info.Types[arg]; ok && tv.Value != nil {
			if inline == nil {
				inline = make([]bool, len(call.Args))
			}

			inline[i] = true
		}
	}

	return inline
}

// goDeferCalleeIsFunction reports whether a go/defer call's callee is a package-level function (no
// receiver). Its method-group form takes no receiver, so a constant argument can move the statement to
// the thunk form without changing when anything is evaluated: `go worker(5)` is `goǃ(() => worker(5))`.
func (v *Visitor) goDeferCalleeIsFunction(call *ast.CallExpr) bool {
	fn := calleeFunc(v.info, call)

	if fn == nil {
		return false
	}

	sig, ok := fn.Type().(*types.Signature)

	return ok && sig.Recv() == nil
}

// goDeferInlineForm decides a go/defer statement's inlined constants once its form is known. A
// package-level function callee with a constant argument takes the thunk form; a method keeps the form
// the statement already took, and its constants move only when that form is the thunk. A receiver
// snapshot (`ᴛ0`) keeps every argument eager: the snapshot splits the rendered call at its temp list.
// It returns the inlined positions (nil for none) and the possibly forced renderLambdaParams.
func (v *Visitor) goDeferInlineForm(call *ast.CallExpr, renderLambdaParams, recvSnapshot bool) ([]bool, bool) {
	inline := v.goDeferInlineConstArgs(call)

	if inline == nil || recvSnapshot {
		return nil, renderLambdaParams
	}

	if !renderLambdaParams && !v.goDeferCalleeIsFunction(call) {
		return nil, renderLambdaParams
	}

	// The rest are too many for golib's forms, so every argument is an item of the one tuple (goDeferWideCall.go).
	if goDeferEagerCount(inline, len(call.Args)) > goDeferMaxValues {
		return nil, true
	}

	return inline, true
}

// goDeferEagerTemp is the thunk parameter the i-th argument of a go/defer call binds to: arguments that
// stay eager are numbered in order, skipping the inlined constants, so `go f("a", x)` reads
// `ᴛ1 => f("a", ᴛ1)`. With no inlined constant (nil inline) the i-th argument binds to ᴛ(i+1).
func goDeferEagerTemp(inline []bool, i int) string {
	ordinal := 1

	for j := 0; j < i; j++ {
		if j >= len(inline) || !inline[j] {
			ordinal++
		}
	}

	return fmt.Sprintf("%s%d", TempVarMarker, ordinal)
}

// goDeferEagerCount is the number of arguments of a go/defer call that stay eager.
func goDeferEagerCount(inline []bool, paramCount int) int {
	count := paramCount

	for _, isInline := range inline {
		if isInline {
			count--
		}
	}

	return count
}

// goDeferEagerArgs is the eager-argument list of a go/defer call: callArgs without the inlined constants.
func goDeferEagerArgs(inline []bool, callArgs []string) []string {
	var eager []string

	for i, arg := range callArgs {
		if i < len(inline) && inline[i] {
			continue
		}

		eager = append(eager, arg)
	}

	return eager
}

// allConstant reports whether every one of args is a constant expression.
func (v *Visitor) allConstant(args []ast.Expr) bool {
	for _, arg := range args {
		if v.info.Types[arg].Value == nil {
			return false
		}
	}

	return true
}

// castDeferredConstArg records the cast of a go/defer call's eager untyped numeric constant to the type of the parameter it is
// bound to, or of a variadic parameter's element: its C# type is inferred from the argument alone. In the temp-parameter form
// a constant whose default type is the parameter's keeps the cast to that default. A constant EXPRESSION (`'a' + 1`, `1 << 3`)
// has the C# type of its operands, so it takes the cast wherever its default type is another, and for a method group with a
// parameter of a defined type or of Go's int: `5 << 1` is C#'s int, and `defer q.push(5 << 1)` found no method (CS0123). One
// over a named constant, `scale * 2`, is golib's untyped wrapper and takes it for a method group at every type. Joined string
// literals are a C# string, which a thunk's call converts to golib's @string and a method group does not, and which a defined
// string type takes only through @string; one literal and a named constant are an @string already.
func (v *Visitor) castDeferredConstArg(arg ast.Expr, i int, paramType types.Type, context LambdaContext, callExprContext *CallExprContext) {
	basic, isBasic := paramType.Underlying().(*types.Basic)

	if !isBasic {
		return
	}

	_, isDefined := types.Unalias(paramType).(*types.Named)

	if basic.Info()&types.IsString != 0 {
		joined := isStringLiteralConcat(arg)

		if !isDefined && (!joined || context.renderParams) || isDefined && !joined && (context.renderParams || !v.isUntypedStringConst(arg)) {
			return
		}

		if joined && isDefined {
			if callExprContext.castArgViaGoString == nil {
				callExprContext.castArgViaGoString = make(map[int]bool)
			}

			callExprContext.castArgViaGoString[i] = true
		}
	} else if basic.Info()&types.IsBoolean != 0 {
		// `defer h.set(false)`, `defer h.set(n > 1)` with `type flag bool`: a method group takes the defined type alone (CS0123),
		// and a thunk's call converts.
		if !isDefined || context.renderParams || !v.isUntypedBoolExpr(arg) {
			return
		}
	} else if !v.isNarrowConstOperation(arg, basic, paramType) {
		defaultType := v.untypedNumericConstExprDefaultType(arg)

		if basic.Info()&types.IsNumeric == 0 || defaultType == nil || types.Identical(defaultType, basic) && (context.renderParams || !isDefined && basic.Kind() != types.Int && !v.isUntypedNumericConstArg(arg) && !v.containsUntypedNamedConstRef(arg)) {
			return
		}
	}

	if callExprContext.castArgToType == nil {
		callExprContext.castArgToType = make(map[int]string)
	}

	callExprContext.castArgToType[i] = convertToCSTypeName(v.getAliasQualifiedTypeName(paramType, false))
}

// isNarrowConstOperation reports whether arg is an operator over constants of a one- or two-byte integer type, `c8 << 1`: C#
// gives it the type int.
func (v *Visitor) isNarrowConstOperation(arg ast.Expr, basic *types.Basic, paramType types.Type) bool {
	if !isNarrowIntegerKind(basic.Kind()) || v.info.Types[arg].Value == nil || !types.Identical(v.info.TypeOf(arg), paramType) {
		return false
	}

	switch ast.Unparen(arg).(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr:
		return true
	}

	return false
}

// isUntypedStringConst reports whether arg is an untyped string constant: a literal, a named untyped constant, or a join of
// these. (go/types records the type that the context gave it.)
func (v *Visitor) isUntypedStringConst(arg ast.Expr) bool {
	switch arg := ast.Unparen(arg).(type) {
	case *ast.BasicLit:
		return arg.Kind == token.STRING
	case *ast.Ident:
		return identIsUntypedConst(v.info, arg)
	case *ast.SelectorExpr:
		return identIsUntypedConst(v.info, arg.Sel)
	case *ast.BinaryExpr:
		return arg.Op == token.ADD && v.isUntypedStringConst(arg.X) && v.isUntypedStringConst(arg.Y)
	}

	return false
}

// untypedNumericConstExprDefaultType is untypedNumericConstArgDefaultType for a whole constant expression: parentheses, and an
// operator over untyped constants, whose default type is the later one of its operands' in the order int, rune, float64,
// complex128 (Go's rule), or the left one's for a shift. nil where an operand is typed or no constant. (go/types records the
// type that the context gave every part of such an expression, so the parts are asked.)
func (v *Visitor) untypedNumericConstExprDefaultType(arg ast.Expr) types.Type {
	switch arg := arg.(type) {
	case *ast.ParenExpr:
		return v.untypedNumericConstExprDefaultType(arg.X)
	case *ast.UnaryExpr:
		if arg.Op == token.SUB || arg.Op == token.ADD || arg.Op == token.XOR {
			return v.untypedNumericConstExprDefaultType(arg.X)
		}

		return nil
	case *ast.BinaryExpr:
		left := v.untypedNumericConstExprDefaultType(arg.X)

		if left == nil || v.info.Types[arg].Value == nil {
			return nil
		}

		switch arg.Op {
		case token.SHL, token.SHR:
			return left
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT:
			right := v.untypedNumericConstExprDefaultType(arg.Y)

			if right == nil {
				return nil
			}

			order := func(t types.Type) int {
				return slices.Index([]types.BasicKind{types.Int, types.Rune, types.Float64, types.Complex128}, t.(*types.Basic).Kind())
			}

			if order(right) > order(left) {
				return right
			}

			return left
		}

		return nil
	}

	return v.untypedNumericConstArgDefaultType(arg)
}
