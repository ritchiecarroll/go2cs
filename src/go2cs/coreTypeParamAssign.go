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
)

// A TYPE PARAMETER ASSIGNED TO ITS CORE TYPE (TS readiness C24)
//
// Go lets a value whose type is a type parameter with a slice or map core type be assigned to that core type
// (Assignability: "V is a type parameter and T is not a named type"):
//
//	func CopyMapInto[M1 ~map[K]V, M2 ~map[K]V, K comparable, V any](dst M1, src M2) map[K]V { ...; return dst }
//
// tsc's internal/core/core.go:805. The emitted parameter is interface-constrained (`where M1 : IMap<K, V>`), and C#
// has no conversion from it to golib's concrete struct (CS0029, CS1503 at an argument). Go's two values SHARE the
// backing, so the materialization shares too:
//   - a slice core goes through golib's sharing slice<T>(ISlice<T>) constructor: `new slice<E>(s)`;
//   - a map core reads the shared map through IMap's AsMap(): `dst.AsMap()`.
// The positions are the ones chanDirNarrowedValue hooks: return, typed var, assignment and argument. The slice
// ARGUMENT keeps its older route, convCallExpr's wrapArgWithNew, which already emits the same constructor; this
// helper's argument arm takes only the map suffix.
//
// A chan-cored type parameter is not here: its constraint emits no IChannel<E> at all, a wider gap filed on its own.

// coreTypeParamValue returns rendered materialized as dst, or "" when the value is not a slice- or map-cored type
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
	}

	return ""
}

// coreTypeParamArgSuffix returns the member call that materializes a MAP-cored type parameter argument passed where
// its core map type is expected, or "". The argument channel appends suffixes to the rendered argument (convExprList).
func (v *Visitor) coreTypeParamArgSuffix(dst, src types.Type) string {
	if _, isMap := types.Unalias(dst).(*types.Map); isMap && v.coreTypeParamValue(dst, src, "x") != "" {
		return ".AsMap()"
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
// as Go's two values do: `dst = S.Wrap(x.Target.GetDestination())`.
//
// The value can sit in any position that assigns, so the decision is made once per file and convExpr applies it to
// whatever path renders the expression, as markChanDirNarrowSlots does for directional channels.

// markSliceIntoTypeParamSlots records, for one file, every expression of an unnamed slice type that Go assigns to a type
// parameter with that slice as its core type: an assignment, a typed var, a result, an argument, a composite literal's
// element or field and the operand of a send.
func (v *Visitor) markSliceIntoTypeParamSlots(file *ast.File) {
	mark := func(dst types.Type, expr ast.Expr) {
		if dst == nil || expr == nil {
			return
		}

		expr = ast.Unparen(expr)

		if sliceTypeParam(dst, v.info.TypeOf(expr)) != nil {
			if v.sliceIntoTypeParamSlots == nil {
				v.sliceIntoTypeParamSlots = map[ast.Expr]types.Type{}
			}

			v.sliceIntoTypeParamSlots[expr] = dst
		}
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
				mark(chanType.Elem(), node.Value)
			}
		case *ast.CompositeLit:
			v.forEachLiteralSlot(node, mark)
		}

		return true
	})
}

// sliceIntoTypeParamSlot applies a recorded slot (markSliceIntoTypeParamSlots) to expr's rendering, or reports false
// when expr fills no such slot. A hoisted temp holds the wrapped value already: the prelude rendered it from here.
func (v *Visitor) sliceIntoTypeParamSlot(expr ast.Expr, contexts []ExprContext) (string, bool) {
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

	return v.wrapInSliceTypeParam(dst, rendered), true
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

// typeParamTupleElement converts one element of a call's result tuple between a type parameter and its core type, either
// way round, for a tuple that is assigned or returned as a whole: a C# tuple converts no such element. It returns ""
// when the pair needs no conversion.
func (v *Visitor) typeParamTupleElement(dst, src types.Type, name string) string {
	if tp := sliceTypeParam(dst, src); tp != nil {
		return v.wrapInSliceTypeParam(tp, name)
	}

	return v.coreTypeParamValue(dst, src, name)
}

// sliceTypeParamConversion renders the explicit conversion `S(x)` to a parameter S ~[]E, whose C# cast does not exist
// (CS0030), or "" when the call is another conversion. x is a slice, a named slice, another parameter with the core, or a
// string where E is byte or rune.
func (v *Visitor) sliceTypeParamConversion(callExpr *ast.CallExpr) string {
	if len(callExpr.Args) != 1 {
		return ""
	}

	callee, known := v.info.Types[callExpr.Fun]

	if !known || !callee.IsType() {
		return ""
	}

	tp, isTypeParam := types.Unalias(callee.Type).(*types.TypeParam)

	if !isTypeParam || typeParamSliceCore(tp) == nil {
		return ""
	}

	argType := types.Unalias(v.info.TypeOf(callExpr.Args[0]))

	if argType == nil || types.Identical(argType, tp) {
		return ""
	}

	operand := v.convExpr(callExpr.Args[0], nil)

	if argTP, fromTypeParam := argType.(*types.TypeParam); fromTypeParam {
		if core := typeParamSliceCore(argTP); core != nil {
			operand = v.coreTypeParamValue(core, argTP, operand)
		} else {
			return ""
		}
	} else if core := typeParamSliceCore(tp); isStringTyped(argType) && isByteOrRuneSlice(core) {
		operand = v.stringToByteSliceConversion(core, callExpr.Args[0], operand)
	} else if _, isSlice := argType.Underlying().(*types.Slice); !isSlice {
		return ""
	}

	return v.wrapInSliceTypeParam(tp, operand)
}
