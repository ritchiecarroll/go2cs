// operandCopies.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// What gc copies at its place among a statement's calls because of how it lowers the expression that holds it, read from
// cmd/compile/internal/walk/order.go at go1.26.12 and measured with `go run` (behavioral row OperandOrderCopies). The
// operand order (operandOrder.go) counts each as an early form when it reads an operand a call can write:
//
//	form                                          gc                                  order.go
//	a slice bound                                 copied, but a variable is not       OSLICE: cheapExpr
//	a && b, a || b                                copied, with or without a call      OANDAND: newTemp
//	x.(T)                                         copied, but a pointer-like T is not ODOTTYPE: IsDirectIface
//	a value boxed to an interface                 copied when it is not addressable   OCONVIFACE: addrTemp
//	                                              and boxes by address
//	the key of m[k], read or stored               copied by key type and form         mapKeyTemp
//	x == y over structs or arrays                 an operand that is not addressable  OEQ: addrTemp
//	unsafe.Slice, .String, .Add, a slice to array not copied                          (default)

// walkCopied visits expr, which gc copies at its place among the calls: an early form of its own when it reads an operand
// a call can write. A call, a receive or an early form runs at its place already.
func (w *operandOrderWalk) walkCopied(expr ast.Expr) {
	expr = ast.Unparen(expr)
	first := len(w.events)
	w.walk(expr)

	// A read inside a call or an early form of expr happens when that runs, so only the others need the copy.
	for _, event := range w.events[first:] {
		if event.kind == operandOrderRead && len(event.ancestors) == len(w.stack) {
			w.enclose(expr, first)
			return
		}
	}
}

// enclose makes expr one early form that holds the events from first on, unless expr is itself the last of them.
func (w *operandOrderWalk) enclose(expr ast.Expr, first int) {
	if len(w.events) > first {
		if last := w.events[len(w.events)-1]; last.node == expr && last.kind != operandOrderRead {
			return
		}
	}

	for _, event := range w.events[first:] {
		event.ancestors[expr] = true
	}

	w.record(expr, operandOrderEarly)
}

// methodValueBoxed reports whether expr is a method value that is converted to the interface target.
func (v *Visitor) methodValueBoxed(expr ast.Expr, target types.Type) bool {
	if _, isTypeParam := types.Unalias(target).(*types.TypeParam); isTypeParam || !types.IsInterface(target) {
		return false
	}

	selector, isSelector := ast.Unparen(expr).(*ast.SelectorExpr)

	if !isSelector {
		return false
	}

	selection := v.info.Selections[selector]
	return selection != nil && selection.Kind() == types.MethodVal
}

// walkBoxedMethodValue visits a method value that is converted to an interface. gc finds its receiver at its place among
// the calls, and panics there where it is nil: in `variadic(i.m, f())` f does not run. For a parameter of the func type it
// finds the receiver after the calls (walk). So what the method value reads belongs to one early form.
func (w *operandOrderWalk) walkBoxedMethodValue(selector ast.Expr) {
	first := len(w.events)
	w.walk(selector)
	readsOperand := false

	for _, event := range w.events[first:] {
		readsOperand = readsOperand || event.kind == operandOrderRead && len(event.ancestors) == len(w.stack)
	}

	if w.boxed == nil {
		w.boxed = map[ast.Expr]bool{}
	}

	w.boxed[selector] = true

	if !readsOperand {
		return
	}

	recorded := false

	for i := first; i < len(w.events); i++ {
		w.events[i].receiverRead = false

		if w.events[i].node == selector && w.events[i].kind != operandOrderRead {
			recorded = true
		} else {
			w.events[i].ancestors[selector] = true
		}
	}

	if !recorded {
		w.record(selector, operandOrderEarly)
	}
}

// walkBound visits a bound of a slice expression. A bare variable is read after the calls, like any other operand:
// `s.text[s.pos-1 : s.scan()]` reads s.pos before the scan and s.text after it.
func (w *operandOrderWalk) walkBound(bound ast.Expr) {
	if _, isVariable := ast.Unparen(bound).(*ast.Ident); isVariable {
		w.walk(bound)
	} else {
		w.walkCopied(bound)
	}
}

// dropSettledBounds removes the copies of slice's own bounds that no call of the slice expression follows: nothing can
// change them before the slice is taken, `s.text[s.start:s.pos]`. first is the index of its bounds' first event.
func (w *operandOrderWalk) dropSettledBounds(slice *ast.SliceExpr, first int) {
	for i := len(w.events) - 1; i >= first && w.events[i].kind != operandOrderCall; i-- {
		node := w.events[i].node

		if w.events[i].kind != operandOrderEarly {
			continue
		}

		for _, bound := range []ast.Expr{slice.Low, slice.High, slice.Max} {
			if bound == nil || ast.Unparen(bound) != node || operandHoldsCall(w.v, node) {
				continue
			}

			for _, event := range w.events[first:i] {
				delete(event.ancestors, node)
			}

			w.events = append(w.events[:i], w.events[i+1:]...)
			break
		}
	}
}

// walkMapEntries visits a map literal entry by entry. gc writes one that holds a call as the statements `m[k] = v`, in
// order, so each entry reads its own operands after its own calls and before the next entry's: `map[int]int{g: f()}`
// stores under the g that f left. What an entry reads last is copied there, in case a later entry's call moves too.
func (w *operandOrderWalk) walkMapEntries(literal *ast.CompositeLit) {
	mapType := types.Unalias(w.v.getExprType(literal)).Underlying().(*types.Map)

	for _, elt := range literal.Elts {
		entry, isKeyValue := elt.(*ast.KeyValueExpr)

		if !isKeyValue {
			w.walk(elt)
			continue
		}

		first := len(w.events)
		w.stack = append(w.stack, entry)
		w.walkMapKey(mapType, entry.Key)
		w.walkTo(entry.Value, mapType.Elem())

		for _, event := range w.events[first:] {
			if event.kind == operandOrderRead && !event.receiverRead && len(event.ancestors) == len(w.stack) {
				w.record(event.node, operandOrderEarly)
			}
		}

		w.stack = w.stack[:len(w.stack)-1]
	}
}

// mapEntryMisordered reports whether an entry of a map literal reads an operand that a later call of the same entry can
// write, which C#'s left to right order would read first.
func (v *Visitor) mapEntryMisordered(literal *ast.CompositeLit) bool {
	entries := &operandOrderWalk{v: v}
	entries.walkMapEntries(literal)

	for i, event := range entries.events {
		if event.kind != operandOrderCall {
			continue
		}

		for _, earlier := range entries.events[:i] {
			if earlier.kind == operandOrderRead && operandAncestorsWithin(earlier.ancestors, event.ancestors) {
				return true
			}
		}
	}

	return false
}

// conversionReadsElements reports whether call converts a slice to an array or to a string, which copies its elements.
func (v *Visitor) conversionReadsElements(call *ast.CallExpr) bool {
	tv, ok := v.info.Types[call.Fun]

	if !ok || !tv.IsType() || len(call.Args) != 1 {
		return false
	}

	if _, fromSlice := types.Unalias(v.getExprType(call.Args[0])).Underlying().(*types.Slice); !fromSlice {
		return false
	}

	switch to := types.Unalias(tv.Type).Underlying().(type) {
	case *types.Array:
		return true
	case *types.Basic:
		return to.Info()&types.IsString != 0
	}

	return false
}

// walkLogical visits an && or || that holds no call: one unit, because its right operand runs only after its left.
func (w *operandOrderWalk) walkLogical(expr *ast.BinaryExpr) {
	operands := &operandOrderWalk{v: w.v}
	operands.walk(expr.X)
	operands.walk(expr.Y)

	if len(operands.events) > 0 {
		w.walkUnit(expr, operandOrderEarly, nil)
	}
}

// walkComparison visits x == y or x != y. gc evaluates both sides, their calls included, and then copies each struct or
// array that is not addressable: `m[k] == f()` reads m[k] after f, and before a call that follows the comparison.
func (w *operandOrderWalk) walkComparison(expr *ast.BinaryExpr) {
	v := w.v
	left, right := v.getExprType(expr.X), v.getExprType(expr.Y)
	first := len(w.events)
	w.stack = append(w.stack, expr)

	var copied []ast.Expr

	operand := func(side ast.Expr, sideType, otherType types.Type) {
		switch {
		case sideType == nil || otherType == nil || operandHoldsTypeParam(sideType):
			w.walk(side)
		case types.IsInterface(otherType) && !types.IsInterface(sideType):
			w.walkTo(side, otherType)
		case operandIsAggregate(sideType) && !v.operandIsAddressable(side):
			start := len(w.events)
			w.walk(side)

			for _, event := range w.events[start:] {
				if event.kind == operandOrderRead && len(event.ancestors) == len(w.stack) {
					copied = append(copied, ast.Unparen(side))
					break
				}
			}
		default:
			w.walk(side)
		}
	}

	operand(expr.X, left, right)
	operand(expr.Y, right, left)

	for _, side := range copied {
		w.record(side, operandOrderEarly)
	}

	w.stack = w.stack[:len(w.stack)-1]

	// Only a comparison that copies a side ends its reads there. The others read their operands with the statement's.
	if len(copied) == 0 {
		for _, event := range w.events[first:] {
			delete(event.ancestors, expr)
		}
	}
}

func operandIsAggregate(t types.Type) bool {
	switch types.Unalias(t).Underlying().(type) {
	case *types.Struct, *types.Array:
		return true
	}

	return false
}

// operandHoldsTypeParam reports whether t's size or layout depends on a type parameter.
func operandHoldsTypeParam(t types.Type) bool {
	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		return operandHoldsTypeParam(u.Underlying())
	case *types.Array:
		return operandHoldsTypeParam(u.Elem())
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if operandHoldsTypeParam(u.Field(i).Type()) {
				return true
			}
		}
	}

	return false
}

// operandIsAddressable is gc's ir.IsAddressable: a map element, a string's byte, a call's result, a conversion and a
// literal are not.
func (v *Visitor) operandIsAddressable(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		_, isVariable := v.info.ObjectOf(e).(*types.Var)
		return isVariable
	case *ast.StarExpr:
		return true
	case *ast.SelectorExpr:
		if v.isPackageQualifier(e.X) {
			_, isVariable := v.info.Uses[e.Sel].(*types.Var)
			return isVariable
		}

		selection := v.info.Selections[e]
		return selection != nil && selection.Kind() == types.FieldVal && (selection.Indirect() || v.operandIsAddressable(e.X))
	case *ast.IndexExpr:
		switch types.Unalias(v.getExprType(e.X)).Underlying().(type) {
		case *types.Slice, *types.Pointer:
			return true
		case *types.Array:
			return v.operandIsAddressable(e.X)
		}
	}

	return false
}

func (v *Visitor) operandSizes() types.Sizes {
	if sizes := types.SizesFor("gc", platformArch(v.options.targetPlatform)); sizes != nil {
		return sizes
	}

	return types.SizesFor("gc", "amd64")
}

// operandBoxesByAddress is the needsaddr result of gc's dataWordFuncName: boxing a t takes the address of a copy, where
// a two, four or eight byte value with no pointer, a string and a slice go to the runtime by value.
func (v *Visitor) operandBoxesByAddress(t types.Type) bool {
	if operandHoldsTypeParam(t) {
		return operandIsAggregate(t)
	}

	sizes := v.operandSizes()
	size, align := sizes.Sizeof(t), sizes.Alignof(t)

	switch {
	case size == 2 && align == 2:
		return false
	case (size == 4 && align == 4 || size == 8 && align == sizes.Alignof(types.Typ[types.Uint64])) && !operandHoldsPointer(t):
		return false
	}

	switch sole := operandSoleComponent(t).Underlying().(type) {
	case *types.Basic:
		return sole.Info()&types.IsString == 0
	case *types.Slice:
		return false
	}

	return true
}

// operandSoleComponent is gc's Type.SoleComponent: the one field or element t consists of, through every level.
func operandSoleComponent(t types.Type) types.Type {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		if u.NumFields() == 1 {
			return operandSoleComponent(u.Field(0).Type())
		}
	case *types.Array:
		if u.Len() == 1 {
			return operandSoleComponent(u.Elem())
		}
	}

	return types.Unalias(t)
}

func operandHoldsPointer(t types.Type) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0 || u.Kind() == types.UnsafePointer
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if operandHoldsPointer(u.Field(i).Type()) {
				return true
			}
		}

		return false
	case *types.Array:
		return u.Len() > 0 && operandHoldsPointer(u.Elem())
	}

	return true
}

// operandAssertEarly reports whether gc copies the result of the type assertion at its place among the calls. It reads an
// assertion to a type one pointer wide (a pointer, a map, a channel, a func, a struct of just one) after them.
func (v *Visitor) operandAssertEarly(expr *ast.TypeAssertExpr) bool {
	if expr.Type == nil {
		return true
	}

	asserted := v.info.TypeOf(expr.Type)

	if asserted == nil || operandHoldsTypeParam(asserted) || types.IsInterface(asserted) {
		return true
	}

	sizes := v.operandSizes()
	return sizes.Sizeof(asserted) != sizes.Sizeof(types.Typ[types.UnsafePointer]) || !operandHoldsPointer(asserted)
}

// walkMapKey visits the key of a map index, read or stored. gc hands the runtime a key by value where the map has a
// four or eight byte or string fast path, and by address elsewhere, so what it copies depends on both types
// (order.go mapKeyTemp, walk.go mapfast).
func (w *operandOrderWalk) walkMapKey(mapType *types.Map, key ast.Expr) {
	v := w.v
	given := v.getExprType(key)

	if given == nil || operandHoldsTypeParam(mapType.Key()) || operandHoldsTypeParam(mapType.Elem()) || operandHoldsTypeParam(given) {
		w.walk(key)
		return
	}

	const mapMaxElemBytes = 128 // internal/abi.MapMaxElemBytes
	sizes := v.operandSizes()
	boxed := types.IsInterface(mapType.Key()) && !types.IsInterface(given)

	if sizes.Sizeof(mapType.Elem()) <= mapMaxElemBytes {
		switch operandKeyAlgorithm(sizes, mapType.Key()) {
		case operandKeyMemory:
			pointer := sizes.Sizeof(types.Typ[types.UnsafePointer])

			if size := sizes.Sizeof(mapType.Key()); size == 4 && (pointer == 4 || !operandHoldsPointer(mapType.Key())) ||
				size == 8 && (pointer == 8 || !operandHoldsPointer(mapType.Key())) {
				if operandIsAggregate(given) {
					w.walkCopied(key)
				} else {
					w.walk(key)
				}

				return
			}
		case operandKeyString:
			if operandIsAggregate(given) {
				w.walkCopied(key)
			} else {
				w.walk(key)
			}

			return
		}
	}

	if boxed || !v.operandIsAddressable(key) {
		w.walkCopied(key)
	} else {
		w.walk(key)
	}
}

type operandKeyClass int

const (
	operandKeyOther  operandKeyClass = iota
	operandKeyMemory                 // compared as plain memory
	operandKeyString                 // a string, or a struct or array of just one
)

// operandKeyAlgorithm is gc's equality class of a comparable type (types.CalcStructSize, CalcArraySize), as far as the
// map fast paths tell classes apart.
func operandKeyAlgorithm(sizes types.Sizes, t types.Type) operandKeyClass {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
			return operandKeyString
		case u.Info()&(types.IsFloat|types.IsComplex) != 0:
			return operandKeyOther
		}

		return operandKeyMemory
	case *types.Pointer, *types.Chan:
		return operandKeyMemory
	case *types.Array:
		element := operandKeyAlgorithm(sizes, u.Elem())

		if u.Len() == 1 || element == operandKeyMemory {
			return element
		}
	case *types.Struct:
		if u.NumFields() == 1 && u.Field(0).Name() != "_" {
			return operandKeyAlgorithm(sizes, u.Field(0).Type())
		}

		total := int64(0)

		for i := 0; i < u.NumFields(); i++ {
			field := u.Field(i)

			if field.Name() == "_" || operandKeyAlgorithm(sizes, field.Type()) != operandKeyMemory {
				return operandKeyOther
			}

			total += sizes.Sizeof(field.Type())
		}

		// A padded struct is not compared as memory.
		if total == sizes.Sizeof(t) {
			return operandKeyMemory
		}
	}

	return operandKeyOther
}

// tupleOperands returns what a statement with count left sides and one right side evaluates on the right: a comma-ok
// form's operands, or the multi-value call, which stays where it is while its arguments' calls move (operandOrderRoot).
func (v *Visitor) tupleOperands(count int, values []ast.Expr) []ast.Expr {
	if operands := commaOkOperands(count, values); operands != nil {
		return operands
	}

	v.operandOrderRoot = ast.Unparen(values[0])
	return values
}

// operandStoreTargets returns the types an assignment's right sides are converted to, one for each left side.
func (v *Visitor) operandStoreTargets(stores []ast.Expr) []types.Type {
	targets := make([]types.Type, len(stores))

	for i, store := range stores {
		targets[i] = v.info.TypeOf(store)
	}

	return targets
}

// operandResultTargets returns the types a return statement's operands are converted to, or nil when they are one call's
// results or the function's signature is not known. A return in a func literal returns the literal's results.
func (v *Visitor) operandResultTargets(statement *ast.ReturnStmt) []types.Type {
	signature := v.currentFuncSignature

	if literal := v.operandReturnLiterals()[statement]; literal != nil {
		signature, _ = v.getExprType(literal).(*types.Signature)
	}

	if signature == nil || signature.Results().Len() != len(statement.Results) {
		return nil
	}

	targets := make([]types.Type, len(statement.Results))

	for i := range targets {
		targets[i] = signature.Results().At(i).Type()
	}

	return targets
}

// operandReturnLiterals returns the func literal that each of the file's return statements returns from. A return of a
// declared function is not among them.
func (v *Visitor) operandReturnLiterals() map[*ast.ReturnStmt]*ast.FuncLit {
	if v.operandLiteralReturns != nil && v.operandLiteralReturnsFile == v.astFile {
		return v.operandLiteralReturns
	}

	literals := map[*ast.ReturnStmt]*ast.FuncLit{}
	v.operandLiteralReturns, v.operandLiteralReturnsFile = literals, v.astFile

	if v.astFile == nil {
		return literals
	}

	// A literal is visited after the one around it, so the innermost literal of a statement is written last.
	ast.Inspect(v.astFile, func(node ast.Node) bool {
		if literal, isLiteral := node.(*ast.FuncLit); isLiteral {
			ast.Inspect(literal.Body, func(inner ast.Node) bool {
				if statement, isReturn := inner.(*ast.ReturnStmt); isReturn {
					literals[statement] = literal
				}

				return true
			})
		}

		return true
	})

	return literals
}

// operandAppendTargets returns the types append's arguments are converted to, or nil for another builtin. A spread hands
// its slice over, and converts nothing.
func (v *Visitor) operandAppendTargets(call *ast.CallExpr) []types.Type {
	ident, isIdent := ast.Unparen(call.Fun).(*ast.Ident)

	if !isIdent || ident.Name != "append" || call.Ellipsis != token.NoPos {
		return nil
	}

	callType := v.getExprType(call)

	if callType == nil {
		return nil
	}

	slice, isSlice := types.Unalias(callType).Underlying().(*types.Slice)

	if !isSlice {
		return nil
	}

	targets := make([]types.Type, len(call.Args))

	for i := 1; i < len(targets); i++ {
		targets[i] = slice.Elem()
	}

	return targets
}

// operandSendTargets returns the types of a send's two operands: the channel converts to nothing, the value to the
// channel's element type.
func (v *Visitor) operandSendTargets(send *ast.SendStmt) []types.Type {
	if channel, isChannel := types.Unalias(v.getExprType(send.Chan)).Underlying().(*types.Chan); isChannel {
		return []types.Type{nil, channel.Elem()}
	}

	return nil
}

// operandIsUnsafeBuiltin reports whether fun names one of package unsafe's functions, which gc builds in place.
func (v *Visitor) operandIsUnsafeBuiltin(fun ast.Expr) bool {
	selector, isSelector := ast.Unparen(fun).(*ast.SelectorExpr)

	if !isSelector {
		return false
	}

	_, isBuiltin := v.info.Uses[selector.Sel].(*types.Builtin)
	return isBuiltin
}

// operandKeyFromBytes reports whether a map key is string(b) for a byte slice b, alone or in a struct or array literal
// (order.go mapKeyReplaceStrConv).
func (v *Visitor) operandKeyFromBytes(key ast.Expr) bool {
	switch e := ast.Unparen(key).(type) {
	case *ast.CallExpr:
		if tv, ok := v.info.Types[e.Fun]; !ok || !tv.IsType() || len(e.Args) != 1 {
			return false
		}

		if basic, isBasic := types.Unalias(v.getExprType(e)).Underlying().(*types.Basic); !isBasic || basic.Info()&types.IsString == 0 {
			return false
		}

		slice, fromSlice := types.Unalias(v.getExprType(e.Args[0])).Underlying().(*types.Slice)

		if !fromSlice {
			return false
		}

		element, isBasic := types.Unalias(slice.Elem()).Underlying().(*types.Basic)
		return isBasic && element.Kind() == types.Uint8
	case *ast.CompositeLit:
		if !operandIsAggregate(v.getExprType(e)) {
			return false
		}

		for _, elt := range e.Elts {
			if kv, isKeyValue := elt.(*ast.KeyValueExpr); isKeyValue {
				elt = kv.Value
			}

			if v.operandKeyFromBytes(elt) {
				return true
			}
		}
	}

	return false
}

// isEqualityComparison reports whether op is == or !=.
func isEqualityComparison(op token.Token) bool {
	return op == token.EQL || op == token.NEQ
}
