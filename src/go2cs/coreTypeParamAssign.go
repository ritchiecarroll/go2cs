// coreTypeParamAssign.go - Gbtc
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
	"go/types"
	"strings"
)

// A TYPE PARAMETER ASSIGNED TO ITS CORE TYPE (TS readiness C24)
//
// Go lets a value whose type is a type parameter with a slice, map or channel core type be assigned to that core type
// (Assignability: "V is a type parameter and T is not a named type"):
//
//	func CopyMapInto[M1 ~map[K]V, M2 ~map[K]V, K comparable, V any](dst M1, src M2) map[K]V { ...; return dst }
//
// tsc's internal/core/core.go:805. The emitted parameter is interface-constrained (`where M1 : IMap<K, V>`), and C#
// has no conversion from it to golib's concrete struct (CS0029, CS1503 at an argument). Go's two values SHARE the
// backing, so the materialization shares too:
//   - a slice core goes through golib's sharing slice<T>(ISlice<T>) constructor: `new slice<E>(s)`;
//   - a map core reads the shared map through IMap's AsMap(): `dst.AsMap()`;
//   - a channel core reads its channel through IChannel's AsChannel(): `c.AsChannel()`. A directional target re-stamps it
//     (`c.AsChannel().AsRecvOnly()`, chanDirNarrowedValue).
// The positions are the ones chanDirNarrowedValue hooks: return, typed var, assignment and argument. The slice
// ARGUMENT keeps its older route, convCallExpr's wrapArgWithNew, which already emits the same constructor; this
// helper's argument arm takes only the map suffix. An element or field of a composite literal and the operand of a send
// are recorded per file and converted by convExpr (coreFromTypeParamSlots).
//
// A chan-cored type parameter is not here: its constraint emits no IChannel<E> at all, a wider gap filed on its own.

// coreTypeParamValue returns rendered materialized as dst, or "" when the value is not a slice-, map- or channel-cored type
// parameter or dst is not its core type. dst is the static target type, src the value's own type.
func (v *Visitor) coreTypeParamValue(dst, src types.Type, rendered string) string {
	if dst == nil || src == nil || rendered == "" {
		return ""
	}

	tp, isTypeParam := types.Unalias(src).(*types.TypeParam)

	if !isTypeParam {
		return ""
	}

	// Go admits only an UNNAMED target here; a named slice or map, an interface or another type parameter is a
	// different conversion (or none).
	switch target := types.Unalias(dst).(type) {
	case *types.Slice:
		if typeParamSliceCore(tp) == nil {
			return ""
		}

		return fmt.Sprintf("new slice<%s>(%s)", convertToCSTypeName(v.getAliasQualifiedTypeName(target.Elem(), false)), rendered)
	case *types.Map:
		if typeParamMapCore(tp) == nil {
			return ""
		}

		return memberAccessOperand(rendered) + ".AsMap()"
	case *types.Chan:
		// A directional target is chanDirNarrowedValue's, which every position asks first.
		if typeParamChanCore(tp) == nil || target.Dir() != types.SendRecv {
			return ""
		}

		return memberAccessOperand(rendered) + ".AsChannel()"
	}

	return ""
}

// coreTypeParamArgSuffix returns the member call that materializes a MAP- or CHANNEL-cored type parameter argument passed
// where its core type is expected, or "". The argument channel appends suffixes to the rendered argument (convExprList).
func (v *Visitor) coreTypeParamArgSuffix(dst, src types.Type) string {
	switch types.Unalias(dst).(type) {
	case *types.Map, *types.Chan:
		return strings.TrimPrefix(v.coreTypeParamValue(dst, src, "x"), "x")
	}

	return ""
}

// memberAccessOperand parenthesizes a rendered expression unless a member access already binds to all of it: an
// identifier chain, or a primary expression ending in a call or index (`maps.Clone<M2, K, V>(src)`, `ms[i]`) that does
// not open with a cast or a parenthesis and holds no space outside brackets (`new T(x)` is the one spaced primary).
func memberAccessOperand(rendered string) string {
	if isIdentifierChain(rendered) {
		return rendered
	}

	last := rendered[len(rendered)-1]

	if rendered[0] != '(' && (last == ')' || last == ']') {
		depth := 0
		spaced := false

		for i, r := range rendered {
			switch r {
			case '(', '[', '<':
				depth++
			case ')', ']', '>':
				depth--
			case ' ':
				if depth == 0 && !(i == 3 && rendered[:3] == "new") {
					spaced = true
				}
			}
		}

		if !spaced {
			return rendered
		}
	}

	return "(" + rendered + ")"
}

// THE OTHER DIRECTION: a value of the slice core type `[]E` where a parameter S ~[]E is declared
//
// Go assigns the unnamed core type to the type parameter as freely as back ("V is not a named type, T is a type
// parameter, and x is assignable to each type in T's type set"):
//
//	func (x *SliceFlag[T, S, E]) Apply(set *flag.FlagSet) error { ...; *destination = x.Target.GetDestination() }
//
// github.com/urfave/cli/v2's sliceflag.go. C# has no conversion from a struct to a type parameter (CS0029). The
// parameter's clause always holds golib's ISliceWrap<S, E>, whose factory wraps the window in S and shares its backing,
// as Go's two values do: `dst = S.Wrap(x.Target.GetDestination())`. A map or a channel goes in through golib's MapToType and
// ChanToType, whose clauses the parameter already has: `builtin.MapToType<M, K, V>(m)`.
//
// The value can sit in any position that assigns, so the decision is made once per file and convExpr applies it to
// whatever path renders the expression, as markChanDirNarrowSlots does for directional channels.

// markSliceIntoTypeParamSlots records, for one file, every expression of an unnamed slice, map or channel type that Go assigns
// to a type parameter with that type as its core type: an assignment, a typed var, a result, an argument, a composite literal's
// element or field and the operand of a send. The same slots move a struct between two other packages' types
// (markForeignStructMove).
func (v *Visitor) markSliceIntoTypeParamSlots(file *ast.File) {
	mark := func(dst types.Type, expr ast.Expr) {
		if dst == nil || expr == nil {
			return
		}

		expr = ast.Unparen(expr)
		v.markForeignStructMove(dst, expr)

		if v.intoTypeParam(dst, v.info.TypeOf(expr), "x") != "" {
			if v.sliceIntoTypeParamSlots == nil {
				v.sliceIntoTypeParamSlots = map[ast.Expr]types.Type{}
			}

			v.sliceIntoTypeParamSlots[expr] = dst
		}
	}

	// A literal's slot and a send have no statement of their own that takes a map or channel out of a type parameter.
	markSlot := func(dst types.Type, expr ast.Expr) {
		mark(dst, expr)

		if expr == nil {
			return
		}

		expr = ast.Unparen(expr)

		if _, isSlice := types.Unalias(dst).(*types.Slice); !isSlice && v.coreTypeParamValue(dst, v.info.TypeOf(expr), "x") != "" {
			if v.sliceIntoTypeParamSlots == nil {
				v.sliceIntoTypeParamSlots = map[ast.Expr]types.Type{}
			}

			v.sliceIntoTypeParamSlots[expr] = dst
		}
	}

	// The other direction, for the slots no statement visitor converts: a value of S ~[]E that becomes a []E.
	markCore := func(dst types.Type, expr ast.Expr) {
		expr = ast.Unparen(expr)

		if v.coreTypeParamValue(dst, v.info.TypeOf(expr), "x") == "" {
			return
		}

		if v.coreFromTypeParamSlots == nil {
			v.coreFromTypeParamSlots = map[ast.Expr]types.Type{}
		}

		v.coreFromTypeParamSlots[expr] = dst
	}

	markResults := func(signature types.Type, body *ast.BlockStmt) {
		sig, isSignature := signature.(*types.Signature)

		if !isSignature || body == nil || sig.Results().Len() == 0 {
			return
		}

		ast.Inspect(body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				if len(node.Results) == sig.Results().Len() {
					for i, result := range node.Results {
						mark(sig.Results().At(i).Type(), result)
					}
				}
			}

			return true
		})
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if obj := v.info.Defs[node.Name]; obj != nil {
				markResults(obj.Type(), node.Body)
			}
		case *ast.FuncLit:
			markResults(v.info.TypeOf(node), node.Body)
		case *ast.AssignStmt:
			if len(node.Lhs) == len(node.Rhs) {
				for i, lhs := range node.Lhs {
					mark(v.info.TypeOf(lhs), node.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if node.Type != nil && len(node.Names) == len(node.Values) {
				for _, value := range node.Values {
					mark(v.info.TypeOf(node.Type), value)
				}
			}
		case *ast.CallExpr:
			callee, known := v.info.Types[node.Fun]

			if !known || callee.IsType() {
				return true
			}

			if sig, isSignature := types.Unalias(callee.Type).(*types.Signature); isSignature && !node.Ellipsis.IsValid() {
				for i, arg := range node.Args {
					if paramType, ok := getParameterType(sig, i); ok {
						mark(paramType, arg)
					}
				}
			} else if isSignature {
				for i, arg := range node.Args {
					if i < sig.Params().Len()-1 {
						mark(sig.Params().At(i).Type(), arg)
					}
				}
			}
		case *ast.SendStmt:
			if chanType, isChan := types.Unalias(v.info.TypeOf(node.Chan)).Underlying().(*types.Chan); isChan {
				markSlot(chanType.Elem(), node.Value)
				markCore(chanType.Elem(), node.Value)
			}
		case *ast.CompositeLit:
			v.forEachLiteralSlot(node, func(dst types.Type, expr ast.Expr) {
				markSlot(dst, expr)
				markCore(dst, expr)
			})
		}

		return true
	})
}

// sliceIntoTypeParamSlot applies a recorded slot of either direction (markSliceIntoTypeParamSlots) to expr's rendering, or
// reports false when expr fills no such slot. A hoisted temp holds the wrapped value already: the prelude rendered it from here.
func (v *Visitor) sliceIntoTypeParamSlot(expr ast.Expr, contexts []ExprContext) (string, bool) {
	if dst, marked := v.coreFromTypeParamSlots[expr]; marked {
		if name, hoisted := v.operandTemps[expr]; hoisted {
			return name, true
		}

		delete(v.coreFromTypeParamSlots, expr)
		rendered := v.convExpr(expr, contexts)
		v.coreFromTypeParamSlots[expr] = dst

		return v.coreTypeParamValue(dst, v.info.TypeOf(expr), rendered), true
	}

	dst, marked := v.sliceIntoTypeParamSlots[expr]

	if !marked {
		return "", false
	}

	if name, hoisted := v.operandTemps[expr]; hoisted {
		return name, true
	}

	// The inner rendering must not re-enter this arm.
	delete(v.sliceIntoTypeParamSlots, expr)
	rendered := v.convExpr(expr, contexts)
	v.sliceIntoTypeParamSlots[expr] = dst

	if value := v.coreTypeParamValue(dst, v.info.TypeOf(expr), rendered); value != "" {
		return value, true
	}

	return v.intoTypeParam(dst, v.info.TypeOf(expr), rendered), true
}

// intoTypeParam renders a value of the unnamed type src as the type parameter dst whose core type src is, or returns "" for
// any other pair. A channel of both directions that a directional core takes is narrowed first.
func (v *Visitor) intoTypeParam(dst, src types.Type, rendered string) string {
	if sliceTypeParam(dst, src) != nil {
		return v.wrapInSliceTypeParam(dst, rendered)
	}

	if dst == nil || src == nil {
		return ""
	}

	tp, isTypeParam := types.Unalias(dst).(*types.TypeParam)

	if !isTypeParam {
		return ""
	}

	name := func(t types.Type) string { return convertToCSTypeName(v.getAliasQualifiedTypeName(t, false)) }

	switch types.Unalias(src).(type) {
	case *types.Map:
		if core := typeParamMapCore(tp); core != nil && termsShareCore(tp, core) {
			return fmt.Sprintf("builtin.MapToType<%s, %s, %s>(%s)", name(tp), name(core.Key()), name(core.Elem()), rendered)
		}
	case *types.Chan:
		if core := typeParamChanCore(tp); core != nil && termsShareCore(tp, core) {
			if narrowed := v.chanDirNarrowedValue(core, src, memberAccessOperand(rendered)); narrowed != "" {
				rendered = narrowed
			}

			return fmt.Sprintf("builtin.ChanToType<%s, %s>(%s)", name(tp), name(core.Elem()), rendered)
		}
	}

	return ""
}

// mapOrChanTypeParamConversion renders callExpr, a conversion of arg, when its target or its operand is a type parameter whose
// core type is a map or a channel: `M(in)`, `(map[K]V)(m)`, `(chan E)(c)`, `Dict(m)`. C# has no cast from or to a type
// parameter (CS0030). ok is false for every other conversion, and for one that keeps the type.
func (v *Visitor) mapOrChanTypeParamConversion(callExpr *ast.CallExpr, arg ast.Expr) (string, bool) {
	target, source := types.Unalias(v.info.TypeOf(callExpr)), types.Unalias(v.info.TypeOf(arg))

	coreOf := func(t types.Type) (core types.Type, isTypeParam bool) {
		tp, isTypeParam := t.(*types.TypeParam)

		if !isTypeParam {
			return t.Underlying(), false
		}

		if mapCore := typeParamMapCore(tp); mapCore != nil && termsShareCore(tp, mapCore) {
			return mapCore, true
		}

		if chanCore := typeParamChanCore(tp); chanCore != nil && termsShareCore(tp, chanCore) {
			return chanCore, true
		}

		return nil, false
	}

	if target == nil || source == nil || types.Identical(target, source) {
		return "", false
	}

	targetCore, intoTypeParam := coreOf(target)
	sourceCore, fromTypeParam := coreOf(source)

	if targetCore == nil || sourceCore == nil || !intoTypeParam && !fromTypeParam {
		return "", false
	}

	switch sourceCore.(type) {
	case *types.Map, *types.Chan:
	default:
		return "", false
	}

	switch targetCore.(type) {
	case *types.Map, *types.Chan:
	default:
		return "", false
	}

	rendered := memberOperand(arg, v.convExpr(arg, nil))

	// The operand as its core type, in the direction of the target's.
	if fromTypeParam {
		if _, isMap := sourceCore.(*types.Map); isMap {
			rendered = memberAccessOperand(rendered) + ".AsMap()"
		} else {
			rendered = memberAccessOperand(rendered) + ".AsChannel()"
		}
	} else if _, isNamed := source.(*types.Named); isNamed {
		rendered = castOf(v.getCSharpTypeName(sourceCore), rendered)
	}

	if intoTypeParam {
		return v.intoTypeParam(target, sourceCore, rendered), true
	}

	if narrowed := v.chanDirNarrowedValue(targetCore, sourceCore, rendered); narrowed != "" {
		rendered = narrowed
	}

	if _, isNamed := target.(*types.Named); isNamed {
		return fmt.Sprintf("((%s)(%s))", v.getCSharpTypeName(target), rendered), true
	}

	return rendered, true
}

// selectChanOperand renders a select case's channel operand: a type parameter's own surface, IChannel<E>, has no select forms,
// so the case takes the channel it stands for.
func (v *Visitor) selectChanOperand(chanExpr ast.Expr, rendered string) string {
	if tp, isTypeParam := types.Unalias(v.info.TypeOf(chanExpr)).(*types.TypeParam); isTypeParam && typeParamChanCore(tp) != nil {
		return memberAccessOperand(rendered) + ".AsChannel()"
	}

	return rendered
}

// sliceTypeParam returns dst when it is a type parameter whose core type is the unnamed slice type src, or nil.
func sliceTypeParam(dst, src types.Type) *types.TypeParam {
	if dst == nil || src == nil {
		return nil
	}

	if _, isSlice := types.Unalias(src).(*types.Slice); !isSlice {
		return nil
	}

	if tp, isTypeParam := types.Unalias(dst).(*types.TypeParam); isTypeParam && typeParamSliceCore(tp) != nil {
		return tp
	}

	return nil
}

// wrapInSliceTypeParam renders a slice as the type parameter tp over it, through golib's ISliceWrap factory.
func (v *Visitor) wrapInSliceTypeParam(tp types.Type, rendered string) string {
	return fmt.Sprintf("%s.Wrap(%s)", convertToCSTypeName(v.getAliasQualifiedTypeName(tp, false)), rendered)
}

// convertedTupleElement converts one element of a result tuple that is assigned or returned as a whole, where a C# tuple
// converts no such element: between a type parameter and its core type, either way round, and a bidirectional channel
// into a directional one, which takes its direction (chanDirNarrowedValue). It returns "" when the pair needs no
// conversion.
func (v *Visitor) convertedTupleElement(dst, src types.Type, name string) string {
	if narrowed := v.chanDirNarrowedValue(dst, src, name); narrowed != "" {
		return narrowed
	}

	if wrapped := v.intoTypeParam(dst, src, name); wrapped != "" {
		return wrapped
	}

	return v.coreTypeParamValue(dst, src, name)
}
