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
	"go/types"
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
//   - reflection, which reads the field itself: the attribute [GoInlineArrayNamed<addr>] on it.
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

// inlineArrayPointerReceiver is the address of the inline array sel.X when sel is a method with a pointer receiver of the array's
// defined type, or "".
func (v *Visitor) inlineArrayPointerReceiver(sel *ast.SelectorExpr) string {
	if !inlineArrayMethodAddress(sel, v.info) {
		return ""
	}

	address, _ := v.inlineArrayAddress(sel.X)

	return address
}

// inlineArrayMethodAddress reports whether sel selects a method with a pointer receiver on an inline array: it takes the array's
// address, `x.f.Set` is `(&x.f).Set`, so each address walk gives the variable that holds the array its box, as for `x.f[:]`
// (inlineSliceStorageRoot). A method on another field's value needs none, since C# passes that field by reference.
func inlineArrayMethodAddress(sel *ast.SelectorExpr, info *types.Info) bool {
	method := info.Selections[sel]

	return method != nil && method.Kind() == types.MethodVal && isInlineArrayExprIn(sel.X, info) && inlineArrayIsDefined(info.TypeOf(sel.X)) && methodTakesPointer(method)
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

// markInlineArrayStoredValue marks value, which an inline array takes, when it is of a defined array type and no member itself: the
// member converts from the array and not from the type defined over it.
func (v *Visitor) markInlineArrayStoredValue(value ast.Expr) {
	if _, isLiteral := ast.Unparen(value).(*ast.CompositeLit); !isLiteral && !v.isInlineArrayExpr(value) {
		v.storeInlineArrayValue(value)
	}
}

// storeInlineArrayValue marks value, an inline array's one or not, when it is of a defined array type.
func (v *Visitor) storeInlineArrayValue(value ast.Expr) {
	value = ast.Unparen(value)

	if !inlineArrayIsDefined(v.info.TypeOf(value)) {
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

	array, _ := inlineArrayTypeOf(v.info.TypeOf(expr))
	rendered := v.convExpr(expr, contexts)
	v.inlineArrayStoredValues[expr] = true

	return fmt.Sprintf("(array<%s>)%s", v.inlineArrayElementTypeName(array), rendered), true
}

// inlineArrayNameAttribute is the attribute that tells reflection the Go type of the inline array field fieldType declares, or "" when
// no array in it is of a defined type: `[2]mac` has one below.
func (v *Visitor) inlineArrayNameAttribute(fieldType types.Type) string {
	for t := fieldType; ; {
		array, isArray := inlineArrayTypeOf(t)

		if !isArray {
			return ""
		}

		if inlineArrayIsDefined(t) {
			return fmt.Sprintf("[GoInlineArrayNamed<%s>] ", v.scopeCheckedCSTypeName(types.Unalias(fieldType)))
		}

		t = array.Elem()
	}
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
