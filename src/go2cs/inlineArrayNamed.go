// inlineArrayNamed.go - Gbtc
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
	"strings"
)

// AN INLINE ARRAY OF A DEFINED TYPE (`type addr [4]byte`, a field `Src addr` of a struct laid over bytes)
//
// The field is array4<byte>, a go.arrays member, which knows its length and element and no name. So each use where the name
// matters brings it back, through the array the type is defined over:
//
//   - read as a value: `new addr(h.Src.ΔCopy())`, so that a method, an interface, %T and == see an addr;
//   - its address: `h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>()`, a *addr over the struct's own bytes, which
//     is what a pointer method's call takes;
//   - a value stored into it: `h.Src = (array<byte>)a`;
//   - reflection, which reads the field itself: the attribute [GoInlineArrayNamed<addr>] on it. An array of arrays has one with no
//     name in it too, [GoInlineArrayNamed<array<array<int32>>>]: nothing else in the program may use that type, and a Native AOT
//     program holds no code for a type that it only meets at run time.
//
// Before, the box of such a field in an interface was a plain [4]byte with nothing said: fmt.Println(h.Src) printed the bytes
// where Go calls addr's String.

// inlineArrayTypeOf is the array that t is or is defined over; a type parameter is neither.
func inlineArrayTypeOf(t types.Type) (*types.Array, bool) {
	if t == nil {
		return nil, false
	}

	t = types.Unalias(t)

	if _, isParam := t.(*types.TypeParam); isParam {
		return nil, false
	}

	array, ok := t.Underlying().(*types.Array)

	return array, ok
}

// inlineArrayIsDefined reports whether t is a defined type over an array.
func inlineArrayIsDefined(t types.Type) bool {
	if t == nil {
		return false
	}

	_, isNamed := types.Unalias(t).(*types.Named)
	_, isArray := inlineArrayTypeOf(t)

	return isNamed && isArray
}

// inlineArrayName is the C# name of the defined array type t, or "" for an array with no name.
func (v *Visitor) inlineArrayName(t types.Type) string {
	if !inlineArrayIsDefined(t) {
		return ""
	}

	return v.scopeCheckedCSTypeName(types.Unalias(t))
}

// inlineArrayNamedValue makes a value of the defined type t from copied, an array of its elements; copied itself for an array
// with no name.
func (v *Visitor) inlineArrayNamedValue(t types.Type, copied string) string {
	if name := v.inlineArrayName(t); name != "" {
		return fmt.Sprintf("new %s(%s)", name, copied)
	}

	return copied
}

// inlineArrayValueReceiver reports whether sel is a method with a value receiver, called on or bound to the array sel.X: the array
// is then read as a value.
func (v *Visitor) inlineArrayValueReceiver(sel *ast.SelectorExpr) bool {
	method := v.info.Selections[sel]

	return method != nil && method.Kind() == types.MethodVal && inlineArrayIsDefined(v.info.TypeOf(sel.X)) && !methodTakesPointer(method)
}

// inlineArrayPointerReceiver is the address of sel.X when sel is a method with a pointer receiver selected on storage inside an inline
// array, or on one of a defined type (inlineArrayMethodAddress), or "".
func (v *Visitor) inlineArrayPointerReceiver(sel *ast.SelectorExpr) string {
	if !inlineArrayMethodAddress(sel, v.info) {
		return ""
	}

	return v.convUnaryExpr(&ast.UnaryExpr{OpPos: sel.X.Pos(), Op: token.AND, X: sel.X}, DefaultUnaryExprContext())
}

// inlineArrayMethodAddress reports whether sel selects a method with a pointer receiver on an inline array, or on storage in an element
// of one (`x.f[i].Bump()`, `x.f[i].g.Bump()`): it takes the address, `x.f.Set` is `(&x.f).Set`, so each address walk gives the
// variable that holds the array its box, as for `x.f[:]` (inlineSliceStorageRoot). A method on another field's value needs
// none, since C# passes that field by reference.
func inlineArrayMethodAddress(sel *ast.SelectorExpr, info *types.Info) bool {
	method := info.Selections[sel]

	if method == nil || method.Kind() != types.MethodVal || !methodTakesPointer(method) || method.Indirect() || len(method.Index()) != 1 {
		return false
	}

	if isInlineArrayExprIn(sel.X, info) {
		return inlineArrayIsDefined(info.TypeOf(sel.X))
	}

	for expr := ast.Unparen(sel.X); ; {
		switch e := expr.(type) {
		case *ast.IndexExpr:
			if isInlineArrayExprIn(e.X, info) {
				return true
			}

			expr = ast.Unparen(e.X)
		case *ast.SelectorExpr:
			expr = ast.Unparen(e.X)
		default:
			return false
		}
	}
}

// inlineArrayMethodRootsAt reports whether sel takes the address of an inline array in the storage of obj itself.
func (v *Visitor) inlineArrayMethodRootsAt(sel *ast.SelectorExpr, obj types.Object) bool {
	if !inlineArrayMethodAddress(sel, v.info) {
		return false
	}

	root, indirect, ok := inlineSliceStorageRoot(sel.X, v.info)

	return ok && !indirect && v.info.ObjectOf(root) == obj
}

// methodTakesPointer reports whether the selected method has a pointer receiver.
func methodTakesPointer(selection *types.Selection) bool {
	signature, ok := selection.Obj().Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	_, isPointer := types.Unalias(signature.Recv().Type()).(*types.Pointer)

	return isPointer
}

// markInlineArrayStoredValue marks value, which an inline array takes, when it is of a defined array type or an array of arrays, and
// no member itself: the member converts from the array of its elements, and not from the type defined over it.
func (v *Visitor) markInlineArrayStoredValue(value ast.Expr) {
	if _, isLiteral := ast.Unparen(value).(*ast.CompositeLit); !isLiteral && !v.isInlineArrayExpr(value) {
		v.storeInlineArrayValue(value)
	}
}

// storeInlineArrayValue marks value, an inline array's one or not, when the member does not convert from it as it is.
func (v *Visitor) storeInlineArrayValue(value ast.Expr) {
	value = ast.Unparen(value)

	if t := v.info.TypeOf(value); !inlineArrayIsDefined(t) && inlineArrayIsPlain(t) {
		return
	}

	if v.inlineArrayStoredValues == nil {
		v.inlineArrayStoredValues = map[ast.Expr]bool{}
	}

	v.inlineArrayStoredValues[value] = true
}

// inlineArrayStoredValue renders a value markInlineArrayStoredValue marked, converted to the array it is defined over.
func (v *Visitor) inlineArrayStoredValue(expr ast.Expr, contexts []ExprContext) (string, bool) {
	if !v.inlineArrayStoredValues[expr] {
		return "", false
	}

	delete(v.inlineArrayStoredValues, expr)

	rendered := v.convExpr(expr, contexts)
	v.inlineArrayStoredValues[expr] = true

	return v.inlineArrayMemberValue(v.info.TypeOf(expr), rendered, 1), true
}

// inlineArrayMemberValue renders rendered, a value of the array type t, as one that the member for t converts from: the array t is
// defined over, and an array of arrays with its elements as members, `m.ΔSelect(static Δe1 => (array4<int32>)Δe1)`.
func (v *Visitor) inlineArrayMemberValue(t types.Type, rendered string, depth int) string {
	array, _ := inlineArrayTypeOf(t)

	if inlineArrayIsDefined(t) {
		rendered = fmt.Sprintf("(array<%s>)%s", v.inlineArrayElementTypeName(array), rendered)
	}

	inner, nested := inlineArrayTypeOf(array.Elem())

	if !nested || inner.Len() == 0 {
		return rendered
	}

	element := fmt.Sprintf("Δe%d", depth)

	if inlineArrayIsDefined(t) || strings.HasPrefix(rendered, PointerDerefOp) {
		rendered = "(" + rendered + ")"
	}

	return fmt.Sprintf("%s.ΔSelect(static %s => (%s)%s)", rendered, element, v.inlineArrayTypeName(inner), v.inlineArrayMemberValue(array.Elem(), element, depth+1))
}

// inlineArrayNameAttribute is the attribute that tells reflection the Go type of the inline array field fieldType declares, or "" for
// an array with no name whose elements are no arrays: the member alone says what that is.
func (v *Visitor) inlineArrayNameAttribute(fieldType types.Type) string {
	array, isArray := inlineArrayTypeOf(fieldType)

	if !isArray {
		return ""
	}

	if inner, nested := inlineArrayTypeOf(array.Elem()); !inlineArrayIsDefined(fieldType) && (!nested || inner.Len() == 0) {
		return ""
	}

	return fmt.Sprintf("[GoInlineArrayNamed<%s>] ", v.scopeCheckedCSTypeName(types.Unalias(fieldType)))
}

// inlineArrayEmbedded says that the struct t embeds an array, which a struct that holds its arrays inline cannot: the embed keeps
// its own type, for the methods the struct promotes. "" when it embeds none.
func inlineArrayEmbedded(t types.Type) string {
	st, ok := t.Underlying().(*types.Struct)

	if !ok {
		return ""
	}

	for i := range st.NumFields() {
		field := st.Field(i)

		if array, isArray := inlineArrayTypeOf(field.Type()); isArray && array.Len() > 0 && field.Embedded() {
			return fmt.Sprintf("field %s is an embedded array", field.Name())
		}
	}

	return ""
}
