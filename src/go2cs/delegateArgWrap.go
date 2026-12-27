// delegateArgWrap.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// How a func value is passed where Go assigns it to another func type: a call argument (convCallExpr), a struct
// field in a composite literal (convCompositeLit), and every other assignment site through funcValueForSlot (an
// assignment, a declaration, a result, a send, an element). Go's assignment never panics, and a nil func value
// arrives nil.
//
// C# has no implicit conversion between distinct delegate types, so a value of one delegate type reaching a slot of
// another is re-wrapped. The .NET delegate-copy constructor `new D(x)` throws when x is null ("Delegate to an instance
// method cannot have null 'this'"), where Go passes nil, so a wrapped VALUE takes the nil-safe delegate copy
// (nilSafeDelegateCopy): null in, null out. A method group or a func literal is never null and keeps `new D(x)`.
//
// And where both sides render as the SAME C# delegate, there is nothing to wrap: two unnamed signatures that are
// identical render as one structural delegate.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

// delegateWrapKind is how a func value is passed to a slot of another func type.
type delegateWrapKind int

const (
	// delegateWrapNone: both render as the same C# delegate, so the value passes as it is.
	delegateWrapNone delegateWrapKind = iota

	// delegateWrapConstruct: a method group or func literal, never null, takes the delegate constructor `new D(x)`.
	delegateWrapConstruct

	// delegateWrapNilSafe: a value of a different delegate type, which may be nil, takes the nil-safe delegate copy.
	delegateWrapNilSafe
)

// delegateWrap classifies passing arg (Go type argType) to a slot of Go type target. For delegateWrapNilSafe it also
// returns the C# delegate type arg renders as, the conversion's source type argument.
//
// A method group or func literal keeps the constructor even where the delegate types match: it has no delegate type of
// its own to match, `new D(group)` can never throw, and leaving it unchanged keeps every such site as it was.
func (v *Visitor) delegateWrap(target types.Type, arg ast.Expr, argType types.Type) (delegateWrapKind, string) {
	if _, isLit := ast.Unparen(arg).(*ast.FuncLit); isLit || v.exprIsMethodGroup(arg) {
		return delegateWrapConstruct, ""
	}

	if targetSig, ok := v.rendersAsStructuralDelegate(target, nil); ok {
		if argSig, ok := v.rendersAsStructuralDelegate(argType, arg); ok && types.Identical(targetSig, argSig) {
			return delegateWrapNone, ""
		}
	}

	return delegateWrapNilSafe, v.funcValueDelegateType(arg, argType)
}

// rendersAsStructuralDelegate reports whether a func value of Go type t renders as the structural delegate of its
// signature, and returns that signature: an unnamed signature. A named func type renders as its own delegate. expr, when given, is the value itself: a `:=` local declared from a method group is typed with
// the package's matching named delegate instead (visitAssignStmt's methodGroupDelegateType).
func (v *Visitor) rendersAsStructuralDelegate(t types.Type, expr ast.Expr) (*types.Signature, bool) {
	switch typed := types.Unalias(t).(type) {
	case *types.Signature:
		if expr != nil && v.renderedAsMethodGroupLocal(expr, typed) {
			return nil, false
		}

		return typed, true
	}

	return nil, false
}

// renderedAsMethodGroupLocal reports whether expr is a `:=` local declared from a method group whose signature names
// one of the package's named func types, which visitAssignStmt declares with that named delegate.
func (v *Visitor) renderedAsMethodGroupLocal(expr ast.Expr, sig *types.Signature) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)

	return ok && v.namedFuncTypeNameForSignature(sig) != "" && v.identDeclaredFromMethodGroup(ident)
}

// funcValueDelegateType is the C# delegate type a func value renders as.
func (v *Visitor) funcValueDelegateType(expr ast.Expr, t types.Type) string {
	if sig, ok := types.Unalias(t).(*types.Signature); ok && v.renderedAsMethodGroupLocal(expr, sig) {
		return v.namedFuncTypeNameForSignature(sig)
	}

	return v.getCSharpTypeName(t)
}

// recordDelegateArgWrap records how argument index of a call (or element index of a composite literal) passes arg to
// a slot of Go type target, a slot of a different Go type than arg's (the callers' gate): no wrap, the delegate
// constructor, or the nil-safe conversion.
func (v *Visitor) recordDelegateArgWrap(context *CallExprContext, index int, target types.Type, arg ast.Expr, argType types.Type) {
	switch kind, _ := v.delegateWrap(target, arg, argType); kind {
	case delegateWrapConstruct:
		if context.wrapArgWithNew == nil {
			context.wrapArgWithNew = make(map[int]string)
		}

		context.wrapArgWithNew[index] = v.getCSharpTypeName(target)
	case delegateWrapNilSafe:
		if context.nilSafeDelegateArgs == nil {
			context.nilSafeDelegateArgs = make(map[int]string)
		}

		context.nilSafeDelegateArgs[index] = v.getCSharpTypeName(target)
	}
}

// recordFuncArgConversion records how argument index passes arg to a parameter of the func type target, where arg is a
// func value of another func type that C# does not convert by itself: `func(p printer) {…}(fmt.Printf)` with `type printer
// func(string, ...any) (int, error)`. A func literal and a method group convert natively and are left as they are.
func (v *Visitor) recordFuncArgConversion(context *CallExprContext, index int, target types.Type, arg ast.Expr) {
	argType := v.info.TypeOf(arg)

	if argType == nil || types.Identical(argType, target) || v.typeParamsOutOfScope(target) || v.typeParamsOutOfScope(argType) {
		return
	}

	if _, isFunc := argType.Underlying().(*types.Signature); !isFunc {
		return
	}

	if _, isLit := ast.Unparen(arg).(*ast.FuncLit); isLit || v.exprIsMethodGroup(arg) && !v.isMethodExpression(arg) && !v.isSStringTwinValue(arg) {
		return
	}

	v.recordDelegateArgWrap(context, index, target, arg, argType)
}

// funcValueForSlot converts the rendered func value expr to a slot of Go type target where Go assigns between two
// DIFFERENT func types: a defined func type and its unnamed signature, either way round. Go's assignability makes
// that implicit (the underlying types are identical and one side is unnamed); every defined func type renders as a
// delegate of its own, and C# converts between two delegate types only through a new delegate, so the value takes
// the nil-safe delegate copy (a nil value stays nil, as in Go). Every other value is returned as it was: the
// same Go type, a non-func slot or value (untyped nil included), a func literal or method group (each converts to
// the target delegate natively), or two types that render as one delegate.
//
// targetExpr, when the slot is a variable (an assignment's left side), is that variable: a `:=` local declared from a
// method group renders as the package's matching named delegate though Go types it with the unnamed signature
// (`state := stateA`, then `state = state(m)` with `type stateFn func(*machine) stateFn`), so what it renders as, not
// its Go type, decides whether the value needs converting.
func (v *Visitor) funcValueForSlot(target types.Type, expr ast.Expr, rendered string) string {
	return v.funcValueForTarget(nil, target, expr, rendered)
}

// funcValueForTarget is funcValueForSlot for a slot that is a variable, targetExpr.
func (v *Visitor) funcValueForTarget(targetExpr ast.Expr, target types.Type, expr ast.Expr, rendered string) string {
	if target == nil || expr == nil {
		return rendered
	}

	source := v.info.TypeOf(expr)

	if source == nil {
		return rendered
	}

	// A method expression, `(*node).add`, renders as a cast of the method group to its unnamed signature's
	// delegate: a delegate VALUE, never nil, which reaches a defined func type through that type's constructor. So does
	// the canonical delegate of an sstring twin, `o.Format = fmt.Sprintf` written with `fmt.Sprintfᶠ`: a method group
	// would convert by itself, and the twin's name is a field (sstringTwinFuncValue).
	if v.isMethodExpression(expr) || v.isSStringTwinValue(expr) {
		if targetName, ok := v.funcSlotDelegateName(targetExpr, target, source); ok {
			return fmt.Sprintf("new %s(%s)", targetName, rendered)
		}

		return rendered
	}

	targetName, ok := v.funcConversion(targetExpr, target, expr, source)

	if !ok {
		return rendered
	}

	return v.nilSafeDelegateCopy(targetName, rendered)
}

// funcValueForResult is funcValueForSlot for a value with no expression of its own, a tuple element of Go type
// source held in a temporary: rendered converts to target when the two func types render as different delegates.
func (v *Visitor) funcValueForResult(target types.Type, source types.Type, rendered string) string {
	if target == nil || source == nil {
		return rendered
	}

	targetName, ok := v.funcConversion(nil, target, nil, source)

	if !ok {
		return rendered
	}

	return v.nilSafeDelegateCopy(targetName, rendered)
}

// nilSafeDelegateCopy renders Go's conversion of the func value rendered to the delegate targetName, the one form
// every site that may see a nil func value emits: `(x is {} fnᴛ1 ? new T(fnᴛ1) : null)`. A nil value stays nil, as
// Go's conversion never panics; a non-nil one is copied by the delegate constructor, which closes over the value's
// own Invoke. The pattern variable holds the value, so it is evaluated once, and its name is a fresh temporary, since
// a pattern variable in an expression statement is in scope for the rest of the enclosing block. Unlike golib's
// NilSafeDelegateConversion, which converted code emitted until the 1.26.12 hop, the copy needs no reflection: the
// helper's Delegate.CreateDelegate over source.Method cost about 220 ns per conversion under the JIT and read
// reflection metadata on every call under Native AOT (the PerfFuncConv row).
func (v *Visitor) nilSafeDelegateCopy(targetName string, rendered string) string {
	temp := v.getTempVarName("fn")

	return fmt.Sprintf("(%s is {} %s ? new %s(%s) : null)", parenthesizedOperand(rendered), temp, targetName, temp)
}

// funcAliasConversion renders the conversion of a value of a defined func type to an alias of an unnamed one, `lib.Handler(h)`
// with `type Handler = func(string) string` and h a MyH. The two are two C# delegate types, and a cast converts no delegate
// to another (CS0030), so it is the copy that `(func(string) string)(h)` takes. An operand of an unnamed func type is of the
// alias's own C# type, and keeps its cast.
func (v *Visitor) funcAliasConversion(callExpr *ast.CallExpr) (string, bool) {
	if len(callExpr.Args) != 1 {
		return "", false
	}

	tv, ok := v.info.Types[callExpr.Fun]

	if !ok || !tv.IsType() {
		return "", false
	}

	if _, isAlias := tv.Type.(*types.Alias); !isAlias {
		return "", false
	}

	arg := callExpr.Args[0]
	_, toUnnamed := types.Unalias(tv.Type).(*types.Signature)
	source, fromDefined := types.Unalias(v.info.TypeOf(arg)).(*types.Named)

	if !toUnnamed || !fromDefined {
		return "", false
	}

	if _, isFunc := source.Underlying().(*types.Signature); !isFunc {
		return "", false
	}

	return v.nilSafeDelegateCopy(v.getCSharpTypeName(tv.Type), v.convExpr(arg, nil)), true
}

// typeParamsOutOfScope reports whether t mentions a type parameter the converted function does not declare, in its
// type parameter list or its receiver's, so that the delegate name t renders as is not in scope where a value of t is
// written. A type that mentions no type parameter is in scope.
func (v *Visitor) typeParamsOutOfScope(t types.Type) bool {
	return (typeContainsTypeParams(t) || signatureMentionsTypeParams(t)) && !v.typeParamsDeclaredByCurrentFunc(t)
}

// funcSlotDelegateName is the delegate a slot of Go type target renders as, when a func value of Go type source
// reaching it needs a conversion at all: both func types, distinct, and rendered differently. A type that mentions a
// type parameter takes part only where every type parameter it mentions is the converted function's own, in its type
// parameter list or its receiver's, so that the delegate name it renders as is in scope: inside `func f[T any]`, a
// `func() T` reaching a `gf[T]` slot is `new gf<T>(h)`, as Go converts it. A generic callee's own parameter type
// is not in scope at its call site and stays as it is.
func (v *Visitor) funcSlotDelegateName(targetExpr ast.Expr, target types.Type, source types.Type) (string, bool) {
	if types.Identical(source, target) {
		return "", false
	}

	if _, ok := target.Underlying().(*types.Signature); !ok {
		return "", false
	}

	if _, ok := source.Underlying().(*types.Signature); !ok {
		return "", false
	}

	if v.typeParamsOutOfScope(target) || v.typeParamsOutOfScope(source) {
		return "", false
	}

	targetName := v.getCSharpTypeName(target)

	if targetExpr != nil {
		targetName = v.funcValueDelegateType(targetExpr, target)
	}

	if targetName == v.getCSharpTypeName(source) {
		return "", false
	}

	return targetName, true
}

// funcConversion decides funcValueForTarget's nil-safe conversion of a func value of Go type source to a slot of Go
// type target: the slot's delegate name, when it differs from the value's. expr is the value's expression, or nil
// for a value with none of its own (a tuple element), which is never a func literal or a method group.
func (v *Visitor) funcConversion(targetExpr ast.Expr, target types.Type, expr ast.Expr, source types.Type) (string, bool) {
	targetName, ok := v.funcSlotDelegateName(targetExpr, target, source)

	if !ok {
		return "", false
	}

	if expr == nil {
		if targetSig, ok := v.rendersAsStructuralDelegate(target, nil); ok {
			if sourceSig, ok := v.rendersAsStructuralDelegate(source, nil); ok && types.Identical(targetSig, sourceSig) {
				return "", false
			}
		}

		return targetName, true
	}

	kind, sourceName := v.delegateWrap(target, expr, source)

	if kind != delegateWrapNilSafe || targetName == sourceName {
		return "", false
	}

	return targetName, true
}

// isMethodExpression reports whether expr is a Go method expression, `T.m` or `(*T).m`: a selector whose operand is
// a type.
func (v *Visitor) isMethodExpression(expr ast.Expr) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)

	if !ok {
		return false
	}

	tv, ok := v.info.Types[sel.X]

	return ok && tv.IsType()
}
