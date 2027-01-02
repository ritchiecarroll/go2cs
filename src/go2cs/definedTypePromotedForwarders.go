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
	"go/token"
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
// value, so the two share a layout (golib's ReinterpretAliasing treats a single-field wrapper the same way). From there
// it walks the embed path Go's promotion walks, writing in place (definedTypeEntryPath). The body stands in the package class and its
// Go-named extension is a forwarder in the type's method holder, as emitPromotedInterfaceForwarders does for a
// struct's interface promotions. A method D declares itself is not promoted and has no entry. An unexported method of
// another package has one where it comes from an embedded interface that can be named from here (hasHiddenInterfaceEntry).
//
// A base that is a generic instantiation (`type D Gn[int]`, `type DG lib.Gen[int]`) takes entries as any other base:
// it is a closed type to see the receiver as, the walk reads the instantiation's fields, and the base's own promoted
// member is a member of that closed type. Before, D had no entry, so a struct embedding D lost the method silently
// (go2cs-gen ranked another embed's) or bound nothing (CS1929).
//
// A GENERIC defined type's entries (`type G[V any] cache[int, V]`) are generic methods over its own type parameters.
// Before, G had none, and the adapter of an interface it satisfies bound no method (CS1929).
//
// A type declared in a function body takes the entries as well, written where the type itself is lifted to, ahead of the
// function. Go lets no method be declared on it, so the promoted ones are all it has: without them a method value, a
// method expression and an interface over it bound nothing, and an assertion on a value of it answered false.
func (v *Visitor) emitDefinedTypePromotedForwarders(typeSpec *ast.TypeSpec, identType types.Type) {
	named, base, ok := v.definedTypeEntryTypes(typeSpec, identType)

	if !ok {
		return
	}

	pointerSet := types.NewMethodSet(types.NewPointer(named))
	valueSet := types.NewMethodSet(named)

	var holder, typeName, baseName, access string

	// A generic type's entries are generic methods over its own type parameters, as its declared methods are, and those of a
	// type local to a generic function over the function's parameters its lifted declaration binds.
	typeParams, constraints := v.getGenericDefinition(named)
	typeParams = v.liftedDeclTypeParams(named, typeParams)

	if v.inFunction {
		saved, savedIndent := v.outputBuilder, v.indentLevel
		v.outputBuilder, v.indentLevel = &strings.Builder{}, 0

		defer func() {
			v.currentFuncPrefix.WriteString(v.outputBuilder.String())
			v.outputBuilder, v.indentLevel = saved, savedIndent
		}()
	}

	for i := range pointerSet.Len() {
		selection := pointerSet.At(i)
		method, ok := v.definedTypeEntryCandidate(selection)

		if !ok {
			continue
		}

		if typeName == "" {
			holder = v.suffixHolderOf(named)

			if holder != "" {
				v.enterForwarderHolder(named)
				defer v.leaveHolder()
			}

			typeName = convertToCSTypeName(v.getAliasQualifiedTypeName(named, false))

			if typeParams != "" && !v.inFunction {
				// The declaration's own name carries its parameters with their constraints (`gdefined[T comparable]`).
				typeName, _, _ = strings.Cut(typeName, "<")
				typeName += typeParams
			}

			baseName = convertToCSTypeName(v.getAliasQualifiedTypeName(base, false))
			access = getGoAccess(named.Obj().Name())

			// A type declared in a function body is internal whatever its name (localTypeAccess): a public entry over
			// `type Alias Event` would be more accessible than its receiver (CS0051).
			if v.inFunction {
				access = "internal"
			}
		}

		signature := selection.Type().(*types.Signature)
		params, args, resultType := v.promotedForwarderSignature(signature)
		methodName := getMethodName(method, method.Name())

		methodAccess := getGoAccess(method.Name())

		if access == "internal" {
			methodAccess = "internal"
		}

		// A method in the VALUE method set is a value method, as Go has it; otherwise `this ref` is the pointer-receiver
		// shape, which golib reads as a pointer-set method.
		receiverParameter := typeName + " recvᴛ"

		pointerMethod := valueSet.Lookup(method.Pkg(), method.Name()) == nil

		if pointerMethod {
			receiverParameter = "ref " + receiverParameter
		}

		path, hasEntry := definedTypeEntryPath(named, base, method)

		if !hasEntry {
			continue
		}

		// The entry calls the method as an extension of the package that declares it, so that package's namespace must
		// be in scope even where the file reaches the package only through an aliased import (`using metav1 = …;`) and
		// calls none of its methods itself (k8s.io/api core/v1's `type List metav1.List`: CS1929).
		// collectMethodNamespaceUsings knows this set before the body is visited (definedTypeEntryMethods).
		v.addMethodPackageNamespaceUsing(method.Pkg())

		// The receiver seen as the base struct, then the embed path Go's promotion walks (definedTypeEntryPath)
		start := fmt.Sprintf("global::System.Runtime.CompilerServices.Unsafe.As<%s, %s>(ref recvᴛ)", typeName, baseName)
		receiver := crossPackagePromotionHop(start, false, base, path)

		if pointerMethod {
			receiver = v.definedTypeRefWalk(start, base, path)
		}

		// A method emitted with its BOX as the receiver (`this ж<T>`, packageDirectBoxReceiverMethods) binds only a box, and a
		// ref to the receiver's storage is not one (runtime's `type PallocData pallocData`, whose pallocBits methods take
		// `ж<pallocBits>`: CS1929). The walk then names each value embed's box through its accessor reference, as
		// go2cs-gen's own shim for such a promotion does (`Ꮡt.of(T.Ꮡembed).M()`). Where a pointer embed lies on the path
		// the walk starts from the receiver's storage, since that embed is a box itself; otherwise the entry takes the
		// receiver's box, the shape the target has (`this ж<D>`), seen as the base through golib's aliasing Reinterpret.
		if packageDirectBoxReceiverMethods[method.Origin()] {
			if pathHasPointerEmbed(path) {
				receiver = v.definedTypeBoxWalk(fmt.Sprintf("global::System.Runtime.CompilerServices.Unsafe.As<%s, %s>(ref recvᴛ)", typeName, baseName), false, base, path)
			} else {
				receiverParameter = fmt.Sprintf("%s<%s> %srecvᴛ", PointerPrefix, typeName, AddressPrefix)
				receiver = v.definedTypeBoxWalk(fmt.Sprintf("%srecvᴛ.Reinterpret<%s, %s>()", AddressPrefix, typeName, baseName), true, base, path)
			}
		}

		call := fmt.Sprintf("%s.%s(%s)", receiver, methodName, args)

		// The entry is a promoted method, as go2cs-gen's own forwarders are, and the mark says how deep: go2cs-gen
		// reads it as a method of the type, and where the type is embedded Go selects the shallowest method, which a
		// method the type declares outranks and the entry, Depth embeds further down, may not.
		promoted := fmt.Sprintf("[global::%s.GoPromoted(Depth = %d)] ", RootNamespace, len(selection.Index())-1)

		if !method.Exported() && method.Pkg() != v.pkg {
			mark, _ := v.promotedFromMark(method, identType, selectedEmbed(selection).Type())
			promoted += mark
		}

		v.outputBuilder.WriteString(v.newline)
		v.writeStringLn(v.outputBuilder, "// Go method set entry for '%s.%s()', which %s promotes from an embedded field; %s is defined over it.", named.Obj().Name(), method.Name(), base.Obj().Name(), named.Obj().Name())

		// Where the type's methods stay in the package class (methodsStayInPackageClass), the entry is the extension
		// method itself, as such a type's declared methods are.
		if holder == "" {
			v.writeStringLn(v.outputBuilder, "%s%s%s static %s %s%s(this %s%s)%s => %s;", promoted, goNameAttr(method.Name(), methodName), methodAccess, resultType, methodName, typeParams, receiverParameter, params, constraints, call)
			continue
		}

		v.writeStringLn(v.outputBuilder, "internal static %s %s%s(/*this*/ %s%s)%s => %s;", resultType, suffixBodyName(methodName), typeParams, receiverParameter, params, constraints, call)
		v.recordForwarderAttributed(named.Obj().Pos(), holder, methodAccess, false, resultType, methodName, method.Name(), typeParams, "this "+receiverParameter+params, constraints, signature, named.TypeParams(), promoted, v.needsNoInlining[method.Origin()])
	}
}

// definedTypeEntryTypes answers the defined type and the named struct it is defined over when typeSpec declares one that
// takes Go method set entries (emitDefinedTypePromotedForwarders): a `type D Base` over a named struct, non-generic or an
// instantiation of a generic one, at package level or in a function body.
func (v *Visitor) definedTypeEntryTypes(typeSpec *ast.TypeSpec, identType types.Type) (named, base *types.Named, ok bool) {
	if typeSpec.Assign.IsValid() {
		return nil, nil, false
	}

	named, ok = identType.(*types.Named)

	if !ok {
		return nil, nil, false
	}

	if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
		return nil, nil, false
	}

	base, ok = types.Unalias(v.info.TypeOf(typeSpec.Type)).(*types.Named)

	// A generic base is taken only as an instantiation (TypeParams stays set on one, so TypeArgs decides).
	if !ok || base.TypeParams().Len() > base.TypeArgs().Len() {
		return nil, nil, false
	}

	return named, base, true
}

// definedTypeEntryCandidate answers the method of a pointer method set selection that may take an entry: one promoted
// from an embedded field, and nameable from this package. definedTypeEntryPath then decides whether it has one.
func (v *Visitor) definedTypeEntryCandidate(selection *types.Selection) (*types.Func, bool) {
	if len(selection.Index()) < 2 {
		return nil, false
	}

	method, ok := selection.Obj().(*types.Func)

	if !ok || (!method.Exported() && method.Pkg() != v.pkg && !hasHiddenInterfaceEntry(selection, v.pkg)) {
		return nil, false
	}

	return method, true
}

// hasHiddenInterfaceEntry reports whether selection, an unexported method of another package in a defined type's method
// set, comes from an embedded interface that from can name: the entry calls the method on the interface, and is marked
// with it (promotedFromMark). No C# call names such a method elsewhere, but an assertion to the interface asks for it.
func hasHiddenInterfaceEntry(selection *types.Selection, from *types.Package) bool {
	method, ok := selection.Obj().(*types.Func)

	if !ok || hasUnexportedRival(selection.Recv(), method) {
		return false
	}

	field := selectedEmbed(selection)

	return field != nil && isNamedType(field.Type()) && types.IsInterface(field.Type()) && namedTypeVisibleFrom(field.Type(), from) && !typeContainsTypeParams(field.Type())
}

// selectedEmbed returns the embedded field that declares the method that selection selects, or nil where there is none.
func selectedEmbed(selection *types.Selection) (last *types.Var) {
	current := selection.Recv()

	for _, index := range selection.Index()[:len(selection.Index())-1] {
		if pointer, ok := types.Unalias(current).(*types.Pointer); ok {
			current = pointer.Elem()
		}

		st, ok := current.Underlying().(*types.Struct)

		if !ok {
			return nil
		}

		last = st.Field(index)
		current = last.Type()
	}

	return last
}

// definedTypeEntryMethods lists the methods emitDefinedTypePromotedForwarders writes an entry for in typeSpec's defined
// type, so collectMethodNamespaceUsings can know, before a file's body is visited, the namespaces those entries add.
func (v *Visitor) definedTypeEntryMethods(typeSpec *ast.TypeSpec, identType types.Type) []*types.Func {
	named, base, ok := v.definedTypeEntryTypes(typeSpec, identType)

	if !ok {
		return nil
	}

	var methods []*types.Func

	pointerSet := types.NewMethodSet(types.NewPointer(named))

	for i := range pointerSet.Len() {
		if method, ok := v.definedTypeEntryCandidate(pointerSet.At(i)); ok {
			if _, hasEntry := definedTypeEntryPath(named, base, method); hasEntry {
				methods = append(methods, method)
			}
		}
	}

	return methods
}

// definedTypeHasPromotedEntry reports whether emitDefinedTypePromotedForwarders gives `named` an entry for the promoted
// method `method`, so a call site may bind it on named itself (its box overload included) instead of walking the embed.
// It decides from types alone, since a call site may sit in another package than the declaration: a defined type over
// a named struct SHARES that struct's underlying *types.Struct, so named is defined over another type exactly when the
// struct literal holding its fields belongs to a different declaration. That declaration is the type name in the
// fields' package scope, in the fields' file, closest before the first field. A generic declaration is found by its
// first field, the origin of the instantiation's (`type D Gn[int]`), since an instantiation's struct is its own
// type; before, D's method expressions spelled no entry (CS0103 on the declaration's file class).
func (v *Visitor) definedTypeHasPromotedEntry(named *types.Named, method *types.Func) bool {
	if named == nil || method == nil {
		return false
	}

	// An instantiation has the entries of the generic type it instantiates.
	named, method = named.Origin(), method.Origin()

	if !method.Exported() && method.Pkg() != named.Obj().Pkg() {
		return false
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok || structType.NumFields() == 0 {
		return false
	}

	if named.Obj().Parent() != named.Obj().Pkg().Scope() {
		base := v.localDefinedTypeBase(named)

		if base == nil {
			return false
		}

		_, hasEntry := definedTypeEntryPath(named, base, method)

		return hasEntry
	}

	if v.fset == nil {
		return false
	}

	declaring := definedTypeDeclaringStruct(named, v.fset)

	if declaring == nil || declaring == named {
		return false
	}

	_, hasEntry := definedTypeEntryPath(named, declaring, method)

	return hasEntry
}

// localTypeSpecs lists the type declarations in the function bodies of file.
func (v *Visitor) localTypeSpecs(file *ast.File) []*ast.TypeSpec {
	var specs []*ast.TypeSpec

	if file == nil {
		return nil
	}

	for _, decl := range file.Decls {
		// A type declared at package level holds no other; a func literal in a package variable's value may.
		ast.Inspect(decl, func(node ast.Node) bool {
			if typeSpec, ok := node.(*ast.TypeSpec); ok {
				if obj := v.info.Defs[typeSpec.Name]; obj != nil && obj.Pkg() != nil && obj.Parent() != obj.Pkg().Scope() {
					specs = append(specs, typeSpec)
				}
			}

			return true
		})
	}

	return specs
}

// localDefinedTypeBase answers the named struct that a type declared in a function body of the file being converted is
// defined over, nil for one that declares its own struct. Only that file can name the type.
func (v *Visitor) localDefinedTypeBase(named *types.Named) *types.Named {
	if v.localDefinedTypeBases == nil {
		v.localDefinedTypeBases = map[types.Object]*types.Named{}

		for _, typeSpec := range v.localTypeSpecs(v.astFile) {
			if obj := v.info.Defs[typeSpec.Name]; obj != nil {
				if _, base, ok := v.definedTypeEntryTypes(typeSpec, obj.Type()); ok {
					v.localDefinedTypeBases[obj] = base
				}
			}
		}
	}

	return v.localDefinedTypeBases[named.Obj()]
}

// definedTypeDeclaringStruct answers the type whose declaration holds the struct literal named's fields belong to (see
// definedTypeHasPromotedEntry): named itself where it declares them, the type it is defined over otherwise, or nil.
// fset may be nil, for a caller that has none (methodsMayStayInPackageClass): the declaration closest before the first
// field is then found by position alone, which picks the same one, since every file of a FileSet takes a position range
// of its own and the declaring type sits in the field's file before it.
func definedTypeDeclaringStruct(named *types.Named, fset *token.FileSet) *types.Named {
	structType, ok := named.Underlying().(*types.Struct)

	if !ok || structType.NumFields() == 0 {
		return nil
	}

	first := structType.Field(0)

	if first.Pkg() == nil {
		return nil
	}

	var fieldFile *token.File

	if fset != nil {
		if fieldFile = fset.File(first.Pos()); fieldFile == nil {
			return nil
		}
	}

	var declaring *types.Named

	scope := first.Pkg().Scope()

	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)

		if !ok || typeName.IsAlias() || (fset != nil && fset.File(typeName.Pos()) != fieldFile) || typeName.Pos() > first.Pos() {
			continue
		}

		candidate, ok := typeName.Type().(*types.Named)

		if !ok {
			continue
		}

		if candidateStruct, isStruct := candidate.Underlying().(*types.Struct); candidate.TypeParams().Len() > 0 {
			if !isStruct || candidateStruct.NumFields() == 0 || candidateStruct.Field(0) != first.Origin() {
				continue
			}
		} else if candidate.Underlying() != named.Underlying() {
			continue
		}

		if declaring == nil || typeName.Pos() > declaring.Obj().Pos() {
			declaring = candidate
		}
	}

	return declaring
}

// definedTypeEntryPath decides how named's entry for the promoted method reaches it from the base struct, and whether
// named has an entry at all. The entry walks the embedded fields Go's selection walks, returned as path, when named's
// package can name every one of them: that is Go's promotion itself, and it is the only correct call where the base
// declares a method of the same name, which shadows the promoted one on the base but not on named (runtime's
// `type PallocData pallocData`, whose allocRange is pallocBits', not pallocData's own). It also needs no forwarder on the
// base, which go2cs-gen does not write for every embed (pallocBits is a defined array). Where a field on the path is
// another package's unexported field, the entry calls the base's own promoted forwarder instead (nil path: testing.B's
// `common`, CS0122 by name). A base that shadows the method there would bind its own method silently, so named then has
// no entry, and the call fails to compile rather than run the wrong method.
//
// The base has no such forwarder for a method of an INTERFACE that its own package cannot name either: over
// `struct{ lib.X }`, lib's `type X struct{ hid }` with an unexported interface hid, or `type X struct{ error }`, only X
// carries the member, which go2cs-gen writes in lib. The entry then walks to the last field on the path that can be
// named, X, and there is none where the path begins with a hidden field.
//
// Nor has the base a forwarder for a method promoted through a GENERIC type that it embeds itself (lib's
// `type X struct{ gen[int] }`), or that a type of another package below it embeds (hasPromotedMember), so named has no
// entry there: the bare declaration `type D lib.X` did not build (CS1929).
func definedTypeEntryPath(named, base *types.Named, method *types.Func) ([]*types.Var, bool) {
	selection := types.NewMethodSet(types.NewPointer(named)).Lookup(method.Pkg(), method.Name())

	if selection == nil || len(selection.Index()) < 2 {
		return nil, false
	}

	var path []*types.Var
	hidden := -1
	owner := named.Underlying()

	for _, index := range selection.Index()[:len(selection.Index())-1] {
		structType, isStruct := owner.(*types.Struct)

		if !isStruct || index >= structType.NumFields() {
			return nil, false
		}

		field := structType.Field(index)

		if hidden < 0 && !field.Exported() && field.Pkg() != named.Obj().Pkg() {
			hidden = len(path)
		}

		path = append(path, field)

		next := types.Unalias(field.Type())

		if pointer, isPointer := next.Underlying().(*types.Pointer); isPointer {
			next = types.Unalias(pointer.Elem())
		}

		owner = next.Underlying()
	}

	if hidden < 0 {
		return path, true
	}

	if last := path[len(path)-1]; types.IsInterface(owner) && !last.Exported() && last.Pkg() != named.Obj().Pkg() && last.Pkg() != base.Obj().Pkg() {
		return path[:hidden], hidden > 0
	}

	baseSelection := types.NewMethodSet(types.NewPointer(base)).Lookup(method.Pkg(), method.Name())

	// Compared by origin: a generic base's method set is read uninstantiated where a call site finds it
	// (definedTypeHasPromotedEntry).
	if baseSelection == nil || funcOrigin(baseSelection.Obj()) != funcOrigin(selection.Obj()) {
		return nil, false
	}

	return nil, hasPromotedMember(base, path)
}

// hasPromotedMember reports whether base, as go2cs-gen compiles it, has a member for the method that path's last embed
// declares. The generator writes one through every embed it reads in the source of base's own package, however deep. An
// embed of another package is compiled: base takes what that type has a member for itself. And no type has one through a
// GENERIC type that it embeds itself, so
//
//	type Over struct{ *G[string] }        // lib2: Over has no member for G's Pair
//	type hidden struct{ lib2.Over }       // lib
//	type Base struct{ hidden }            // lib: nor has Base, though G is three embeds down
//
// while Base has one where hidden embeds G itself, or where Over stands in lib too. A generic INTERFACE is no such type:
// its methods are forwarded in the converted code (emitPromotedInterfaceForwarders).
func hasPromotedMember(base *types.Named, path []*types.Var) bool {
	owner, readFromSource := base, false

	for _, field := range path {
		embed := promotionNamed(field.Type())

		if embed == nil {
			return true
		}

		if embed.TypeArgs().Len() > 0 && !readFromSource && !types.IsInterface(embed) {
			return false
		}

		readFromSource = embed.Obj().Pkg() == owner.Obj().Pkg()
		owner = embed
	}

	return true
}

// pathHasPointerEmbed reports whether an embed path holds a pointer embed.
func pathHasPointerEmbed(path []*types.Var) bool {
	for _, field := range path {
		if _, isPointer := types.Unalias(field.Type()).Underlying().(*types.Pointer); isPointer {
			return true
		}
	}

	return false
}

// definedTypeRefWalk is crossPackagePromotionHop for a method with a POINTER receiver: an embed that the zero-size layout
// makes readonly gives no `ref` receiver (CS0192), so that hop takes the accessor of its struct (zeroSizeEmbedAccessor),
// `Head.ᏑnoCopy(ref …)`, as the struct's own forwarder does. Without such an embed the walk is the same.
func (v *Visitor) definedTypeRefWalk(start string, base *types.Named, path []*types.Var) string {
	expr, from := start, 0
	var owner, fromOwner types.Type = base, base

	for i, field := range path {
		name := removeLeadingSanitizationMarker(embedHopName(field, owner))

		if accessor, ok := v.zeroSizeEmbedAccessor(owner, field, name); ok {
			expr = fmt.Sprintf("%s(ref %s)", accessor, crossPackagePromotionHop(expr, false, fromOwner, path[from:i]))
			from, fromOwner = i+1, field.Type()
		}

		owner = field.Type()
	}

	return crossPackagePromotionHop(expr, false, fromOwner, path[from:])
}

// definedTypeBoxWalk renders an embed path walked so that it ends at the BOX of the last embed, for a method that binds
// only a box: from a box, a value embed is named through its owner's accessor reference (`.of(Owner.Ꮡfield)`) and a
// pointer embed through the dereferenced box (`.Value.field`, itself a box); from storage, a pointer embed is a box and
// a value embed is storage again. The start is a box when isBox is set and the receiver's storage otherwise.
func (v *Visitor) definedTypeBoxWalk(start string, isBox bool, base *types.Named, path []*types.Var) string {
	expr := start
	owner := types.Type(base)

	for _, field := range path {
		name := getCoreSanitizedIdentifier(field.Name())

		if fieldCollidesWithOwnerType(field.Name(), owner) {
			name = typeCollidingFieldName(name)
		}

		_, isPointer := types.Unalias(field.Type()).Underlying().(*types.Pointer)

		switch {
		case isBox && !isPointer:
			ownerName := convertToCSTypeName(v.getAliasQualifiedTypeName(promotionNamed(owner), false))
			expr = fmt.Sprintf("%s.of(%s.%s%s)", expr, ownerName, AddressPrefix, removeLeadingSanitizationMarker(name))
		case isBox:
			expr += ".Value." + name
		default:
			expr += "." + name
			isBox = isPointer
		}

		owner = field.Type()
	}

	return expr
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

// funcOrigin answers a method object's generic origin, or the object itself.
func funcOrigin(obj types.Object) types.Object {
	if fn, ok := obj.(*types.Func); ok {
		return fn.Origin()
	}

	return obj
}
