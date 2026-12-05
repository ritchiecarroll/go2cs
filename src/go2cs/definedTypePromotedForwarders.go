// definedTypePromotedForwarders.go - Gbtc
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

// emitDefinedTypePromotedForwarders writes the Go method set entries a defined type over a named struct takes from that
// struct's embedded fields. Go gives `type D Outer` none of Outer's own methods but every method Outer PROMOTES, since
// the embedded fields belong to the struct type both share (go-sql-driver/mysql's `type TB testing.B; tb.Fatal(err)`,
// where Fatal comes from B's unexported `common`). go2cs-gen wraps D around an Outer and forwards its fields, never
// its methods, so before these entries a call through an unexported embed of another package bound nothing (CS1929),
// a value method was spelled through the embed's internal field (CS0122), and D's run-time method set lacked them all.
//
// Each entry calls the method on the receiver seen as the base struct: the wrapper's one instance field holds the base
// value, so the two share a layout (golib's ReinterpretAliasing treats a single-field wrapper the same way), and the
// call binds the base struct's own promoted forwarder, writing in place. The body stands in the package class and its
// Go-named extension is a forwarder in the type's method holder, as emitPromotedInterfaceForwarders does for a
// struct's interface promotions. A method D declares itself is not promoted and has no entry, and an unexported method
// of another package cannot be named from here, as for any cross-package promotion.
//
// Not covered: a generic defined type or base (the base's forwarders are generic over its own parameters), and a type
// declared in a function body (no method holder).
func (v *Visitor) emitDefinedTypePromotedForwarders(typeSpec *ast.TypeSpec, identType types.Type) {
	if v.inFunction || typeSpec.Assign.IsValid() {
		return
	}

	named, ok := identType.(*types.Named)

	if !ok || named.TypeParams().Len() > 0 {
		return
	}

	if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
		return
	}

	base, ok := types.Unalias(v.info.TypeOf(typeSpec.Type)).(*types.Named)

	if !ok || base.TypeParams().Len() > 0 || base.TypeArgs().Len() > 0 {
		return
	}

	pointerSet := types.NewMethodSet(types.NewPointer(named))
	valueSet := types.NewMethodSet(named)

	var holder, typeName, baseName, access string

	for i := range pointerSet.Len() {
		selection := pointerSet.At(i)

		if len(selection.Index()) < 2 {
			continue
		}

		method, ok := selection.Obj().(*types.Func)

		if !ok || (!method.Exported() && method.Pkg() != v.pkg) {
			continue
		}

		if typeName == "" {
			holder = v.suffixHolderOf(named)
			typeName = convertToCSTypeName(v.getAliasQualifiedTypeName(named, false))
			baseName = convertToCSTypeName(v.getAliasQualifiedTypeName(base, false))
			access = getGoAccess(named.Obj().Name())
		}

		signature := selection.Type().(*types.Signature)
		params, args, resultType := v.promotedForwarderSignature(signature)
		methodName := getSanitizedFunctionName(method.Name())

		methodAccess := getGoAccess(method.Name())

		if access == "internal" {
			methodAccess = "internal"
		}

		// A method in the VALUE method set is a value method, as Go has it; otherwise `this ref` is the pointer-receiver
		// shape, which golib reads as a pointer-set method.
		receiverParameter := typeName + " recvᴛ"

		if valueSet.Lookup(method.Pkg(), method.Name()) == nil {
			receiverParameter = "ref " + receiverParameter
		}

		call := fmt.Sprintf("global::System.Runtime.CompilerServices.Unsafe.As<%s, %s>(ref recvᴛ).%s(%s)", typeName, baseName, methodName, args)

		v.outputBuilder.WriteString(v.newline)
		v.writeStringLn(v.outputBuilder, "// Go method set entry for '%s.%s()', which %s promotes from an embedded field; %s is defined over it.", named.Obj().Name(), method.Name(), base.Obj().Name(), named.Obj().Name())

		// Where the type's methods stay in the package class (methodsStayInPackageClass), the entry is the extension
		// method itself, as such a type's declared methods are.
		if holder == "" {
			v.writeStringLn(v.outputBuilder, "%s%s static %s %s(this %s%s) => %s;", goNameAttr(method.Name(), methodName), methodAccess, resultType, methodName, receiverParameter, params, call)
			continue
		}

		v.writeStringLn(v.outputBuilder, "internal static %s %s(/*this*/ %s%s) => %s;", resultType, suffixBodyName(methodName), receiverParameter, params, call)
		v.recordForwarderAttributed(named.Obj().Pos(), holder, methodAccess, false, resultType, methodName, method.Name(), "", "this "+receiverParameter+params, "", signature, "")
	}
}
