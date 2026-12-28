// goTypeIdentity.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/token"
	"go/types"
	"sort"
	"strconv"
	"strings"
)

// goTypeListIdentity spells the type arguments of an instance as Go writes them, so that two lists have one text exactly
// when Go says their types are identical: `[3]int`, `string,<-chan example.com/shape.T`. types.TypeString does not do that. It writes the source's word for a type with
// two (byte and uint8, any and interface {}, an alias), a signature's parameter names and an interface's embedded
// interfaces, none of which count, and leaves out the package of an unexported field or method, which does. A type
// declared in a function goes by the name the converter lifts it to, since Go's own name can repeat in the package.
//
// The result is false where the text would not say which type it is: one depends on a type parameter, also as a type a
// generic function declares, or is another package's local type.
func (v *Visitor) goTypeListIdentity(typeArgs *types.TypeList) (string, bool) {
	text := &strings.Builder{}
	ok := v.writeGoTypeListIdentity(text, typeArgs)

	return text.String(), ok
}

func (v *Visitor) writeGoTypeIdentity(text *strings.Builder, t types.Type) bool {
	// An unexported name is its package's own.
	member := func(name string, pkg *types.Package) string {
		if pkg == nil || token.IsExported(name) {
			return name
		}

		return pkg.Path() + "." + name
	}

	// `struct {}`, `struct { a int }`, `struct { a int; b int }`.
	separator := func(i int) string {
		if i == 0 {
			return " "
		}

		return "; "
	}

	closing := func(members int) string {
		if members == 0 {
			return "}"
		}

		return " }"
	}

	switch typ := types.Unalias(t).(type) {
	case *types.Basic:
		if typ.Kind() == types.UnsafePointer {
			text.WriteString("unsafe.Pointer")
		} else {
			text.WriteString(types.Typ[typ.Kind()].Name())
		}

		return true
	case *types.Named:
		name := typ.Obj().Name()

		if pkg := typ.Obj().Pkg(); pkg != nil {
			if typ.Obj().Parent() != pkg.Scope() {
				scope := localTypeFuncScope(typ)

				if scope == nil || pkg != v.pkg || scopeHoldsTypeParams(scope) {
					return false
				}

				name = v.getCSharpTypeName(typ)
				name = name[strings.LastIndexByte(name, '.')+1:]
			}

			name = pkg.Path() + "." + name
		}

		text.WriteString(name)

		if typ.TypeArgs().Len() == 0 {
			return true
		}

		text.WriteString("[")
		ok := v.writeGoTypeListIdentity(text, typ.TypeArgs())
		text.WriteString("]")

		return ok
	case *types.Pointer:
		text.WriteString("*")
		return v.writeGoTypeIdentity(text, typ.Elem())
	case *types.Slice:
		text.WriteString("[]")
		return v.writeGoTypeIdentity(text, typ.Elem())
	case *types.Array:
		fmt.Fprintf(text, "[%d]", typ.Len())
		return v.writeGoTypeIdentity(text, typ.Elem())
	case *types.Map:
		text.WriteString("map[")
		ok := v.writeGoTypeIdentity(text, typ.Key())
		text.WriteString("]")

		return ok && v.writeGoTypeIdentity(text, typ.Elem())
	case *types.Chan:
		text.WriteString(map[types.ChanDir]string{types.SendRecv: "chan ", types.SendOnly: "chan<- ", types.RecvOnly: "<-chan "}[typ.Dir()])

		// chan (<-chan T), which would read as chan<- (chan T).
		if elem, ok := types.Unalias(typ.Elem()).(*types.Chan); ok && typ.Dir() == types.SendRecv && elem.Dir() == types.RecvOnly {
			text.WriteString("(")
			ok := v.writeGoTypeIdentity(text, elem)
			text.WriteString(")")

			return ok
		}

		return v.writeGoTypeIdentity(text, typ.Elem())
	case *types.Signature:
		text.WriteString("func")
		return v.writeGoSignatureIdentity(text, typ)
	case *types.Struct:
		text.WriteString("struct {")

		for i := range typ.NumFields() {
			field := typ.Field(i)
			text.WriteString(separator(i))

			if field.Embedded() {
				text.WriteString("embedded ")
			}

			text.WriteString(member(field.Name(), field.Pkg()) + " ")

			if !v.writeGoTypeIdentity(text, field.Type()) {
				return false
			}

			if tag := typ.Tag(i); tag != "" {
				text.WriteString(" " + strconv.Quote(tag))
			}
		}

		text.WriteString(closing(typ.NumFields()))

		return true
	case *types.Interface:
		methods := make([]*types.Func, typ.NumMethods())

		for i := range methods {
			methods[i] = typ.Method(i)
		}

		sort.Slice(methods, func(i, j int) bool { return methods[i].Id() < methods[j].Id() })
		text.WriteString("interface {")

		for i, method := range methods {
			text.WriteString(separator(i) + member(method.Name(), method.Pkg()))

			if !v.writeGoSignatureIdentity(text, method.Signature()) {
				return false
			}
		}

		text.WriteString(closing(len(methods)))

		return true
	}

	return false
}

// writeGoTypeListIdentity writes the type arguments of an instance.
func (v *Visitor) writeGoTypeListIdentity(text *strings.Builder, typeArgs *types.TypeList) bool {
	for i := range typeArgs.Len() {
		if i > 0 {
			text.WriteString(",")
		}

		if !v.writeGoTypeIdentity(text, typeArgs.At(i)) {
			return false
		}
	}

	return true
}

// writeGoSignatureIdentity writes a signature without its parameters' names, which its type does not have.
func (v *Visitor) writeGoSignatureIdentity(text *strings.Builder, signature *types.Signature) bool {
	list := func(tuple *types.Tuple, variadic bool) bool {
		text.WriteString("(")

		for i := range tuple.Len() {
			if i > 0 {
				text.WriteString(", ")
			}

			t := tuple.At(i).Type()

			if slice, ok := t.(*types.Slice); ok && variadic && i == tuple.Len()-1 {
				text.WriteString("...")
				t = slice.Elem()
			}

			if !v.writeGoTypeIdentity(text, t) {
				return false
			}
		}

		text.WriteString(")")

		return true
	}

	if !list(signature.Params(), signature.Variadic()) {
		return false
	}

	switch results := signature.Results(); results.Len() {
	case 0:
		return true
	case 1:
		text.WriteString(" ")
		return v.writeGoTypeIdentity(text, results.At(0).Type())
	default:
		text.WriteString(" ")
		return list(results, false)
	}
}

// scopeHoldsTypeParams reports whether a function's scope holds type parameters: a generic function's, or its receiver's.
func scopeHoldsTypeParams(scope *types.Scope) bool {
	for _, name := range scope.Names() {
		if typeName, ok := scope.Lookup(name).(*types.TypeName); ok {
			if _, ok := typeName.Type().(*types.TypeParam); ok {
				return true
			}
		}
	}

	return false
}
