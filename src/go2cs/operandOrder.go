// operandOrder.go - Gbtc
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
	"maps"
	"slices"
	"strings"
)

// Go's order for the operands of one statement, as gc implements it: every call and receive the statement holds runs
// first, in lexical order, and the other operands (a variable, a field, a dereference, an element) are read after
// them. C# reads every operand left to right. The two orders differ only where a call can write an operand read
// before it, so only there does the converter change anything: each call or receive, up to the last one that follows
// such an operand, moves in lexical order into a statement prelude (`var evalᴛ1 = ᐸꟷ(kc);`) and the operands stay where
// they are (`readWith(pp, evalᴛ1)`). docs/DESIGN-operand-order.md has the design and its limits.
//
// gc orders more than calls. Some EARLY forms run at their lexical place among the calls, reading their operands then:
// the builtins from len to copy, a conversion from a string to a slice, a slice expression, an && or ||, a map literal,
// most type assertions, and what gc copies because of how it lowers the expression around it (operandCopies.go). An early
// form never triggers a hoist; when a later call moves ahead of it, it moves too, in order, as its own temp. An && or ||
// that holds a call, and a map literal that holds one, are one ordered call: the first so its short circuit stands, the
// second because gc evaluates its elements in place.
//
// &T{...} evaluates the literal's elements like any other operands; any other &x evaluates only what locates x (an
// index, a pointer), as the left side of an assignment does.
//
// What is never hoisted, and what a call never reorders:
//   - an operand of && or ||, which runs only after the left one: an && or || that holds a call moves whole or not
//     at all, except that a multi-value spread in its left operand opens it, so the calls before the spread move and
//     the right operand stays one conditional unit (operandOrderPlan);
//   - an element of a map literal, which moves with its literal, except that a multi-value spread in it opens it;
//   - a func literal's body, which is another function;
//   - a multi-value call, and the whole right side of a, b = f() or of a comma-ok form. Where a target reads what the
//     right side can write, its results go into tuple temps ahead of the assignment (tupleResultsComeFirst).
//
// A fail-safe backs the walk (operandOrderCovers): a statement holding a call, receive or early form before its last
// hoist that the walk did not record keeps C#'s order, so a form the walk does not know never reorders two calls.

type operandOrderKind int

const (
	operandOrderRead  operandOrderKind = iota // a read of an operand a call can write
	operandOrderCall                          // a call or receive: it runs before the plain operands
	operandOrderEarly                         // an early form: ordered among the calls, but never a reason to hoist
)

// operandOrderEvent is one step of a statement's evaluation, in Go's lexical order.
type operandOrderEvent struct {
	node      ast.Expr
	kind      operandOrderKind
	ancestors map[ast.Expr]bool // the calls and early forms whose operands hold this event: it runs with them

	// receiverRead marks the read of a method value's receiver that runs nothing: gc reads it after the statement's
	// calls, so it moves a later call that can write it in every form, a condition's prefix and an opened && included.
	receiverRead bool
}

type operandOrderWalk struct {
	v      *Visitor
	stack  []ast.Expr
	events []operandOrderEvent

	// copies are the method values whose receiver is copied ahead of the statement (methodValueCopies): each is one
	// early form holding its receiver.
	copies map[ast.Expr]bool

	// boxed are the method values that become an interface value (walkBoxedMethodValue).
	boxed map[ast.Expr]bool

	// spreads, when set, opens the ordered units that hold one of these spreads where it always runs (operandOrderPlan):
	// an && or || whose left operand holds it, and a map literal. Their calls become events, so what Go runs before the
	// spread can move ahead of it; an && or || keeps its right operand as one conditional unit, which never moves alone.
	spreads     map[ast.Expr]bool
	conditional map[ast.Expr]bool

	// whole, when set, keeps each opened unit a unit: its events show, without its reads, and run with it unless a spread
	// it holds follows them (runsWithUnit). The walk of a statement that a read orders is one, since the unit moves there.
	whole map[ast.Expr]bool

	// early holds the callees read at their place among the calls (earlyCallee), until the walk reaches them.
	early map[ast.Expr]bool
}

// holdsSpread reports whether expr holds one of the walk's spreads, outside func literals.
func (w *operandOrderWalk) holdsSpread(expr ast.Expr) bool {
	if w.spreads == nil {
		return false
	}

	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		if found {
			return false
		}

		if _, isFuncLit := node.(*ast.FuncLit); isFuncLit {
			return false
		}

		if e, isExpr := node.(ast.Expr); isExpr && w.spreads[e] {
			found = true
		}

		return !found
	})

	return found
}

// hasSpreadAfter reports whether one of the walk's spreads stands after expr in the statement.
func (w *operandOrderWalk) hasSpreadAfter(expr ast.Expr) bool {
	for spread := range w.spreads {
		if spread.Pos() >= expr.End() {
			return true
		}
	}

	return false
}

// walkWhole visits the operands of an ordered unit that holds a spread and records the unit, a call: visit's events are
// inside it. What the unit reads it reads at its own place, as gc evaluates it, so its reads order nothing in the statement.
func (w *operandOrderWalk) walkWhole(unit ast.Expr, visit func()) {
	first := len(w.events)
	w.stack = append(w.stack, unit)
	visit()
	w.stack = w.stack[:len(w.stack)-1]

	kept := w.events[:first]

	for _, event := range w.events[first:] {
		if event.kind != operandOrderRead {
			kept = append(kept, event)
		}
	}

	w.events = kept
	w.whole[unit] = true
	w.record(unit, operandOrderCall)
}

func (w *operandOrderWalk) record(node ast.Expr, kind operandOrderKind) {
	ancestors := make(map[ast.Expr]bool, len(w.stack))

	for _, ancestor := range w.stack {
		ancestors[ancestor] = true
	}

	w.events = append(w.events, operandOrderEvent{node: node, kind: kind, ancestors: ancestors})
}

// read records node when it is an operand a call can write (operandIsMutable).
func (w *operandOrderWalk) read(node ast.Expr) {
	if w.v.operandIsMutable(node) {
		w.record(node, operandOrderRead)
	}
}

// walkUnit visits the operands of a call or an early form, then records the unit itself: its operands are evaluated
// when it runs. targets are the types its operands are assigned to, where known, for the boxed early form.
func (w *operandOrderWalk) walkUnit(unit ast.Expr, kind operandOrderKind, targets []types.Type, operands ...ast.Expr) {
	w.stack = append(w.stack, unit)

	for i, operand := range operands {
		var target types.Type

		if i < len(targets) {
			target = targets[i]
		}

		w.walkTo(operand, target)
	}

	w.stack = w.stack[:len(w.stack)-1]
	w.record(unit, kind)
}

// walkTo visits expr, assigned to target (nil when not known): a value boxed to an interface there is an early form
// when gc reads it at its place (operandBoxedEarly).
func (w *operandOrderWalk) walkTo(expr ast.Expr, target types.Type) {
	if target != nil && w.v.methodValueBoxed(expr, target) {
		w.walkBoxedMethodValue(ast.Unparen(expr))
		return
	}

	if target != nil && w.v.operandBoxedEarly(expr, target) {
		// `&x`, a function's name and a conversion of either move nothing unless they read an operand a call can write
		// (`&s[i]`, a func variable).
		switch types.Unalias(w.v.getExprType(expr)).Underlying().(type) {
		case *types.Pointer, *types.Signature, *types.Map, *types.Chan:
			if !isAddressOfLiteral(expr) {
				w.walkCopied(expr)
				return
			}
		}

		first := len(w.events)
		w.walk(expr)
		w.enclose(ast.Unparen(expr), first)
		return
	}

	w.walk(expr)
}

// isAddressOfLiteral reports whether expr is &T{...}.
func isAddressOfLiteral(expr ast.Expr) bool {
	address, isUnary := ast.Unparen(expr).(*ast.UnaryExpr)

	if !isUnary || address.Op != token.AND {
		return false
	}

	_, isLiteral := ast.Unparen(address.X).(*ast.CompositeLit)
	return isLiteral
}

// walk visits expr in evaluation order.
func (w *operandOrderWalk) walk(expr ast.Expr) {
	v := w.v

	if w.early[expr] {
		delete(w.early, expr)
		w.walkUnit(expr, operandOrderEarly, nil, expr)
		return
	}

	// A constant reads nothing and runs nothing: len("abc") and min(1, 2) stay where they are.
	if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
		return
	}

	switch e := expr.(type) {
	case nil:
	case *ast.ParenExpr:
		w.walk(e.X)
	case *ast.FuncLit, *ast.BasicLit:
	case *ast.Ident:
		w.read(e)
	case *ast.CompositeLit:
		literalType := types.Unalias(v.getExprType(e)).Underlying()

		if _, isMap := literalType.(*types.Map); isMap {
			// gc evaluates a map literal's elements in place, at the literal's lexical position among the calls, so the
			// literal is one ordered unit: a call when it holds one, like && and ||, and otherwise an early form when it
			// reads an operand a call can write. Either way it moves whole.
			if operandHoldsCall(v, e) {
				spread := w.holdsSpread(e)

				if (!spread || w.whole != nil) && v.mapEntryMisordered(e) {
					w.walkMapEntries(e)
					return
				}

				if !spread {
					w.walkUnit(e, operandOrderCall, nil)
					return
				}

				// Opened for a spread: the elements are ordinary events, in place, so what precedes the spread moves.
				elements := func() {
					for _, elt := range e.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							w.walk(kv.Key)
							w.walkTo(kv.Value, literalType.(*types.Map).Elem())
						} else {
							w.walk(elt)
						}
					}
				}

				if w.whole != nil {
					w.walkWhole(e, elements)
				} else {
					elements()
				}

				return
			}

			elements := &operandOrderWalk{v: v}

			for _, elt := range e.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					elements.walk(kv.Key)
					elements.walk(kv.Value)
				} else {
					elements.walk(elt)
				}
			}

			if len(elements.events) > 0 {
				w.walkUnit(e, operandOrderEarly, nil)
			}

			return
		}

		for i, elt := range e.Elts {
			var target types.Type

			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value

				if structType, isStruct := literalType.(*types.Struct); isStruct {
					if key, isIdent := kv.Key.(*ast.Ident); isIdent {
						for j := 0; j < structType.NumFields(); j++ {
							if structType.Field(j).Name() == key.Name {
								target = structType.Field(j).Type()
							}
						}
					}
				}
			} else if structType, isStruct := literalType.(*types.Struct); isStruct && i < structType.NumFields() {
				target = structType.Field(i).Type()
			}

			switch container := literalType.(type) {
			case *types.Slice:
				target = container.Elem()
			case *types.Array:
				target = container.Elem()
			}

			w.walkTo(elt, target)
		}
	case *ast.BinaryExpr:
		if e.Op == token.LAND || e.Op == token.LOR {
			// One ordered unit when it holds a call: its right operand runs only after its left, so it moves whole.
			if operandHoldsCall(v, e) {
				if !w.holdsSpread(e.X) {
					w.walkUnit(e, operandOrderCall, nil)
					return
				}

				// Opened for a spread in its left operand, which always runs: the left operand's events are the
				// statement's, and the right operand is one conditional unit after them. With another spread further
				// on, the right operand has to run ahead of that one, and only as part of the whole: the && or || stays a
				// unit, and what Go runs before the spread it holds moves out of it (runsWithUnit).
				operands := func() {
					w.walk(e.X)

					if operandHoldsCall(v, e.Y) {
						if w.conditional == nil {
							w.conditional = map[ast.Expr]bool{}
						}

						w.conditional[e.Y] = true
						w.walkUnit(e.Y, operandOrderCall, nil)
					} else {
						w.walk(e.Y)
					}
				}

				if w.whole != nil {
					w.walkWhole(e, operands)
				} else if w.hasSpreadAfter(e) {
					w.stack = append(w.stack, e)
					operands()
					w.stack = w.stack[:len(w.stack)-1]
					w.record(e, operandOrderCall)
				} else {
					operands()
				}

				return
			}

			w.walkLogical(e)
			return
		}

		if isEqualityComparison(e.Op) {
			w.walkComparison(e)
			return
		}

		w.walk(e.X)
		w.walk(e.Y)

		if v.arithmeticCanPanic(e) {
			w.record(e, operandOrderRead)
		}
	case *ast.UnaryExpr:
		switch e.Op {
		case token.ARROW:
			w.walkUnit(e, operandOrderCall, nil, e.X)
		case token.AND:
			// &T{...} evaluates the literal's elements; any other &x evaluates only what locates x (an index, a
			// pointer), as an assignment's left side does, and reads nothing at x itself.
			if literal, isLiteral := ast.Unparen(e.X).(*ast.CompositeLit); isLiteral {
				w.walk(literal)
			} else {
				w.walkStore(e.X)

				if v.addressCanPanic(e.X) {
					w.record(e, operandOrderRead)
				}
			}
		default:
			w.walk(e.X)
		}
	case *ast.SliceExpr:
		w.stack = append(w.stack, e)
		w.walk(e.X)
		first := len(w.events)
		w.walkBound(e.Low)
		w.walkBound(e.High)
		w.walkBound(e.Max)
		w.dropSettledBounds(e, first)
		w.stack = w.stack[:len(w.stack)-1]
		w.record(e, operandOrderEarly)
	case *ast.IndexExpr:
		if v.operandMapIndexByBytes(e) {
			w.walkUnit(e, operandOrderEarly, nil, e.X, e.Index)
			return
		}

		if mapType, isMap := types.Unalias(v.getExprType(e.X)).Underlying().(*types.Map); isMap {
			w.walk(e.X)
			w.walkMapKey(mapType, e.Index)
			w.read(e)
			return
		}

		if operandHoldsCall(v, e) || operandHoldsParts(v, e) {
			w.walk(e.X)
			w.walk(e.Index)
		}

		// An index of a string or an array that is only known at run time can panic, and gc does that after the calls too.
		if v.operandIsMutable(e) || v.indexCanPanic(e) {
			w.record(e, operandOrderRead)
		}
	case *ast.StarExpr, *ast.SelectorExpr:
		// A method value whose receiver is copied ahead of the statement is evaluated where Go evaluates it, among the
		// calls, as one early form holding its receiver (methodValueCopies). A receiver that runs nothing (a variable, a
		// field, an element) is read as gc reads any other operand, after the statement's calls: its reads stand outside
		// the unit, so a later call that can write the receiver moves ahead of the copy, `use3(0, c.Get, c.Inc())`
		// binds the incremented c.
		if selector, isSelector := e.(*ast.SelectorExpr); isSelector && w.copies[selector] && !v.methodValueBindsLate(selector) {
			first := len(w.events)
			w.walkUnit(selector, operandOrderEarly, nil, selector.X)
			receiver := w.events[first : len(w.events)-1]
			runsNothing := true

			for _, event := range receiver {
				runsNothing = runsNothing && event.kind == operandOrderRead
			}

			if runsNothing {
				for j := first; j < len(w.events)-1; j++ {
					delete(w.events[j].ancestors, selector)
					w.events[j].receiverRead = true
				}

				// A value method through a pointer copies the pointee (`var recvʗ1 = ~e;`), which any call can write,
				// though the pointer variable itself is a plain local no call writes: its read stands for the pointee.
				if selection := v.info.Selections[selector]; selection != nil && len(receiver) == 0 &&
					methodValueCopiesPointee(selection, v.info.TypeOf(selector.X)) {
					w.record(selector.X, operandOrderRead)
					w.events[len(w.events)-1].receiverRead = true
					last := len(w.events) - 1
					w.events[last-1], w.events[last] = w.events[last], w.events[last-1]
				}
			}

			return
		}

		// The address that a pointer method's value binds, and the value that a value method's copies from what a call
		// returns, gc finds after the statement's calls.
		if selector, isSelector := e.(*ast.SelectorExpr); isSelector && v.methodValueBindsLate(selector) {
			if v.operandReceiverAddressed(selector) {
				w.walkStore(selector.X)
			} else {
				w.walk(selector.X)
			}

			w.record(selector, operandOrderRead)
			w.events[len(w.events)-1].receiverRead = true
			return
		}

		// A method value that binds its receiver without a copy, an interface or a pointer (`i.Get`, `p.Get`), reads
		// that receiver as gc reads any other operand, after the statement's calls; the delegate binds it where C#
		// evaluates it, so a later call that can write it moves ahead: `use3(0, i.Get, reset())` binds the new i.
		if selector, isSelector := e.(*ast.SelectorExpr); isSelector && !operandHoldsCall(v, selector.X) && !operandHoldsParts(v, selector.X) {
			if selection := v.info.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
				if recvType := v.info.TypeOf(selector.X); recvType != nil && (types.IsInterface(recvType) || isPointerUnderlying(recvType)) {
					// A value method through a pointer (`e.Get`, e a *C) copies the pointee, which any call can write,
					// so its read is recorded whatever the pointer variable is.
					if methodValueCopiesPointee(selection, recvType) {
						w.record(selector.X, operandOrderRead)
						w.events[len(w.events)-1].receiverRead = true
					} else if types.IsInterface(recvType) || w.v.operandIsMutable(selector.X) {
						w.record(selector.X, operandOrderRead)
						w.events[len(w.events)-1].receiverRead = true
					}

					return
				}
			}
		}

		if !operandHoldsCall(v, e) && !operandHoldsParts(v, e) {
			w.read(e)
			return
		}

		switch e := e.(type) {
		case *ast.StarExpr:
			w.walk(e.X)
		case *ast.SelectorExpr:
			w.walk(e.X)
		}

		w.read(e)
	case *ast.TypeAssertExpr:
		if v.operandAssertEarly(e) {
			w.walkUnit(e, operandOrderEarly, nil, e.X)
		} else {
			w.walk(e.X)
		}
	case *ast.CallExpr:
		switch v.operandCallKind(e) {
		case operandCallEarly:
			w.walkUnit(e, operandOrderEarly, v.operandAppendTargets(e), e.Args...)
		case operandCallTransparent:
			if tv, ok := v.info.Types[e.Fun]; ok && tv.IsType() && len(e.Args) == 1 {
				w.walkTo(e.Args[0], tv.Type)

				// The elements are read with the conversion, and any call can write them, whatever holds the slice.
				if v.conversionReadsElements(e) {
					w.record(e, operandOrderRead)
				}

				return
			}

			for _, arg := range e.Args {
				w.walk(arg)
			}
		default:
			operands := append([]ast.Expr{}, e.Args...)
			targets := v.operandParamTypes(e)

			w.setEarlyCallee(e)

			if w.early[e.Fun] {
				operands = append([]ast.Expr{e.Fun}, operands...)
				targets = append([]types.Type{nil}, targets...)
			} else if selector, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr); ok && !v.isPackageQualifier(selector.X) {
				// gc finds the receiver after the calls among the arguments, and panics there.
				findsLate := v.receiverPathCanPanic(selector) &&
					slices.ContainsFunc(e.Args, func(arg ast.Expr) bool { return operandHoldsCall(v, arg) })

				if v.operandReceiverAddressed(selector) {
					// A pointer method called on a value takes the value's address, which reads nothing a call can
					// change: only what locates the value (an index, a pointer) is evaluated, as for an assignment.
					w.stack = append(w.stack, e)
					w.walkStore(selector.X)
					w.stack = w.stack[:len(w.stack)-1]
				} else if !findsLate {
					operands = append([]ast.Expr{selector.X}, operands...)
					targets = append([]types.Type{nil}, targets...)
				} else {
					w.stack = append(w.stack, e)
					w.walk(selector.X)
					w.stack = w.stack[:len(w.stack)-1]
				}

				if findsLate {
					w.stack = append(w.stack, e)
					w.record(selector.X, operandOrderRead)
					w.stack = w.stack[:len(w.stack)-1]
				}
			} else if _, isIdent := ast.Unparen(e.Fun).(*ast.Ident); !isIdent {
				operands = append([]ast.Expr{e.Fun}, operands...)
				targets = append([]types.Type{nil}, targets...)
			}

			w.walkUnit(e, operandOrderCall, targets, operands...)
		}
	}
}

// operandReceiverAddressed reports whether the method call through selector takes its operand's address: a pointer
// method called on a value that is not a pointer.
func (v *Visitor) operandReceiverAddressed(selector *ast.SelectorExpr) bool {
	selection, ok := v.info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal {
		return false
	}

	signature, ok := selection.Obj().Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	if _, pointerRecv := types.Unalias(signature.Recv().Type()).(*types.Pointer); !pointerRecv {
		return false
	}

	operandType := v.getExprType(selector.X)

	if operandType == nil || types.IsInterface(operandType) {
		return false
	}

	_, pointerOperand := types.Unalias(operandType).Underlying().(*types.Pointer)
	return !pointerOperand
}

// operandParamTypes returns the parameter type each argument of call is assigned to, in argument order, or nil when
// the call's signature is not known.
func (v *Visitor) operandParamTypes(call *ast.CallExpr) []types.Type {
	signature, ok := types.Unalias(v.getExprType(call.Fun)).Underlying().(*types.Signature)

	if !ok {
		return nil
	}

	params := signature.Params()
	targets := make([]types.Type, len(call.Args))

	for i := range call.Args {
		switch {
		case signature.Variadic() && i >= params.Len()-1 && call.Ellipsis == token.NoPos:
			if variadic, isSlice := params.At(params.Len() - 1).Type().(*types.Slice); isSlice {
				targets[i] = variadic.Elem()
			}
		case i < params.Len():
			targets[i] = params.At(i).Type()
		}
	}

	return targets
}

// operandBoxedEarly reports whether expr, assigned to target, is a value gc boxes to an interface at its place among
// the calls: one that is not addressable and that it boxes by address, such as a bool, a byte, a complex, a pointer, a
// struct or an array. An addressable value, and an int, a float or a string, is read after the calls.
func (v *Visitor) operandBoxedEarly(expr ast.Expr, target types.Type) bool {
	if _, isTypeParam := types.Unalias(target).(*types.TypeParam); isTypeParam || !types.IsInterface(target) {
		return false
	}

	expr = ast.Unparen(expr)

	if tv, ok := v.info.Types[expr]; !ok || tv.Value != nil || tv.IsNil() || tv.Type == nil || !tv.IsValue() {
		return false
	}

	switch e := expr.(type) {
	case *ast.FuncLit:
		return false
	case *ast.SelectorExpr:
		// A method value has its own order (walkBoxedMethodValue).
		if selection := v.info.Selections[e]; selection != nil && selection.Kind() != types.FieldVal {
			return false
		}
	}

	valueType := v.getExprType(expr)

	if _, isTuple := valueType.(*types.Tuple); isTuple || valueType == nil || types.IsInterface(valueType) {
		return false
	}

	return !v.operandIsAddressable(expr) && v.operandBoxesByAddress(valueType)
}

// operandMapIndexByBytes reports whether expr is a map index whose key is string(b) for a byte slice b, which gc reads
// at its place among the calls, with no copy of the key.
func (v *Visitor) operandMapIndexByBytes(expr *ast.IndexExpr) bool {
	if _, isMap := types.Unalias(v.getExprType(expr.X)).Underlying().(*types.Map); !isMap {
		return false
	}

	return v.operandKeyFromBytes(expr.Index)
}

// walkUpdated visits the target of `x op= y` or `x++`, which the statement reads and stores. gc marks a map element there as
// assigned, so its key string(b) is an ordinary operand and not the lookup it reads in place: that lookup was an early form,
// and `m[string(b)] += f(g())` added to the temp it moved to and stored nothing.
func (w *operandOrderWalk) walkUpdated(expr ast.Expr) {
	if index, isIndex := ast.Unparen(expr).(*ast.IndexExpr); isIndex && w.v.operandMapIndexByBytes(index) {
		w.walk(index.X)
		w.walkMapKey(types.Unalias(w.v.getExprType(index.X)).Underlying().(*types.Map), index.Index)
		w.read(index)
		return
	}

	w.walk(expr)
}

// walkStore visits the left side of an assignment: what it evaluates to find the place it stores into.
func (w *operandOrderWalk) walkStore(expr ast.Expr) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		w.walkStore(e.X)
	case *ast.IndexExpr:
		if _, isArray := types.Unalias(w.v.getExprType(e.X)).Underlying().(*types.Array); isArray {
			w.walkStore(e.X)
		} else {
			w.walk(e.X)
		}

		if mapType, isMap := types.Unalias(w.v.getExprType(e.X)).Underlying().(*types.Map); isMap {
			w.walkMapKey(mapType, e.Index)
		} else {
			w.walk(e.Index)
		}
	case *ast.StarExpr:
		w.walk(e.X)
	case *ast.SelectorExpr:
		if _, isPointer := types.Unalias(w.v.getExprType(e.X)).Underlying().(*types.Pointer); isPointer {
			w.walk(e.X)
		} else if !w.v.isPackageQualifier(e.X) {
			w.walkStore(e.X)
		}
	case *ast.CallExpr, *ast.TypeAssertExpr, *ast.CompositeLit, *ast.UnaryExpr:
		// No place but a value: mk().m(f()) reaches m through a pointer that mk's result embeds, and mk runs first.
		w.walk(e)
	}
}

type operandCallClass int

const (
	operandCallHoistable   operandCallClass = iota // a call or method call: it runs before the plain operands
	operandCallTransparent                         // a conversion or builtin: its operands belong to the statement
	operandCallEarly                               // an early builtin or conversion: ordered among the calls
)

func (v *Visitor) operandCallKind(call *ast.CallExpr) operandCallClass {
	if tv, ok := v.info.Types[call.Fun]; ok && tv.IsType() {
		if len(call.Args) == 1 {
			from := types.Unalias(v.getExprType(call.Args[0])).Underlying()

			switch types.Unalias(tv.Type).Underlying().(type) {
			case *types.Slice:
				// []byte(s) and []rune(s) from a string copy it where they stand.
				if basic, isBasic := from.(*types.Basic); isBasic && basic.Info()&types.IsString != 0 {
					return operandCallEarly
				}
			}
		}

		return operandCallTransparent
	}

	if v.operandIsUnsafeBuiltin(call.Fun) {
		return operandCallTransparent
	}

	if ident, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if builtin, isBuiltin := v.info.Uses[ident].(*types.Builtin); isBuiltin {
			switch builtin.Name() {
			case "len", "cap", "append", "min", "max", "make", "real", "imag", "complex", "copy":
				return operandCallEarly
			case "new":
				// new(x) of a value (Go 1.26) copies it where it stands.
				if len(call.Args) == 1 && !v.info.Types[call.Args[0]].IsType() {
					return operandCallEarly
				}
			}

			return operandCallTransparent
		}
	}

	return operandCallHoistable
}

func (v *Visitor) isPackageQualifier(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)

	if !ok {
		return false
	}

	_, isPackage := v.info.Uses[ident].(*types.PkgName)
	return isPackage
}

// operandHoldsCall reports whether evaluating expr runs a call or receive, or an early form.
func operandHoldsCall(v *Visitor, expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		if found {
			return false
		}

		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.UnaryExpr:
			found = n.Op == token.ARROW
		case *ast.CallExpr:
			found = v.operandCallKind(n) != operandCallTransparent
		case *ast.SliceExpr:
			found = true
		case *ast.TypeAssertExpr:
			found = v.operandAssertEarly(n)
		case *ast.IndexExpr:
			found = v.operandMapIndexByBytes(n)
		}

		return !found
	})

	return found
}

// arithmeticCanPanic reports whether expr divides by an integer, or shifts by a signed one, that is only known at run
// time. gc runs the statement's calls and then panics, so the expression orders a later call as a read of a variable does.
func (v *Visitor) arithmeticCanPanic(expr *ast.BinaryExpr) bool {
	var operand ast.Expr
	var excluded types.BasicInfo

	switch expr.Op {
	case token.QUO, token.REM:
		operand, excluded = expr.Y, types.IsFloat|types.IsComplex
	case token.SHL, token.SHR:
		// A count masked with a constant, n & 15, is never negative.
		if mask, isBinary := ast.Unparen(expr.Y).(*ast.BinaryExpr); isBinary && mask.Op == token.AND {
			if _, bounded := v.shiftCountUpperBound(mask); bounded {
				return false
			}
		}

		operand, excluded = expr.Y, types.IsUnsigned
	default:
		return false
	}

	if tv, ok := v.info.Types[operand]; !ok || tv.Value != nil {
		return false
	}

	basic, isBasic := v.getExprType(operand).Underlying().(*types.Basic)

	return !isBasic || basic.Info()&excluded == 0
}

// indexCanPanic reports whether expr indexes a string or an array at an index that is only known at run time. An element of
// a slice, or of an array behind a pointer, is a read that a call can write in any case (operandIsMutable).
func (v *Visitor) indexCanPanic(expr *ast.IndexExpr) bool {
	switch types.Unalias(v.getExprType(expr.X)).Underlying().(type) {
	case *types.Array, *types.Basic:
		tv, ok := v.info.Types[expr.Index]
		return ok && tv.Value == nil
	}

	return false
}

// operandHoldsParts reports whether expr holds a form with operands of its own, a composite literal or a map index whose
// key gc may copy: an element or a field read through one (map[K]V{k: g}[k], m[g+1].f) is walked rather than read whole.
func operandHoldsParts(v *Visitor, expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CompositeLit:
			found = true
		case *ast.IndexExpr:
			if baseType := v.getExprType(n.X); baseType != nil {
				_, isMap := types.Unalias(baseType).Underlying().(*types.Map)
				found = found || isMap
			}
		}

		return !found
	})

	return found
}

// operandIsMutable is the predicate: reading expr can observe a write made by a call of the same statement. A plain
// local is never such an operand, because no call can write it, which is why it is left out (the reason is that the
// write is unobservable, not that it is unreached). The operands that are:
//   - a package-level variable;
//   - a local variable, parameter or result whose address is taken, or that a func literal captures and something
//     writes after its declaration (operandOrderSharedLocals);
//   - a dereference, a field reached through a pointer, and an element of a slice, a map or an array behind a pointer;
//   - a field or an array element, or a slice or string index, of an operand that is itself mutable.
func (v *Visitor) operandIsMutable(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return v.operandIsMutable(e.X)
	case *ast.Ident:
		variable, ok := v.info.Uses[e].(*types.Var)

		if !ok || variable.IsField() {
			return false
		}

		if variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() {
			return true
		}

		return v.operandOrderSharedLocals()[variable]
	case *ast.StarExpr:
		return true
	case *ast.SelectorExpr:
		if v.isPackageQualifier(e.X) {
			variable, ok := v.info.Uses[e.Sel].(*types.Var)
			return ok && !variable.IsField()
		}

		selection, ok := v.info.Selections[e]

		if !ok || selection.Kind() != types.FieldVal {
			return false
		}

		if selection.Indirect() {
			return true
		}

		return v.operandIsMutable(e.X)
	case *ast.IndexExpr:
		// An element of a literal is no call's to write: only its index can be.
		if _, isLiteral := ast.Unparen(e.X).(*ast.CompositeLit); isLiteral {
			return v.operandIsMutable(e.Index)
		}

		switch base := types.Unalias(v.getExprType(e.X)).Underlying().(type) {
		case *types.Slice, *types.Map:
			return true
		case *types.Pointer:
			return true
		case *types.Array, *types.Basic:
			_ = base
			return v.operandIsMutable(e.X) || v.operandIsMutable(e.Index)
		}

		return false
	case *ast.SliceExpr:
		return v.operandIsMutable(e.X) || v.operandIsMutable(e.Low) || v.operandIsMutable(e.High) ||
			v.operandIsMutable(e.Max)
	case *ast.CallExpr:
		return v.conversionReadsElements(e)
	}

	return false
}

// operandOrderSharedLocals returns the file's local variables a call can write: those whose address is taken,
// explicitly or by a pointer-method call or a slice of an array, and those a func literal captures that are also
// written after their declaration. Where the write stands does not matter: a goroutine reads one made outside its
// literal once a channel says it is done. A captured variable that nothing writes holds one value for its whole life,
// so every order reads the same.
func (v *Visitor) operandOrderSharedLocals() map[*types.Var]bool {
	if v.operandSharedLocals != nil && v.operandSharedLocalsFile == v.astFile {
		return v.operandSharedLocals
	}

	shared, captured, written := map[*types.Var]bool{}, map[*types.Var]bool{}, map[*types.Var]bool{}
	v.operandSharedLocals, v.operandSharedLocalsFile = shared, v.astFile

	if v.astFile == nil {
		return shared
	}

	local := func(ident *ast.Ident) *types.Var {
		variable, ok := v.info.ObjectOf(ident).(*types.Var)

		if !ok || variable.IsField() || variable.Pkg() == nil || variable.Parent() == variable.Pkg().Scope() {
			return nil
		}

		return variable
	}

	var root func(expr ast.Expr) *ast.Ident

	root = func(expr ast.Expr) *ast.Ident {
		switch e := expr.(type) {
		case *ast.Ident:
			return e
		case *ast.ParenExpr:
			return root(e.X)
		case *ast.SelectorExpr:
			if selection, ok := v.info.Selections[e]; ok && selection.Kind() == types.FieldVal && !selection.Indirect() {
				return root(e.X)
			}
		case *ast.IndexExpr:
			if _, isArray := types.Unalias(v.getExprType(e.X)).Underlying().(*types.Array); isArray {
				return root(e.X)
			}
		}

		return nil
	}

	mark := func(expr ast.Expr) {
		if ident := root(expr); ident != nil {
			if variable := local(ident); variable != nil {
				shared[variable] = true
			}
		}
	}

	// store records the local a store to target writes: the variable itself, or one holding the field or the array
	// element. An index whose operand is of a type parameter counts as an array's.
	store := func(target ast.Expr) {
		for target != nil {
			switch e := ast.Unparen(target).(type) {
			case *ast.Ident:
				if variable := local(e); variable != nil && v.info.Defs[e] == nil {
					written[variable] = true
				}

				return
			case *ast.SelectorExpr:
				if selection, ok := v.info.Selections[e]; !ok || selection.Indirect() {
					return
				}

				target = e.X
			case *ast.IndexExpr:
				switch types.Unalias(v.getExprType(e.X)).Underlying().(type) {
				case *types.Slice, *types.Map, *types.Pointer:
					return
				}

				target = e.X
			default:
				return
			}
		}
	}

	// results records the named results of a function: its return statements write them.
	results := func(signature *ast.FuncType) {
		if signature.Results == nil {
			return
		}

		for _, field := range signature.Results.List {
			for _, name := range field.Names {
				if variable := local(name); variable != nil {
					written[variable] = true
				}
			}
		}
	}

	ast.Inspect(v.astFile, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncDecl:
			results(n.Type)
		case *ast.FuncLit:
			results(n.Type)

			ast.Inspect(n.Body, func(inner ast.Node) bool {
				if ident, ok := inner.(*ast.Ident); ok {
					if variable := local(ident); variable != nil && (variable.Pos() < n.Pos() || variable.Pos() >= n.End()) {
						captured[variable] = true
					}
				}

				return true
			})
		case *ast.AssignStmt:
			for _, target := range n.Lhs {
				store(target)
			}
		case *ast.IncDecStmt:
			store(n.X)
		case *ast.RangeStmt:
			store(n.Key)
			store(n.Value)

			// Before Go 1.22 one variable serves every pass, and each pass writes it.
			if n.Tok == token.DEFINE && v.loopVarsPerLoop(n.Pos()) {
				for _, target := range []ast.Expr{n.Key, n.Value} {
					if ident, ok := target.(*ast.Ident); ok {
						if variable := local(ident); variable != nil {
							written[variable] = true
						}
					}
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				mark(n.X)
			}
		case *ast.SliceExpr:
			if _, isArray := types.Unalias(v.getExprType(n.X)).Underlying().(*types.Array); isArray {
				mark(n.X)
			}
		case *ast.SelectorExpr:
			if selection, ok := v.info.Selections[n]; ok && selection.Kind() == types.MethodVal {
				if signature, ok := selection.Obj().Type().(*types.Signature); ok && signature.Recv() != nil {
					// Only a value operand has its address taken by a pointer-receiver call; a pointer operand is passed
					// as it is, and the variable holding it stays unshared.
					_, pointerRecv := types.Unalias(signature.Recv().Type()).(*types.Pointer)
					_, pointerOperand := types.Unalias(v.getExprType(n.X)).Underlying().(*types.Pointer)

					if pointerRecv && !pointerOperand {
						mark(n.X)
					}
				}
			}
		}

		return true
	})

	for variable := range captured {
		if written[variable] {
			shared[variable] = true
		}
	}

	// The converter's own heap-escape set is not consulted: it also holds variables boxed for reasons no call can
	// observe (a pointer local whose pointee escapes), and the forms above are every way Go code takes a local's
	// address or shares it.
	return shared
}

// operandOrderHoists returns the calls and receives of one statement that move into its prelude, in the order they
// run. stores are the left sides of an assignment and exprs everything else the statement evaluates, in lexical
// order; readStores marks an assignment that also reads its left side (x += f()).
func (v *Visitor) operandOrderHoists(stores []ast.Expr, readStores bool, exprs []ast.Expr) []ast.Expr {
	return v.operandOrderPlan(stores, readStores, exprs, true)
}

// spreadSources returns the multi-value calls of exprs that a call spreads into its parameters (`g()` in `f(g())`),
// outside func literals: the shape convExprList expands, whose results it evaluates ahead of the expression that
// holds them (into a statement prelude, a package-level holder, or the sequencing prefix of an && or || operand).
func (v *Visitor) spreadSources(exprs []ast.Expr) map[ast.Expr]bool {
	var sources map[ast.Expr]bool

	for _, expr := range exprs {
		ast.Inspect(expr, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if v.multiValueSpreadArity(n) >= 2 {
					if sources == nil {
						sources = map[ast.Expr]bool{}
					}

					sources[ast.Unparen(n.Args[0])] = true
				}
			}

			return true
		})
	}

	return sources
}

// methodValueCopies returns the method values in exprs whose receiver the converter copies into a temp declared ahead
// of the statement (hoistReceiverTemp, hoistPointerPromotedReceiver, or the snapshot of an identifier), outside func
// literals. Go evaluates a method value, and so saves its receiver, at its lexical place among the statement's calls;
// the copy runs in the prelude. So the walk records each one as an early form, and the plan takes each as a source:
// what Go runs before it moves ahead of it, `use(h(), mk().Get)` runs h, then mk, and `use(c.Inc(), c.Get)` copies c
// after Inc.
//
// assign is true for an assignment's operands, where a method value written as a whole right-hand side renders through
// the assignment arm (hoistReceiverEvaluation), which copies every receiver kind but an interface one and an address
// binding (assignmentReceiverIsCopied); anywhere else the value-argument arm decides (methodValueReceiverIsCopied).
func (v *Visitor) methodValueCopies(exprs []ast.Expr, assign bool) map[ast.Expr]bool {
	var copies map[ast.Expr]bool

	callees := map[ast.Expr]bool{}
	wholeOperands := map[ast.Expr]bool{}

	if assign {
		for _, expr := range exprs {
			wholeOperands[ast.Unparen(expr)] = true
		}
	}

	for _, expr := range exprs {
		ast.Inspect(expr, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				callees[ast.Unparen(n.Fun)] = true
			case *ast.SelectorExpr:
				if callees[n] {
					return true
				}

				if wholeOperands[n] {
					if !v.assignmentReceiverIsCopied(n) {
						return true
					}
				} else if !v.methodValueReceiverIsCopied(n) {
					return true
				}

				if copies == nil {
					copies = map[ast.Expr]bool{}
				}

				copies[n] = true
			}

			return true
		})
	}

	return copies
}

// methodValueReceiverIsCopied reports whether sel is a method value whose receiver the value-argument arm evaluates
// into a receiver copy rather than in place: a value method, direct or promoted, on any receiver that is not the same
// at every call, any method through a witnessed type parameter (shapeWitnessBoundReceiver), and an interface's method that
// takes or returns a constraint proxy (proxiedInterfaceMethodValue). Any other interface method and a pointer method bind a
// method group over the receiver in place.
func (v *Visitor) methodValueReceiverIsCopied(sel *ast.SelectorExpr) bool {
	selection := v.info.Selections[sel]

	if selection == nil || selection.Kind() != types.MethodVal {
		return false
	}

	if pointerPromotedValuePath(selection) != nil || v.shapeWitnessReceiverCall(sel.X) != "" {
		return true
	}

	if _, proxied := v.interfaceMethodTakesProxy(sel); proxied {
		return true
	}

	if len(selection.Index()) != 1 && !valuePromotedValuePath(selection) {
		return false
	}

	fn, ok := selection.Obj().(*types.Func)

	if !ok {
		return false
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) {
		return false
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
		return false
	}

	return !v.receiverIsSameAtEveryCall(sel.X)
}

// assignmentReceiverIsCopied reports whether sel, a method value that is a whole right-hand side of an assignment, has
// its receiver expression evaluated into a receiver copy by the assignment arm: a pointer-promoted embed copy, the
// receiver of a witnessed type parameter's method (shapeWitnessBoundReceiver), the snapshot of an identifier, or
// hoistReceiverEvaluation's temp for any other receiver not the same at every call. An
// interface method binds a method group in place, but one that takes or returns a constraint proxy is copied
// (proxiedInterfaceMethodValue), and a pointer method over a value receiver binds its address.
func (v *Visitor) assignmentReceiverIsCopied(sel *ast.SelectorExpr) bool {
	selection := v.info.Selections[sel]

	if selection == nil || selection.Kind() != types.MethodVal {
		return false
	}

	if pointerPromotedValuePath(selection) != nil || v.shapeWitnessReceiverCall(sel.X) != "" {
		return true
	}

	if _, proxied := v.interfaceMethodTakesProxy(sel); proxied {
		return true
	}

	fn, ok := selection.Obj().(*types.Func)

	if !ok {
		return false
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) || v.methodValueBindsReceiverAddress(sel) {
		return false
	}

	if v.receiverIsSameAtEveryCall(sel.X) {
		return false
	}

	return len(selection.Index()) == 1 || !v.receiverExprIsAutoDerefdPointee(sel)
}

// operandOrderPlan is operandOrderHoists. readTriggers false plans only for the spreads: a sequencing prefix and a
// package-level initializer move what runs before a spread, and nothing for a read, which needs a statement.
func (v *Visitor) operandOrderPlan(stores []ast.Expr, readStores bool, exprs []ast.Expr, readTriggers bool) []ast.Expr {
	// Taken here, before any operand renders: a statement inside one of them plans its own order.
	call, targets, root := v.operandOrderCall, v.operandOrderTargets, v.operandOrderRoot
	v.operandOrderCall, v.operandOrderTargets, v.operandOrderRoot = nil, nil, nil
	ahead := v.operandOrderAhead
	v.operandOrderAhead = token.NoPos

	walkAll := func(walk *operandOrderWalk) *operandOrderWalk {
		if call != nil {
			walk.setEarlyCallee(call)
		}

		for _, store := range stores {
			if readStores {
				walk.walkUpdated(store)
			} else {
				walk.walkStore(store)
			}
		}

		for i, expr := range exprs {
			if len(targets) == len(exprs) {
				walk.walkTo(expr, targets[i])
			} else {
				walk.walk(expr)
			}
		}

		return walk
	}

	copies := v.methodValueCopies(append(append([]ast.Expr{}, stores...), exprs...), v.operandOrderAssigns)

	// A go or defer statement's own callee is no method value: the statement passes the receiver itself, beside its
	// arguments, so the calls in `defer mk().show(f(g()))` are the statement's and move ahead of the spread as any other.
	// A receiver that runs nothing keeps its reads, which gc makes after the calls.
	if call != nil {
		if selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSelector && copies[selector] && operandHoldsCall(v, selector.X) {
			delete(copies, selector)
		}
	}

	spreads := v.spreadSources(append(append([]ast.Expr{}, stores...), exprs...))

	walk := walkAll(&operandOrderWalk{v: v, spreads: spreads, whole: map[ast.Expr]bool{}, copies: copies})

	// A call must move when a read evaluated before it can see its write: a read whose every enclosing unit also
	// encloses the call. A read inside an earlier call or early form is evaluated when that unit runs, before the call
	// in either order, and a read inside the call itself is its own operand.
	last, previous := -1, -1

	for i, event := range walk.events {
		if event.kind != operandOrderCall || event.node == root {
			continue
		}

		for _, earlier := range walk.events[:i] {
			if earlier.kind == operandOrderRead && (readTriggers || earlier.receiverRead) &&
				operandAncestorsWithin(earlier.ancestors, event.ancestors) {
				previous, last = last, i
				break
			}
		}
	}

	// The pointer of an interface header's store is evaluated ahead of the statement (interfaceHeaderFieldCommits), so what
	// Go runs before it moves too.
	for i, event := range walk.events {
		if event.kind != operandOrderRead && event.node != root && event.node.Pos() < ahead && i > last {
			last = i
		}
	}

	// A spread's results are evaluated ahead of the expression that holds them (convExprList), so every call, receive
	// and early form Go runs before the spread moves ahead of it too, in order: `h() == f(g())` runs h, g, f. An event
	// before the spread is never its ancestor, which the walk records after its operands. The spread itself, and an
	// earlier spread among the moved units, stays where convExprList puts it: a moved unit that holds a spread writes
	// the spread's results into the same prelude as it renders, ahead of itself.
	//
	// A read that moves a call after a spread keeps the spread among the hoists, as before: beginOperandOrder then keeps
	// C#'s order for the whole statement (a named limit, docs/DESIGN-operand-order.md).
	sources := maps.Clone(spreads)

	// A method value's receiver copy is declared ahead of the statement too (methodValueCopies), so what Go runs before
	// the method value moves ahead of it the same way: `use(h(), mk().Get)` runs h, then mk.
	for copied := range copies {
		if sources == nil {
			sources = map[ast.Expr]bool{}
		}

		sources[copied] = true
	}

	// A spread inside an ordered unit (an && or || left operand, a map literal) is evaluated ahead of the statement all
	// the same, so with no read trigger the walk opens those units and what Go runs before the spread moves too:
	// `h() == f(g()) && ok` runs h, g, f. An opened && or || keeps its right operand as one conditional unit, which must
	// never move alone; a plan that would move one keeps the units closed.
	if last < 0 && len(sources) > 0 {
		opened := walkAll(&operandOrderWalk{v: v, spreads: sources, copies: copies})

		if hoists, ok := v.spreadOrderPlan(opened, sources, stores, exprs); ok {
			if copyHoldsHoist(copies, hoists) {
				return nil
			}

			return v.orderWithinHoists(hoists)
		}
	}

	// The last call a read moves can be a spread itself, whose results no temp can hold. The call that takes them is the
	// next event and runs next, so it moves as well, with the spread written ahead of it (dropHeldSpreads). Only where
	// that changes anything: with no other call before the spread and no spread after it, the spread's own place is Go's.
	// Where the call is the statement's own, or its one expression, nothing follows it: it stays, the spread with it.
	if last >= 0 && last+1 < len(walk.events) && spreads[walk.events[last].node] {
		spread, holder := walk.events[last].node, walk.events[last+1].node
		isWhole := holder == root || len(exprs) == 1 && ast.Unparen(exprs[0]) == holder
		hasOthers := false

		for i, event := range walk.events {
			hasOthers = hasOthers || i < last && event.kind != operandOrderRead && !event.ancestors[spread] || i > last && sources[event.node]
		}

		if isWhole {
			last = previous
		} else if hasOthers && walk.events[last].ancestors[holder] {
			last++
		}
	}

	// A receiver copy among the calls a read moves stays a source: it is declared after every hoist in either case,
	// so the calls the read moves land ahead of it (methodValueCopies). So does a later spread: what Go runs before it moves.
	for _, event := range walk.events[:last+1] {
		if !copies[event.node] {
			delete(sources, event.node)
		}
	}

	hoistBoxedCopies(walk, sources, last)
	readLast := last

	for i, event := range walk.events {
		if sources[event.node] && i-1 > last {
			last = i - 1
		}
	}

	hoistBoxedCopies(walk, sources, last)

	// What moves only for a spread moves as whole units: a call inside another moved unit runs when that unit runs, and
	// every event between them in the walk's order lies inside it, so `newHolder().get()` stays one temp. An event inside
	// a spread itself runs as part of it, ahead of its results in either form, so it stays: the receiver of
	// `template.Must(template.New(n).Parse(t))` is not to the left of the spread.
	spreadMoved := map[ast.Expr]bool{}

	for _, event := range walk.events[readLast+1 : last+1] {
		if event.kind != operandOrderRead && !sources[event.node] && !operandEnclosedBy(event.ancestors, sources) {
			spreadMoved[event.node] = true
		}
	}

	var hoists []ast.Expr

	for i, event := range walk.events[:last+1] {
		if event.kind == operandOrderRead || sources[event.node] {
			continue
		}

		// Inside a map literal or an && or || that moves, only what Go runs before a spread moves on its own, and the
		// spread is written with the unit.
		if runsWithUnit(walk.events, i, walk.whole, spreads) || spreads[event.node] && operandEnclosedBy(event.ancestors, walk.whole) {
			continue
		}

		if i > readLast && (runsWithUnit(walk.events, i, spreadMoved, spreads) || runsWithUnit(walk.events, i, sources, spreads)) {
			continue
		}

		hoists = append(hoists, event.node)
	}

	if len(hoists) > 0 && !operandOrderCovers(v, walk.events, hoists, stores, exprs) {
		return nil
	}

	if copyHoldsHoist(copies, hoists) {
		return nil
	}

	return hoists
}

// hoistBoxedCopies takes out of sources each method value that becomes an interface value (walkBoxedMethodValue) and has a
// call after it among the events up to last, which move. The copies of the others are declared after every call that moves.
// gc copies this one before the calls that follow it, so it moves with them, in its turn.
func hoistBoxedCopies(walk *operandOrderWalk, sources map[ast.Expr]bool, last int) {
	followed := false

	for i := last; i >= 0; i-- {
		event := walk.events[i]

		if followed && walk.boxed[event.node] {
			delete(sources, event.node)
		}

		followed = followed || event.kind == operandOrderCall && !operandEnclosedBy(event.ancestors, sources)
	}
}

// copyHoldsHoist reports whether the one call that moves is in a method value's receiver. The receiver's copy is declared
// ahead of the statement and runs that call, which needs no temp of its own.
func copyHoldsHoist(copies map[ast.Expr]bool, hoists []ast.Expr) bool {
	if len(hoists) != 1 {
		return false
	}

	for copied := range copies {
		if copied.Pos() <= hoists[0].Pos() && hoists[0].End() <= copied.End() {
			return true
		}
	}

	return false
}

// spreadOrderPlan is operandOrderPlan's spread trigger over a walk that opened the ordered units holding a spread
// (operandOrderWalk.spreads), when no read moves a call: every call, receive and early form before a spread moves
// ahead of it, in order, as whole units, and nothing inside a spread moves. ok is false when the plan would move an
// opened && or ||'s right operand alone, or a form the walk does not know lies before a hoist: the caller then keeps
// the units closed.
func (v *Visitor) spreadOrderPlan(walk *operandOrderWalk, sources map[ast.Expr]bool, stores, exprs []ast.Expr) (hoists []ast.Expr, ok bool) {
	last := -1

	for i, event := range walk.events {
		if sources[event.node] && i-1 > last {
			last = i - 1
		}
	}

	// A method value's receiver that runs nothing is read after the calls in an opened unit as well (`use3(0, d.Get,
	// d.Inc()) < 3 && n < 10`), so a later call that can write it moves too.
	for i, event := range walk.events {
		if event.kind != operandOrderCall || i <= last {
			continue
		}

		for _, earlier := range walk.events[:i] {
			if earlier.receiverRead && operandAncestorsWithin(earlier.ancestors, event.ancestors) {
				last = i
				break
			}
		}
	}

	sources = maps.Clone(sources)
	hoistBoxedCopies(walk, sources, last)
	moved := map[ast.Expr]bool{}

	for _, event := range walk.events[:last+1] {
		if event.kind != operandOrderRead && !sources[event.node] && !operandEnclosedBy(event.ancestors, sources) {
			moved[event.node] = true
		}
	}

	for i, event := range walk.events[:last+1] {
		if event.kind == operandOrderRead || sources[event.node] {
			continue
		}

		if runsWithUnit(walk.events, i, moved, sources) || runsWithUnit(walk.events, i, sources, sources) {
			continue
		}

		if walk.conditional[event.node] {
			return nil, false
		}

		hoists = append(hoists, event.node)
	}

	if len(hoists) > 0 && !operandOrderCovers(v, walk.events, hoists, stores, exprs) {
		return nil, false
	}

	return hoists, true
}

// operandOrderCovers is the fail-safe: every call, receive and early form the statement evaluates before its last hoist
// must be an event of the walk or lie inside a hoisted unit, or a later call moved ahead of it would run first. A
// statement holding one the walk did not see keeps C#'s order.
func operandOrderCovers(v *Visitor, events []operandOrderEvent, hoists []ast.Expr, stores []ast.Expr, exprs []ast.Expr) bool {
	seen := make(map[ast.Node]bool, len(events))

	for _, event := range events {
		seen[event.node] = true
	}

	// gc reads the key of `m[string(b)]` in place for a lookup alone. A store's is an ordinary operand (walkStore records
	// what it runs), and no map element is a place inside another, so only a whole target is one.
	for _, store := range stores {
		if index, isIndex := ast.Unparen(store).(*ast.IndexExpr); isIndex {
			seen[index] = true
		}
	}

	lastHoist := hoists[len(hoists)-1]
	covered := true

	check := func(node ast.Node) {
		if seen[node] || node.Pos() >= lastHoist.End() {
			return
		}

		for _, hoist := range hoists {
			if node.Pos() >= hoist.Pos() && node.End() <= hoist.End() {
				return
			}
		}

		covered = false
	}

	for _, root := range append(append([]ast.Expr{}, stores...), exprs...) {
		ast.Inspect(root, func(node ast.Node) bool {
			if !covered {
				return false
			}

			// A constant runs nothing, as the walk reads it: len("abc"), len of an array, unsafe.Sizeof(x).
			if expr, ok := node.(ast.Expr); ok {
				if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
					return false
				}
			}

			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.UnaryExpr:
				if n.Op == token.ARROW {
					check(n)
				}
			case *ast.CallExpr:
				if v.operandCallKind(n) != operandCallTransparent {
					check(n)
				}
			case *ast.SliceExpr:
				check(n)
			case *ast.TypeAssertExpr:
				if v.operandAssertEarly(n) {
					check(n)
				}
			case *ast.IndexExpr:
				if v.operandMapIndexByBytes(n) {
					check(n)
				}
			}

			return true
		})
	}

	return covered
}

// runsWithUnit reports whether the event at index runs in Go's order when one of the moved units that hold it runs. A unit
// that holds a spread after the event is not such a one: rendered as a temp, it writes the spread's results ahead of itself,
// so `k(h(), f(g()))` ran g before h. The event then moves on its own, ahead of the unit.
func runsWithUnit(events []operandOrderEvent, index int, moved, sources map[ast.Expr]bool) bool {
	for unit := range events[index].ancestors {
		if !moved[unit] {
			continue
		}

		split := false

		for _, later := range events[index+1:] {
			if later.node == unit {
				break
			}

			if sources[later.node] && later.ancestors[unit] {
				split = true
				break
			}
		}

		if !split {
			return true
		}
	}

	return false
}

// operandEnclosedBy reports whether one of ancestors is in units.
func operandEnclosedBy(ancestors, units map[ast.Expr]bool) bool {
	for ancestor := range ancestors {
		if units[ancestor] {
			return true
		}
	}

	return false
}

func operandAncestorsWithin(inner, outer map[ast.Expr]bool) bool {
	for ancestor := range inner {
		if !outer[ancestor] {
			return false
		}
	}

	return true
}

// beginOperandOrder hoists the statement's calls that must run before its operands are read (operandOrderHoists) into
// the statement's prelude, v.hoistedDecls, and returns the function that ends the statement. A statement with no
// prelude sink, or one holding a multi-value call among the hoists, keeps C#'s order.
func (v *Visitor) beginOperandOrder(stores []ast.Expr, readStores bool, exprs ...ast.Expr) func() {
	if v.hoistedDecls == nil {
		v.operandOrderTargets, v.operandOrderRoot, v.operandOrderAhead = nil, nil, token.NoPos
		return func() {}
	}

	// A go or defer statement whose own call takes a spread hands the thunk the tuple as one value, so a temp can hold it:
	// `defer ss[i()].two(g())` reads the receiver after g.
	var wholeTuple ast.Expr

	if call := v.operandOrderCall; call != nil && v.multiValueSpreadArity(call) >= 2 {
		wholeTuple = ast.Unparen(call.Args[0])
	}

	hoists := v.operandOrderHoists(stores, readStores, exprs)

	if len(hoists) == 0 {
		hoists = v.leftmostOrderHoists(stores, exprs)
	}

	if len(hoists) == 0 {
		return func() {}
	}

	hoists = v.dropHeldSpreads(hoists)

	for _, hoist := range hoists {
		if _, isTuple := v.getExprType(hoist).(*types.Tuple); isTuple && hoist != wholeTuple {
			return func() {}
		}
	}

	for _, hoist := range hoists {
		v.hoistOperand(v.hoistedDecls, hoist, true)
	}

	return func() {
		for _, hoist := range hoists {
			delete(v.operandTemps, hoist)
		}
	}
}

// dropHeldSpreads removes from hoists each multi-value call spread into a call that is itself among the hoists
// (`g()` of `f(g())`): rendering the holder's hoist spills the spread's results into the same prelude, just ahead of
// it, which is where Go runs it. A read trigger beside a spread, `s[idx()] + f(g())`, then hoists idx, g, f in order.
func (v *Visitor) dropHeldSpreads(hoists []ast.Expr) []ast.Expr {
	held := map[ast.Expr]bool{}

	for _, hoist := range hoists {
		if call, isCall := ast.Unparen(hoist).(*ast.CallExpr); isCall && v.multiValueSpreadArity(call) >= 2 {
			held[ast.Unparen(call.Args[0])] = true
		}
	}

	if len(held) == 0 {
		return hoists
	}

	kept := hoists[:0:0]

	for _, hoist := range hoists {
		if !held[ast.Unparen(hoist)] {
			kept = append(kept, hoist)
		}
	}

	return kept
}

// hoistOperand writes `var evalᴛN = <hoist>;` to sink and makes every later rendering of hoist read the temp
// (convExpr consults operandTemps first). The caller deletes the operandTemps entry when its statement ends.
// trailingNewline is false when the next write to sink opens with its own newline, as a spread's hoist does.
func (v *Visitor) hoistOperand(sink *strings.Builder, hoist ast.Expr, trailingNewline bool) string {
	if v.operandTemps == nil {
		v.operandTemps = map[ast.Expr]string{}
	}

	before := sink.Len()
	rendered := v.convExpr(ast.Unparen(hoist), nil)

	// A method value whose receiver copy the rendering has just written to sink is already evaluated in Go's place: the
	// copy is the evaluation, and the func value over it reads nothing a later call can change. It stays inline,
	// `ExpandLabel(() => recvʗ1.New(), …)`, rather than taking a second temp of its own (methodValueCopies).
	if selector, isSelector := ast.Unparen(hoist).(*ast.SelectorExpr); isSelector && sink.Len() > before {
		if selection := v.info.Selections[selector]; selection != nil && selection.Kind() == types.MethodVal {
			v.operandTemps[hoist] = rendered
			return rendered
		}
	}

	// A name of its own (`evalᴛN`, numbered per function), never the per-file tuple counter: a hoist that took a
	// tuple number would renumber every later tuple temp in the file. operandHoistCount tells a loop header that
	// its condition spilled (visitForStmt).
	name := v.getTempVarName("eval")
	v.operandHoistCount++

	if v.spanOperandTemps == nil {
		v.spanOperandTemps = map[string]bool{}
	}

	v.spanOperandTemps[name] = isSlicedU8StringLiteral(hoist, rendered)

	// One leading newline per prelude: a hoist rendered after another (its argument) must not leave a blank line.
	if pending := sink.String(); pending == "" || !strings.HasSuffix(pending, v.newline) {
		sink.WriteString(v.newline)
	}

	if sink == v.globalDeclHoist {
		sink.WriteString(v.indent(v.packageSpillIndentLevel()))
	} else {
		sink.WriteString(v.indent(v.indentLevel))
	}

	// An early form that is a place itself (an array boxed or stored) is copied: a later call can write its elements.
	sink.WriteString(fmt.Sprintf("var %s = %s;", name, v.cloneValueCopy(nil, hoist, rendered)))

	// Only a hoist that ends its own line is a place a capture declaration may follow without its leading newline
	// (afterOperandHoist).
	if trailingNewline {
		sink.WriteString(v.newline)
		v.operandHoistSink, v.operandHoistEnd = sink, sink.Len()
	}

	v.operandTemps[hoist] = name

	return name
}

// spreadCalleeHoist returns the callee or receiver of call that Go evaluates before call's arguments and that is itself a
// call, keyed whole (parentheses included), or nil. Go evaluates the function value, and a method call's receiver,
// before the arguments: pick()(g()) runs pick, then g; mk().add(g()) runs mk, then g. A function name, a func variable
// and a plain receiver evaluate nothing gc orders against a call, as for any operand. The key is the whole callee, so a
// temp never renders inside parentheses ahead of an argument list, `(evalᴛ1)(ᴛ1, ᴛ2)`, which C# parses as a cast.
func (v *Visitor) spreadCalleeHoist(call *ast.CallExpr) ast.Expr {
	isHoistableCall := func(expr ast.Expr) bool {
		inner, isCall := ast.Unparen(expr).(*ast.CallExpr)
		return isCall && v.operandCallKind(inner) == operandCallHoistable
	}

	switch callee := ast.Unparen(call.Fun).(type) {
	case *ast.CallExpr:
		if isHoistableCall(callee) {
			return call.Fun
		}
	case *ast.SelectorExpr:
		if !v.isPackageQualifier(callee.X) && isHoistableCall(callee.X) {
			return callee.X
		}
	}

	return nil
}

// setEarlyCallee marks call's callee to be read whole where the walk meets it, when gc reads it there. A parenthesized
// one is left alone: a temp never renders inside parentheses ahead of an argument list (spreadCalleeHoist). So is the
// callee of a call whose arguments run nothing, since nothing comes between the two.
func (w *operandOrderWalk) setEarlyCallee(call *ast.CallExpr) {
	for _, arg := range call.Args {
		if operandHoldsCall(w.v, arg) {
			if callee := w.v.earlyCallee(call); callee != nil && callee == ast.Unparen(callee) {
				w.early = map[ast.Expr]bool{callee: true}
			}

			return
		}
	}
}

// earlyCallee returns the func value call calls, or the interface receiver of its method, when a call runs inside it, as in
// `fs()[0](g())` and `hp().i.Show(g())`, or nil. gc reads such a value whole at its place, before the arguments; one that
// holds no call, `h.f(g())`, it reads after them, as any other operand. A call that is itself the callee is ordered alone.
func (v *Visitor) earlyCallee(call *ast.CallExpr) ast.Expr {
	callee := call.Fun

	if selector, isSelector := ast.Unparen(callee).(*ast.SelectorExpr); isSelector {
		selection := v.info.Selections[selector]

		if selection == nil || selection.Kind() == types.MethodExpr {
			return nil
		}

		if selection.Kind() == types.MethodVal {
			receiver := v.info.TypeOf(selector.X)

			if _, isTypeParam := types.Unalias(receiver).(*types.TypeParam); isTypeParam || !types.IsInterface(receiver) {
				return nil
			}

			callee = selector.X
		}
	}

	switch e := ast.Unparen(callee).(type) {
	case *ast.IndexExpr, *ast.StarExpr, *ast.SelectorExpr:
		// A slice expression or a type assertion is an early form of its own, and does not make the callee one.
		if calleeHoldsCall(v, e) {
			return callee
		}
	}

	return nil
}

// calleeHoldsCall is operandHoldsCall without the slice expressions and type assertions.
func calleeHoldsCall(v *Visitor, expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.UnaryExpr:
			found = found || n.Op == token.ARROW
		case *ast.CallExpr:
			found = found || v.operandCallKind(n) != operandCallTransparent
		case *ast.IndexExpr:
			found = found || v.operandMapIndexByBytes(n)
		}

		return !found
	})

	return found
}

// spreadCalleeHoists returns what Go evaluates of call's callee before call's arguments, in order: the func value or
// interface receiver it reads whole (earlyCallee), the callee or receiver that is itself a call (spreadCalleeHoist), or
// the calls and early forms inside any other receiver, `hp().p.Set(g())`, whose remaining reads gc makes after the
// arguments. One that runs no call and reads nothing a call can write stays where it is.
func (v *Visitor) spreadCalleeHoists(call *ast.CallExpr) []ast.Expr {
	walk := &operandOrderWalk{v: v}

	if callee := v.earlyCallee(call); callee != nil {
		walk.walk(callee)

		if len(walk.events) == 0 {
			return nil
		}

		for _, event := range walk.events {
			if event.kind != operandOrderEarly {
				return []ast.Expr{callee}
			}
		}

		return nil
	}

	if hoist := v.spreadCalleeHoist(call); hoist != nil {
		return []ast.Expr{hoist}
	}

	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !isSelector || v.isPackageQualifier(selector.X) {
		return nil
	}

	if v.operandReceiverAddressed(selector) {
		walk.walkStore(selector.X)
	} else {
		walk.walk(selector.X)
	}

	var hoists []ast.Expr
	ordered := false

	for _, event := range walk.events {
		ordered = ordered || event.kind == operandOrderCall || event.kind == operandOrderRead && len(event.ancestors) > 0

		if event.kind != operandOrderRead && len(event.ancestors) == 0 {
			hoists = append(hoists, event.node)
		}
	}

	if !ordered {
		return nil
	}

	return hoists
}

// hoistSpreadCallee keeps Go's order for a call whose one argument is a multi-value call spread into its parameters.
// convExprList hoists the spread's results into tuple temps ahead of the statement, which ran g first, so a callee or
// receiver that holds a call (spreadCalleeHoists) is hoisted into the same sink ahead of them (hoistOperand), and
// the call reads its temp. The operand walk above leaves a multi-value call alone, so this is where the two meet. A
// package-level initializer follows its spill (globalDeclHoist): a hidden static field ahead of the tuple field, or a
// statement of a relocated var's init method. In the right operand of an && or || (convShortCircuitOperand) it leads
// the operand's sequencing prefix instead, so it runs only when the operand does. A go or defer statement's own call is
// beginSpreadCalleeOrder's. It returns the function that ends the call, or nil when nothing moved.
func (v *Visitor) hoistSpreadCallee(callExpr *ast.CallExpr, callExprContext *CallExprContext, context LambdaContext, constructType string) func() {
	if constructType != "" || context.callArgs != nil || callExpr.Ellipsis.IsValid() || len(callExpr.Args) != 1 {
		return nil
	}

	// Exactly the shape convExprList expands: an unparenthesized call argument with two or more results.
	argument, argumentIsCall := callExpr.Args[0].(*ast.CallExpr)

	if !argumentIsCall {
		return nil
	}

	if tuple, isTuple := v.getExprType(argument).(*types.Tuple); !isTuple || tuple.Len() < 2 {
		return nil
	}

	var ends []func()

	for _, hoist := range v.spreadCalleeHoists(callExpr) {
		if end := v.hoistSpreadCalleeOperand(hoist, callExprContext); end != nil {
			ends = append(ends, end)
		}
	}

	if ends == nil {
		return nil
	}

	return func() {
		for _, end := range ends {
			end()
		}
	}
}

// hoistSpreadCalleeOperand moves one operand of hoistSpreadCallee's ahead of the spread, into the sink the spread goes to.
func (v *Visitor) hoistSpreadCalleeOperand(hoist ast.Expr, callExprContext *CallExprContext) func() {
	if _, hoisted := v.operandTemps[hoist]; hoisted {
		return nil
	}

	if reused := v.reusePlannedCallee(hoist); reused != nil {
		return reused
	}

	// The sink convExprList writes the spread into.
	var sink *strings.Builder

	switch {
	case v.shortCircuitPrefix != nil:
		// The right operand of an && or || runs only when its left lets it, so nothing in it may move ahead of the
		// statement. The spread there sequences inside the operand (convShortCircuitOperand), and the callee leads it:
		// `(pick()) is var evalᴛ1 && g() is var (ᴛ1, ᴛ2) && evalᴛ1(ᴛ1, ᴛ2)`. The moved unit is parenthesized because C#'s
		// `is` binds tighter than ==, &, ^, |, && and ||.
		if v.operandTemps == nil {
			v.operandTemps = map[ast.Expr]string{}
		}

		rendered := v.convExpr(ast.Unparen(hoist), nil)
		name := v.shortCircuitTempName("eval")
		v.shortCircuitPrefix.WriteString(fmt.Sprintf("(%s) is var %s && ", rendered, name))
		v.operandTemps[hoist] = name

		return func() {
			delete(v.operandTemps, hoist)
		}
	case callExprContext != nil && callExprContext.deferredDecls != nil:
		sink = callExprContext.deferredDecls
	case v.hoistedDecls != nil:
		sink = v.hoistedDecls
	case !v.inFunction && v.globalDeclHoist != nil && !v.globalDeclHoistStatements:
		// A package-level initializer spills its spread into a hidden static tuple field written ahead of the var
		// (convExprList), and static field initializers run in textual order, so the callee becomes a hidden static
		// field of its own, written ahead of the tuple field: `internal static … evalᴛ1ʗ = pick();`.
		if v.operandTemps == nil {
			v.operandTemps = map[ast.Expr]string{}
		}

		rendered := v.convExpr(ast.Unparen(hoist), nil)
		name := getGlobalTempVarName("eval") + CapturedVarMarker
		v.globalDeclHoist.WriteString(fmt.Sprintf("internal static %s %s = %s;%s", v.getCSharpTypeName(v.getExprType(hoist)), name, rendered, v.newline))
		v.operandTemps[hoist] = name

		return func() {
			delete(v.operandTemps, hoist)
		}
	case !v.inFunction && v.globalDeclHoist != nil:
		// A relocated package var's initializer runs in its init method, where the spill is a statement.
		sink = v.globalDeclHoist
	default:
		return nil
	}

	// No trailing newline: the spread's own hoist, which always follows, opens with one.
	v.hoistOperand(sink, hoist, false)

	return func() {
		delete(v.operandTemps, hoist)
	}
}

// reusePlannedCallee keys a parenthesized callee, `(pick())(g())`, to the temp the operand order already moved its call
// into (operandOrderPlan records the call inside the parentheses), so the callee renders as that temp rather than as a
// second one holding the first. It returns the function that drops the key, or nil when the call has no temp.
func (v *Visitor) reusePlannedCallee(hoist ast.Expr) func() {
	inner := ast.Unparen(hoist)

	if inner == hoist {
		return nil
	}

	name, planned := v.operandTemps[inner]

	if !planned {
		return nil
	}

	v.operandTemps[hoist] = name

	return func() {
		delete(v.operandTemps, hoist)
	}
}

// beginSpreadCalleeOrder is hoistSpreadCallee for a go or defer statement whose own call is the spread
// (`defer pick()(g())`). That call takes the temp-parameter form: the tuple is the thunk's one argument, evaluated at
// the statement, and the thunk spreads it when it runs (`ᴛ1 => pick()(ᴛ1.Item1, ᴛ1.Item2)`), which ran pick after g
// and on the thunk's side. Go evaluates the function value and the arguments at the statement, so a callee or receiver
// that is a call goes into the statement's prelude, v.hoistedDecls, beside the operand hoists and before the
// statement's capture copies, and the thunk reads its temp. It returns the function that ends the statement.
func (v *Visitor) beginSpreadCalleeOrder(call *ast.CallExpr) func() {
	if v.hoistedDecls == nil || v.multiValueSpreadArity(call) < 2 {
		return func() {}
	}

	hoist := v.spreadCalleeHoist(call)

	if hoist == nil {
		return func() {}
	}

	if _, hoisted := v.operandTemps[hoist]; hoisted {
		return func() {}
	}

	if reused := v.reusePlannedCallee(hoist); reused != nil {
		return reused
	}

	v.hoistOperand(v.hoistedDecls, hoist, true)

	return func() {
		delete(v.operandTemps, hoist)
	}
}

// beginCallOperandOrder is beginOperandOrder for a go or defer statement, which evaluates call's callee and arguments
// where it stands and leaves the call itself for later.
func (v *Visitor) beginCallOperandOrder(call *ast.CallExpr) func() {
	v.operandOrderCall = call
	defer func() { v.operandOrderCall = nil }()

	v.operandOrderTargets = append([]types.Type{nil}, v.operandParamTypes(call)...)
	return v.beginOperandOrder(nil, false, append([]ast.Expr{call.Fun}, call.Args...)...)
}

// beginOperandOrderPrelude hoists the calls of exprs (operandOrderHoists) and writes the prelude to the output at
// once, for a statement that writes its own leading newline after it (a local declaration, a switch). It returns the
// function that ends the statement.
func (v *Visitor) beginOperandOrderPrelude(exprs ...ast.Expr) func() {
	sink := &strings.Builder{}
	saved := v.hoistedDecls
	v.hoistedDecls = sink
	end := v.beginOperandOrder(nil, false, exprs...)
	v.hoistedDecls = saved

	if sink.Len() > 0 {
		v.outputBuilder.WriteString(strings.TrimSuffix(sink.String(), v.newline))
	}

	return end
}

// hoistSpreadTag evaluates a switch tag that holds a multi-value spread into a temp in a prelude written before the
// switch (`var (ᴛ1, ᴛ2) = g(); var evalᴛ1 = f(ᴛ1, ᴛ2); switch (evalᴛ1)`): the spread spills its results just ahead of
// it, and every later rendering of the tag reads the temp, so the tag runs once, before the cases, as Go runs it.
// A tag that holds no spread but a method value whose receiver is copied (methodValueCopies) is rendered once in the
// same place, the copy declared in the prelude, and needs no temp of its own: `var cʗ1 = c; switch (store(() =>
// cʗ1.Get())) {`. Every later rendering reads that text. A func literal in the tag takes the same place for the copies
// of what it captures: `var errʗ1 = err; switch (func(() => errʗ1).type()) {`.
// It returns the function that ends the switch, or nil when the tag holds none of them.
func (v *Visitor) hoistSpreadTag(tag ast.Expr) func() {
	spread := len(v.spreadSources([]ast.Expr{tag})) > 0

	if !spread && !holdsFuncLit(tag) && len(v.methodValueCopies([]ast.Expr{tag}, false)) == 0 {
		return nil
	}

	if _, hoisted := v.operandTemps[tag]; hoisted {
		return nil
	}

	sink := &strings.Builder{}
	saved := v.hoistedDecls
	v.hoistedDecls = sink

	if spread {
		v.hoistOperand(sink, tag, true)
	} else {
		if v.operandTemps == nil {
			v.operandTemps = map[ast.Expr]string{}
		}

		v.operandTemps[tag] = v.convExpr(tag, v.switchTagExprContexts(tag))
	}

	v.hoistedDecls = saved
	v.outputBuilder.WriteString(strings.TrimSuffix(sink.String(), v.newline))

	return func() {
		delete(v.operandTemps, tag)
	}
}

// holdsFuncLit reports whether a func literal stands anywhere in expr.
func holdsFuncLit(expr ast.Expr) (found bool) {
	ast.Inspect(expr, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			found = true
		}

		return !found
	})

	return found
}

// leftmostOperand returns the operand that expr evaluates first and always, under its &&, ||, ! and parentheses, or nil
// where expr is no && or ||.
func leftmostOperand(expr ast.Expr) ast.Expr {
	found := false

	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
			continue
		case *ast.UnaryExpr:
			if e.Op == token.NOT {
				expr = e.X
				continue
			}
		case *ast.BinaryExpr:
			if e.Op == token.LAND || e.Op == token.LOR {
				expr, found = e.X, true
				continue
			}
		}

		if !found {
			return nil
		}

		return expr
	}
}

// leftmostOrderHoists returns what must move ahead of a statement whose one expression is an && or ||: the calls of its
// leftmost operand, `if len(t.m[f(i)]) > 4 && g() > 0`, where a read of that operand comes before them. That operand
// always runs, and nothing of the statement runs before it, so its calls go into the statement's prelude as they do
// where the operand stands alone. A store to anything but a variable reads its target first, so there the operand's calls
// stay in the expression (convShortCircuitLeft).
func (v *Visitor) leftmostOrderHoists(stores []ast.Expr, exprs []ast.Expr) []ast.Expr {
	if len(exprs) != 1 {
		return nil
	}

	for _, store := range stores {
		if _, isIdent := ast.Unparen(store).(*ast.Ident); !isIdent {
			return nil
		}
	}

	if leftmost := leftmostOperand(exprs[0]); leftmost != nil {
		return v.operandOrderPlan(nil, false, []ast.Expr{leftmost}, true)
	}

	return nil
}

// convShortCircuitLeft converts the left operand of an && or ||. What Go runs before the operand's reads leads it as a
// pattern, `((f(i)) is var evalᴛ1 && len(t.m[evalᴛ1]) > 4) && g() > 0`, where the statement's prelude does not hold it
// already (leftmostOrderHoists): the && stands in a larger expression, or behind another && or ||. An operand that is an
// && or || itself orders its own operands.
func (v *Visitor) convShortCircuitLeft(operand ast.Expr, contexts []ExprContext) string {
	if leftmostOperand(operand) != nil {
		return v.convBinaryOperand(operand, contexts)
	}

	hoists := v.operandOrderPlan(nil, false, []ast.Expr{operand}, true)

	if len(hoists) == 0 || slices.ContainsFunc(hoists, func(hoist ast.Expr) bool {
		_, isTuple := v.getExprType(hoist).(*types.Tuple)
		return isTuple || v.operandTemps[hoist] != ""
	}) {
		return v.convBinaryOperand(operand, contexts)
	}

	saved := v.shortCircuitPrefix
	prefix := &strings.Builder{}
	v.shortCircuitPrefix = prefix

	defer func() {
		v.shortCircuitPrefix = saved
	}()

	endPrefixOrder := v.beginPrefixSpreadOrder(operand)
	rendered := v.convBinaryOperand(operand, contexts)
	endPrefixOrder()

	return "(" + prefix.String() + rendered + ")"
}

// convShortCircuitOperand converts the right operand of an && or ||. Go evaluates it only when the left operand lets it,
// so a multi-value spread in it (`ok && f(g())`) cannot spill ahead of the statement, which ran g() whatever ok was.
// The operand is a bool, so the spread sequences inside it instead: convExprList and hoistSpreadCallee write
// `g() is var (ᴛ1, ᴛ2) && ` to v.shortCircuitPrefix, and the operand renders as `(g() is var (ᴛ1, ᴛ2) && f(ᴛ1, ᴛ2))`.
// A var pattern always matches, so the prefix only orders; it needs no statement, so a condition, a case, a return, an
// argument and a package-level initializer take the same form. A nested && or || opens its own prefix for its own
// right operand, and its left operand shares this one, which runs before it either way.
func (v *Visitor) convShortCircuitOperand(operand ast.Expr, contexts []ExprContext) string {
	saved := v.shortCircuitPrefix
	prefix := &strings.Builder{}
	v.shortCircuitPrefix = prefix

	defer func() {
		v.shortCircuitPrefix = saved
	}()

	endPrefixOrder := v.beginPrefixSpreadOrder(operand)
	rendered := v.convExpr(operand, contexts)
	endPrefixOrder()

	if prefix.Len() == 0 {
		return rendered
	}

	return "(" + prefix.String() + rendered + ")"
}

// guardedBoolDeref returns the right operand of an && or || so that C# reads it only when the left operand lets it.
// The C# compiler writes `a && b` as `a & b` when b is a plain local or parameter, and does so for a ref local too, so
// `Ꮡp != nil && p` with `ref var p = ref Ꮡp.DerefOrNull()` read a nil p: `p != nil && *p` panicked (esbuild's
// lowerFunction). Only the bare name has that treatment: `p == true` is read behind the left operand. A named bool is a
// struct, which its conversion reads there already.
func (v *Visitor) guardedBoolDeref(operand ast.Expr, rendered string) string {
	starExpr, isDeref := ast.Unparen(operand).(*ast.StarExpr)

	if !isDeref || !types.Identical(v.getExprType(starExpr), types.Typ[types.Bool]) {
		return rendered
	}

	name := strings.TrimSpace(rendered)

	for strings.HasPrefix(name, "(") && strings.HasSuffix(name, ")") {
		name = strings.TrimSpace(name[1 : len(name)-1])
	}

	if strings.ContainsFunc(strings.TrimPrefix(name, "@"), func(r rune) bool { return !isIdentifierRune(r) }) {
		return rendered
	}

	return name + " == true"
}

// spreadOrderHoists returns what must move ahead of expr for Go's order, in a place that has no statement of its own, or
// nil when nothing does. A plan whose moved units hold a multi-value call that is not a spread cannot be written there. The
// plan for the reads can be one where that for the spreads alone is not: in `x + h() + f(g())` the read of x moves f, whose
// spread g stands between. Then only what runs before the spread moves, and the read keeps C#'s order.
func (v *Visitor) spreadOrderHoists(expr ast.Expr) []ast.Expr {
	for _, readTriggers := range []bool{true, false} {
		hoists := v.operandOrderPlan(nil, false, []ast.Expr{expr}, readTriggers)

		if !slices.ContainsFunc(hoists, func(hoist ast.Expr) bool {
			_, isTuple := v.getExprType(hoist).(*types.Tuple)
			return isTuple
		}) {
			return hoists
		}
	}

	return nil
}

// beginPrefixSpreadOrder keeps Go's order inside a sequencing prefix (convShortCircuitOperand, a case label): what runs
// before a spread of expr leads the prefix as a pattern of its own, `(h()) is var evalᴛ1 && g() is var (ᴛ1, ᴛ2) &&
// evalᴛ1 == f(ᴛ1, ᴛ2)`, ahead of the spread's own pattern, which convExprList writes as the expression renders. A var
// pattern always matches, so the prefix only orders. The moved unit is parenthesized: C#'s `is` binds tighter than
// ==, &, ^, |, && and ||, so `p() && q() is var evalᴛ1` would test only q() and skip the rest when p() is false. It
// returns the function that ends the expression.
func (v *Visitor) beginPrefixSpreadOrder(expr ast.Expr) func() {
	if v.shortCircuitPrefix == nil {
		return func() {}
	}

	hoists := v.spreadOrderHoists(expr)

	if len(hoists) == 0 {
		return func() {}
	}

	if v.operandTemps == nil {
		v.operandTemps = map[ast.Expr]string{}
	}

	for _, hoist := range hoists {
		rendered := v.convExpr(ast.Unparen(hoist), nil)
		name := v.shortCircuitTempName("eval")
		v.shortCircuitPrefix.WriteString(fmt.Sprintf("(%s) is var %s && ", rendered, name))
		v.operandTemps[hoist] = name
	}

	return func() {
		for _, hoist := range hoists {
			delete(v.operandTemps, hoist)
		}
	}
}

// beginPackageSpreadOrder keeps Go's order in a package-level initializer, whose spread spills ahead of the var
// (convExprList, globalDeclHoist): what runs before the spread spills ahead of it, in order, the way a spread's callee
// does (hoistSpreadCallee). Only the spread moves anything here; a package-level initializer has no statement prelude
// for the read trigger (a named limit, visitValueSpec). It returns the function that ends the initializer.
func (v *Visitor) beginPackageSpreadOrder(expr ast.Expr) func() {
	if v.inFunction || v.globalDeclHoist == nil {
		return func() {}
	}

	hoists := v.packageOrderHoists(expr)

	if len(hoists) == 0 {
		return func() {}
	}

	for _, hoist := range hoists {
		v.hoistPackageLevel(hoist)
	}

	return func() {
		for _, hoist := range hoists {
			delete(v.operandTemps, hoist)
		}
	}
}

// packageOrderHoists returns what must move ahead of a package-level initializer for Go's order. gc initializes a package
// variable from an array, slice or struct literal one element at a time (staticinit's StaticAssign), so the elements run
// in order, each one's calls before its own reads: `[]int{g, bump()}` holds the g from before bump, where the same
// literal inside a function holds the one after it. What spills for an element runs ahead of the whole literal, so the
// elements before it that read or call anything move ahead of it whole.
func (v *Visitor) packageOrderHoists(expr ast.Expr) []ast.Expr {
	elements := v.packageInitElements(expr, nil)
	ordered := make([][]ast.Expr, len(elements))
	last := -1

	for i, element := range elements {
		ordered[i] = v.spreadOrderHoists(element)

		if len(ordered[i]) > 0 || len(v.spreadSources([]ast.Expr{element})) > 0 {
			last = i
		}
	}

	if last < 0 {
		return nil
	}

	var hoists []ast.Expr

	for i, element := range elements[:last] {
		hoists = append(hoists, ordered[i]...)

		if _, isTuple := v.getExprType(element).(*types.Tuple); !isTuple && v.operandHasOrder(element) {
			hoists = append(hoists, element)
		}
	}

	return append(hoists, ordered[last]...)
}

// packageInitElements appends to elements the parts of a package-level initializer that gc stores one at a time, in
// order: the elements of an array, slice or struct literal, at any depth, behind an address or a conversion to an
// interface too. A map literal, a call and any other expression is one part.
func (v *Visitor) packageInitElements(expr ast.Expr, elements []ast.Expr) []ast.Expr {
	switch e := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		if literal, isLiteral := ast.Unparen(e.X).(*ast.CompositeLit); e.Op == token.AND && isLiteral {
			return v.packageInitElements(literal, elements)
		}
	case *ast.CallExpr:
		if tv, ok := v.info.Types[e.Fun]; ok && tv.IsType() && len(e.Args) == 1 && types.IsInterface(tv.Type) {
			return v.packageInitElements(e.Args[0], elements)
		}
	case *ast.CompositeLit:
		literalType := v.getExprType(e)

		if pointer, isPointer := literalType.Underlying().(*types.Pointer); isPointer {
			literalType = pointer.Elem()
		}

		if _, isMap := literalType.Underlying().(*types.Map); isMap {
			break
		}

		for _, element := range e.Elts {
			if keyed, isKeyed := element.(*ast.KeyValueExpr); isKeyed {
				element = keyed.Value
			}

			elements = v.packageInitElements(element, elements)
		}

		return elements
	}

	return append(elements, expr)
}

// operandHasOrder reports whether expr reads something a call can write, or calls something.
func (v *Visitor) operandHasOrder(expr ast.Expr) bool {
	walk := &operandOrderWalk{v: v, whole: map[ast.Expr]bool{}}
	walk.walk(expr)

	return len(walk.events) > 0
}

// hoistPackageLevel moves hoist out of a package-level initializer into v.globalDeclHoist: a hidden static field
// (`internal static … evalᴛ1ʗ = pick();`), since static field initializers run in textual order, or a statement of a
// relocated var's init method, where the initializer's spill is a statement.
func (v *Visitor) hoistPackageLevel(hoist ast.Expr) {
	if v.globalDeclHoistStatements {
		v.hoistOperand(v.globalDeclHoist, hoist, false)
		return
	}

	if v.operandTemps == nil {
		v.operandTemps = map[ast.Expr]string{}
	}

	rendered := v.convExpr(ast.Unparen(hoist), nil)
	name := getGlobalTempVarName("eval") + CapturedVarMarker
	v.globalDeclHoist.WriteString(fmt.Sprintf("internal static %s %s = %s;%s", v.getCSharpTypeName(v.getExprType(hoist)), name, rendered, v.newline))
	v.operandTemps[hoist] = name
}

// packageSpillIndentLevel is the indentation of a statement a relocated package var's initializer spills: the body of
// its init method, one level in, whether or not the initializer was rendered at that level (visitValueSpec raises it
// for a spread alone, whose text can span lines).
func (v *Visitor) packageSpillIndentLevel() int {
	return max(v.indentLevel, 1)
}

// spilledTupleTemps counts the tuple temps written to a prelude: tupleTempIndex less those a short-circuit prefix took,
// which stay in their operand (convShortCircuitOperand).
func (v *Visitor) spilledTupleTemps() int {
	return v.tupleTempIndex - v.shortCircuitTempCount
}

// shortCircuitTempName names a pattern variable of a short-circuit operand's prefix: numbered per function inside one,
// and per package in a package-level initializer, whose pattern variables share the package's static scope.
func (v *Visitor) shortCircuitTempName(prefix string) string {
	if !v.inFunction {
		return getGlobalTempVarName(prefix)
	}

	return v.getTempVarName(prefix)
}

// convIfCond converts the condition of an if statement or a loop, with the condition's calls hoisted ahead of its
// operands (operandOrder.go). The caller has set v.hoistedDecls to the condition's own sink.
func (v *Visitor) convIfCond(cond ast.Expr) string {
	endOperandOrder := v.beginOperandOrder(nil, false, cond)
	defer endOperandOrder()

	return v.convExpr(cond, nil)
}

// isPointerUnderlying reports whether t is a pointer type, named or not.
func isPointerUnderlying(t types.Type) bool {
	_, isPointer := t.Underlying().(*types.Pointer)
	return isPointer
}

// methodValueCopiesPointee reports whether selection, a method value over recvType, a pointer, binds a value method:
// the method value copies the pointee, as `e.Get` does `var recvʗ1 = ~e;`, rather than binding the pointer.
func methodValueCopiesPointee(selection *types.Selection, recvType types.Type) bool {
	if !isPointerUnderlying(recvType) {
		return false
	}

	signature, ok := selection.Obj().Type().(*types.Signature)

	if !ok || signature.Recv() == nil || types.IsInterface(signature.Recv().Type()) {
		return false
	}

	return !isPointerUnderlying(signature.Recv().Type())
}

// orderWithinHoists returns hoists with what a read inside each of them moves, ahead of it: `w.part.v(f())` that moves as a
// whole still runs f before it reads w. What each one moves is asked once for the outermost list: a chain of calls,
// `b.Set(f).Set(g)…`, holds a hoist for every link, each of which holds all those below it, and asking anew doubled the work with
// each link (J529, the 40 links of mongo-driver's bsoncodec).
func (v *Visitor) orderWithinHoists(hoists []ast.Expr) (ordered []ast.Expr) {
	if v.plansWithinHoists == nil {
		v.plansWithinHoists = map[ast.Expr][]ast.Expr{}
		defer func() { v.plansWithinHoists = nil }()
	}

	for _, hoist := range hoists {
		within, planned := v.plansWithinHoists[hoist]

		if !planned {
			within = v.operandOrderPlan(nil, false, []ast.Expr{hoist}, true)
			v.plansWithinHoists[hoist] = within
		}

		if !slices.ContainsFunc(within, func(inner ast.Expr) bool {
			_, isTuple := v.getExprType(inner).(*types.Tuple)
			return isTuple || inner == hoist
		}) {
			for _, inner := range within {
				if !slices.Contains(ordered, inner) {
					ordered = append(ordered, inner)
				}
			}
		}

		ordered = append(ordered, hoist)
	}

	return ordered
}
