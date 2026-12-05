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
	"strings"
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
		v.recordForwarderAttributed(named.Obj().Pos(), holder, methodAccess, false, resultType, methodName, method.Name(), "", "this "+receiverParameter+params, "", signature, nil, "")
	}
}

// definedTypeHasPromotedEntry reports whether emitDefinedTypePromotedForwarders gives `named` an entry for the promoted
// method `method`, so a call site may bind it on named itself (its box overload included) instead of walking the embed.
// It decides from types alone, since a call site may sit in another package than the declaration: a defined type over
// a named struct SHARES that struct's underlying *types.Struct, so named is defined over another type exactly when the
// struct literal holding its fields belongs to a different declaration. That declaration is the type name in the
// fields' package scope, in the fields' file, closest before the first field.
func (v *Visitor) definedTypeHasPromotedEntry(named *types.Named, method *types.Func) bool {
	if named == nil || method == nil || named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
		return false
	}

	if !method.Exported() && method.Pkg() != named.Obj().Pkg() {
		return false
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok || structType.NumFields() == 0 || named.Obj().Parent() != named.Obj().Pkg().Scope() {
		return false
	}

	first := structType.Field(0)

	if first.Pkg() == nil {
		return false
	}

	fset := v.fset

	if fset == nil {
		return false
	}

	fieldFile := fset.File(first.Pos())

	if fieldFile == nil {
		return false
	}

	var declaring *types.Named

	scope := first.Pkg().Scope()

	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)

		if !ok || typeName.IsAlias() || fset.File(typeName.Pos()) != fieldFile || typeName.Pos() > first.Pos() {
			continue
		}

		candidate, ok := typeName.Type().(*types.Named)

		if !ok || candidate.Underlying() != named.Underlying() {
			continue
		}

		if declaring == nil || typeName.Pos() > declaring.Obj().Pos() {
			declaring = candidate
		}
	}

	if declaring == nil || declaring == named || declaring.TypeParams().Len() > 0 {
		return false
	}

	selection := types.NewMethodSet(types.NewPointer(named)).Lookup(method.Pkg(), method.Name())

	return selection != nil && len(selection.Index()) >= 2
}

// promotedEntryReceiver reports whether a receiver of type recvType reaches method through an entry of its own
// (definedTypeHasPromotedEntry), so its box binds the method like a method the type declares.
func (v *Visitor) promotedEntryReceiver(recvType types.Type, method *types.Func) bool {
	named, ok := types.Unalias(recvType).(*types.Named)

	return ok && v.definedTypeHasPromotedEntry(named, method)
}

// definedTypePromotedMethodExpression renders a method expression that selects one of a defined type's promoted-method
// entries, and "" for any other. The pointer type's pointer method and the value type's value method are the method
// group over the type's holder, whose entries have the delegate's receiver (a pointer method's `ж<T>` form comes from
// go2cs-gen beside its `ref` entry, as for a declared method). The pointer type's value method has no entry with a box
// receiver, so it forwards through a lambda marked as Go's wrapper, which dereferences the box: a nil pointer faults
// there, as Go's wrapper does.
func (v *Visitor) definedTypePromotedMethodExpression(sel *types.Selection, delegateType string, methodName string) string {
	if sel == nil || sel.Kind() != types.MethodExpr || len(sel.Index()) < 2 {
		return ""
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok {
		return ""
	}

	named := promotionNamed(sel.Recv())

	if !v.definedTypeHasPromotedEntry(named, fn) {
		return ""
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok {
		return ""
	}

	holder := v.typeMethodHolderRef(named)

	if holder == "" {
		return ""
	}

	_, exprRecvIsPointer := types.Unalias(sel.Recv()).(*types.Pointer)
	valueMethod := types.NewMethodSet(named).Lookup(fn.Pkg(), fn.Name()) != nil

	if !exprRecvIsPointer || !valueMethod {
		return fmt.Sprintf("((%s)(%s.%s))", delegateType, holder, methodName)
	}

	params := []string{"p0"}
	args := []string{v.methodExpressionWrapperReceiver(sel) + ".Value"}

	for i := 0; i < sig.Params().Len(); i++ {
		name := fmt.Sprintf("p%d", i+1)
		params = append(params, name)
		args = append(args, name)
	}

	return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, true), strings.Join(params, ", "),
		holder, methodName, strings.Join(args, ", "))
}

// typeMethodHolderRef is methodHolderRef for a method the converter writes beside named's declaration rather than one
// Go declares: the class holding named's methods, spelled for the file being converted.
func (v *Visitor) typeMethodHolderRef(named *types.Named) string {
	obj := named.Obj()

	if obj == nil || obj.Pkg() == nil {
		return ""
	}

	stays := methodsStayInPackageClass(named)
	bare := strings.TrimPrefix(v.holderTypeName(named), "@")

	if bare == "" && !stays {
		return ""
	}

	var packageClass string

	switch {
	case v.whiteboxProductionObject(obj):
		packageClass = "global::" + packageNamespace + "." + getSanitizedImport(v.options.testProductionName+PackageSuffix)
	case v.whiteboxBridgeObject(obj):
		packageClass = "global::" + packageNamespace + "." + v.options.testInternalBridgeName
	case obj.Pkg() != v.pkg:
		packageClass = "global::" + packageClassNamespace(obj.Pkg()) + "." + getSanitizedImport(obj.Pkg().Name()+PackageSuffix)
	default:
		packageClass = v.packageScopeClassName(obj)
	}

	if stays {
		return packageClass
	}

	return strings.TrimSuffix(packageClass, PackageSuffix) + TempVarMarker + bare
}
