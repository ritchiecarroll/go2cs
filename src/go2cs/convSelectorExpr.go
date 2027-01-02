// convSelectorExpr.go - Gbtc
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
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// convExprInLambdaContext renders expr with conversionInLambda forced on, so a deref-aliased
// pointer receiver/param inside it renders through its capturable box (`Ꮡp.Value`) rather than the
// uncapturable `ref var p` alias. Used when synthesizing a wrapping lambda for a method value whose
// receiver expression is captured (`kdf.hash.New` → `() => Ꮡkdf.Value.hash.New()`). Only the
// conversionInLambda flag is toggled — currentLambdaVars is preserved (not reset as
// enterLambdaConversion would), so an ENCLOSING lambda's captured-var renames still apply when the
// method value nests inside a func literal. Restored to the prior value afterward.
// receiverTempPrefix names the statement-level temp a method value's receiver is evaluated into
// when the receiver is not a bare ident (see hoistReceiverEvaluation). It is a prefix rather than a
// whole name so it shares getCapturedVarName's counter with the capture snapshots, which is what
// keeps `recvʗ1` from ever colliding with a real variable's `xʗ1`.
const receiverTempPrefix = "recv"

func (v *Visitor) convExprInLambdaContext(expr ast.Expr) string {
	if v.lambdaCapture == nil {
		return v.convExpr(expr, nil)
	}

	saved := v.lambdaCapture.conversionInLambda
	v.lambdaCapture.conversionInLambda = true
	result := v.convExpr(expr, nil)
	v.lambdaCapture.conversionInLambda = saved

	return result
}

// typeCollidingFieldName renames a struct field whose C# name would equal its enclosing
// struct's type name (C# forbids it — CS0542) by prefixing the disambiguation marker.
func typeCollidingFieldName(name string) string {
	// A Δ-prefixed name can never be a C# keyword, so a leading '@' keyword-escape is
	// dropped before composing — `Δ@file` is not a valid identifier ('@' only leads a
	// token; net parse.go's `type file struct{ file *os.File }`, CS1003 ×4). A
	// KEYWORD-family name (arrived '@'-escaped) has its enclosing TYPE Δ-renamed too
	// (`partial struct Δfile`, CS9056), so the member doubles the marker (ΔΔfile) to
	// still differ from the type (CS0542). Deterministic from the name alone, keeping
	// every declaration/access site consistent.
	if raw, wasEscaped := strings.CutPrefix(name, "@"); wasEscaped {
		return ShadowVarMarker + ShadowVarMarker + raw
	}

	// When the enclosing TYPE is itself Δ-renamed (nameCollisions: a name the emitter spells on its own,
	// or one C# reads as a keyword in a type position, `type union struct{ union int }`), a
	// single-marker field would EQUAL the renamed type (CS0542 again). Double the marker to differ,
	// matching the keyword-family branch above. The type is only single-Δ
	// (getCollisionAvoidanceIdentifier's non-reserved branch), so ΔΔ is unambiguous. A type named like
	// a METHOD of its package is not renamed (the method stands in its receiver's holder), so
	// internal/trace's `type Label struct{ Label string }` beside `func (e Event) Label()` declares
	// the field with one marker.
	if nameCollisions[name] {
		return ShadowVarMarker + ShadowVarMarker + name
	}

	return ShadowVarMarker + name
}

// fieldCollidesWithType reports whether a field selector's name equals the C# type name of the
// struct it belongs to (`type Node struct{ Node *Node }` → field `Node` in struct `Node`).
//
// A PROMOTED field is also renamed where it collides with the struct that DECLARES it: the declaration carries the
// rename, and the generator promotes the member under it. Go names the two differently where C# does not, so the
// promotion is legal Go: `type slice struct{ Δslice int }` declares ΔΔslice, and `type X struct{ slice }` reaches it
// as x.Δslice, emitted x.ΔΔslice (X's own Δslice is the embed).
func (v *Visitor) fieldCollidesWithType(sel *ast.Ident, x ast.Expr) bool {
	xType := v.info.TypeOf(x)

	if fieldCollidesWithOwnerType(sel.Name, xType) {
		return true
	}

	if xType == nil {
		return false
	}

	field, path, _ := types.LookupFieldOrMethod(xType, true, v.pkg, sel.Name)

	if _, isField := field.(*types.Var); !isField || len(path) < 2 {
		return false
	}

	owner := xType

	for _, index := range path[:len(path)-1] {
		structType, isStruct := derefStructUnderlying(owner)

		if !isStruct || index >= structType.NumFields() {
			return false
		}

		owner = structType.Field(index).Type()
	}

	return fieldCollidesWithOwnerType(sel.Name, owner)
}

// derefStructUnderlying is the struct under t, through one pointer.
func derefStructUnderlying(t types.Type) (*types.Struct, bool) {
	if ptr, isPtr := t.Underlying().(*types.Pointer); isPtr {
		t = ptr.Elem()
	}

	structType, isStruct := t.Underlying().(*types.Struct)

	return structType, isStruct
}

// fieldCollidesWithOwnerType is fieldCollidesWithType's answer from the owning struct's TYPE, for a field reached
// where no AST expression names its owner (a hop of an embed path; see crossPackagePromotionHop).
func fieldCollidesWithOwnerType(fieldName string, xType types.Type) bool {
	if xType == nil {
		return false
	}

	if ptr, ok := xType.Underlying().(*types.Pointer); ok {
		xType = ptr.Elem()
	}

	// The type-parameter rule holds for EVERY struct, lifted ones included (an anonymous `struct{ K K; V V }` in a
	// generic function lifts to `entries_R0<K, V>`), so it is asked before the package-level gate below.
	if fieldCollidesWithTypeParam(fieldName, xType) {
		return true
	}

	// An alias owner (zaptest's `type Buffer = ztest.Buffer`) answers for the type it denotes: the field was
	// renamed against THAT declaration, and the access must spell the same name (CS0117 otherwise).
	named, ok := types.Unalias(xType).(*types.Named)

	if !ok {
		return false
	}

	// Only a package-level named type keeps its Go name as the C# type name. A function-local
	// (or otherwise lifted) type is emitted under a qualified name (e.g. `Uncommon_u`), so its
	// field does not collide in C# even when the Go field and type names match — and
	// visitStructType only renames the field declaration in the package-level case.
	obj := named.Obj()

	if obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return false
	}

	return fieldCollidesWithTypeObject(fieldName, obj)
}

// fieldCollidesWithTypeParam reports whether a field of a GENERIC struct is named like one of the type parameters
// its C# declaration binds (`type Pair[K comparable, V any] struct{ K K; V V }`). Go keeps the two apart; C# declares
// a type parameter in the type's member space, so the field is CS0102 ("already contains a definition for 'K'"). The
// field takes the same rename as a field named like its struct (typeCollidingFieldName), and every site that reads
// the type-name rule reads this one beside it, so declaration, access, keyed literal and value-clone stamp agree.
// The type parameter keeps its Go name: it is spelled at every use of it, and the field only at its own.
//
// The parameters a declaration binds are a named type's own and, for a LIFTED struct (an anonymous struct, or a
// type declared in a generic function), the enclosing function's parameters its fields use, which is exactly the
// list the lifted declaration binds. Both are read from the type alone, so an access site answers as the declaration
// does, an instantiated copy of the struct included.
func fieldCollidesWithTypeParam(goFieldName string, owner types.Type) bool {
	if owner == nil {
		return false
	}

	collides := func(name string) bool {
		return name == goFieldName || strings.TrimPrefix(getCoreSanitizedIdentifier(goFieldName), "@") == strings.TrimPrefix(getCoreSanitizedIdentifier(name), "@")
	}

	if named, ok := types.Unalias(owner).(*types.Named); ok {
		typeParams := named.Origin().TypeParams()

		for i := range typeParams.Len() {
			if collides(typeParams.At(i).Obj().Name()) {
				return true
			}
		}
	}

	structType, ok := types.Unalias(owner).Underlying().(*types.Struct)

	if !ok {
		return false
	}

	// The lift of a generic declaration can be declared by another one of the same shape, with parameters of other names
	// (genericStructLift.go): every use of the shape answers for all of them.
	if unnamed, ok := types.Unalias(owner).(*types.Struct); ok {
		if lift, _ := genericStructLiftOf(unnamed); lift != nil {
			return slices.ContainsFunc(genericStructLiftParamNames(lift.shape), collides)
		}
	}

	// A field's ORIGIN is its declaration's: an instantiated copy of a lifted struct (`entries[string, int]`'s result,
	// `struct{ K string; V int }`, emitted `entries_R0<@string, nint>`) carries no type parameter of its own, and the
	// declaration it names still binds K and V. liftCapturedTypeParams is the walk the lifted declaration's own list
	// comes from.
	for i := range structType.NumFields() {
		for _, typeParam := range liftCapturedTypeParams(structType.Field(i).Origin().Type()) {
			if collides(typeParam.Obj().Name()) {
				return true
			}
		}
	}

	return false
}

// fieldCollidesWithTypeName is the one rule, read by the field's declaration and by every access, for
// whether a field of a package-level struct is renamed (typeCollidingFieldName) away from its struct's
// name. It holds when:
//   - the GO names are equal (`type Node struct{ Node *Node }`);
//   - the EMITTED names are equal, which C# forbids (CS0542) whatever the Go names are: runtime-style
//     `type slice struct{ Δslice int }` emits the type `Δslice` (a golib reserved name) and the field
//     `Δslice` (a Δ-led Go name is emitted as written), and a keyword's `@` escape is not part of the
//     name (`@file` is `file`);
//   - the sanitized names are equal, the access sites' rule before the Go-name and emitted-name cases
//     were written down, kept so no access changes spelling (`type file struct{ file *os.File }`: the
//     type `Δfile`, the field `@file`).
//
// A Δ-led Go name is never compared with its marker removed: `type Δv struct{ v int }` declares the
// field `v` in the struct `Δv`, which C# accepts, so it is not renamed.
func fieldCollidesWithTypeName(goFieldName string, goTypeName string) bool {
	if goFieldName == goTypeName {
		return true
	}

	typeName := getSanitizedIdentifier(goTypeName)

	if strings.TrimPrefix(getCoreSanitizedIdentifier(goFieldName), "@") == strings.TrimPrefix(typeName, "@") {
		return true
	}

	return getSanitizedIdentifier(goFieldName) == typeName
}

// fieldCollidesWithTypeObject is fieldCollidesWithTypeName for a field of the package-level type obj, or of the struct type that
// obj's type is defined over: `type expr struct{ expr any }` declares its field Δexpr, and `type andExpr expr` (mna/pigeon's
// parsers) has that field, with that name. So does `type D Duration` over `type Duration struct{ time.Duration }`.
func fieldCollidesWithTypeObject(goFieldName string, obj *types.TypeName) bool {
	if fieldCollidesWithTypeName(goFieldName, obj.Name()) {
		return true
	}

	declaring := structDeclaringType(obj)

	return declaring != nil && declaring != obj && fieldCollidesWithTypeName(goFieldName, declaring.Name())
}

// structDeclaringTypes holds structDeclaringType's answers: *types.TypeName to *types.TypeName.
var structDeclaringTypes sync.Map

// structDeclaringType returns the package-level type whose declaration writes the struct that obj's type is made of: obj itself, or
// the type a chain of definitions ends at, in this package or another. Nil when obj's type is no struct, has no field, or the
// declaration is not found. go/types keeps no such link, but a field keeps its position, and the declaration is the type name
// that stands last before it.
func structDeclaringType(obj *types.TypeName) *types.TypeName {
	if known, ok := structDeclaringTypes.Load(obj); ok {
		return known.(*types.TypeName)
	}

	var declaring *types.TypeName

	if structType, ok := obj.Type().Underlying().(*types.Struct); ok && structType.NumFields() > 0 {
		if first := structType.Field(0); first.Pkg() != nil && first.Pos().IsValid() {
			scope := first.Pkg().Scope()

			for _, name := range scope.Names() {
				candidate, isType := scope.Lookup(name).(*types.TypeName)

				if isType && !candidate.IsAlias() && candidate.Pos() < first.Pos() && (declaring == nil || candidate.Pos() > declaring.Pos()) {
					declaring = candidate
				}
			}

			// The name found is the declaration's only when its struct has this very field.
			if declaring != nil {
				own, isStruct := declaring.Type().Underlying().(*types.Struct)

				if !isStruct || own.NumFields() == 0 || own.Field(0).Pos() != first.Pos() {
					declaring = nil
				}
			}
		}
	}

	structDeclaringTypes.Store(obj, declaring)

	return declaring
}

// structGoAccess is the access of the struct a promoted forwarder extends: Go's rule over a package-level
// struct's Go name (getGoAccess), and the emitted name's for a lifted one.
func structGoAccess(owner types.Type, structTypeName string) string {
	if named, ok := types.Unalias(owner).(*types.Named); ok {
		if obj := named.Obj(); obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
			return getGoAccess(obj.Name())
		}
	}

	return getAccess(structTypeName)
}

// forwardedStructAccess is structGoAccess, except for a struct whose declaration is written `internal`: a type declared
// in a function is, whatever its lifted name reads as (`ReorderModels_Dependency` starts with the letter of the
// function ReorderModels), and a public forwarder that takes it is CS0051.
func forwardedStructAccess(declared string, owner types.Type, structTypeName string) string {
	if strings.TrimSpace(declared) == "internal" {
		return "internal"
	}

	return structGoAccess(owner, structTypeName)
}

// structFieldDeclCollides is fieldCollidesWithOwnerType for a field's DECLARATION, where the owner may be a
// lifted (function-local or anonymous) struct emitted under the composed name structTypeName. A
// package-level struct reads the rule its accesses read; a lifted one keeps the declaration's compare
// against its emitted name, which its accesses never rename (fieldCollidesWithOwnerType answers false).
func structFieldDeclCollides(goFieldName string, owner types.Type, structTypeName string) bool {
	if named, ok := types.Unalias(owner).(*types.Named); ok {
		if obj := named.Obj(); obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
			return fieldCollidesWithTypeObject(goFieldName, obj) || fieldCollidesWithTypeParam(goFieldName, named)
		}
	}

	if fieldCollidesWithTypeParam(goFieldName, owner) {
		return true
	}

	return strings.TrimPrefix(getCoreSanitizedIdentifier(goFieldName), "@") == strings.TrimPrefix(strings.TrimPrefix(structTypeName, ShadowVarMarker), "@")
}

// valueMethodHasBoxTwin reports whether go2cs-gen's RecvGenerator gives the VALUE-receiver method fn a
// `fn(this ж<T> Ꮡv, …)` twin, so that a call through a pointer can be written `p.M()` as Go writes it.
// The twin dereferences the box inside its body, after the call's arguments are evaluated, and calls
// fn on that copy: Go's order (`p.M(f())` copies *p after f runs), and a nil box fails exactly as
// `(~p)` fails. The twin is guaranteed, and the call binds it, unless:
//   - fn's package is one the converter never emits (nonConvertedStdLibPackages): a hand-owned
//     package (`[assembly: GoHandOwnedPackage]`) gets no twins, so testing's BenchmarkResult methods
//     keep `(~p)`;
//   - fn's C# name is a member of ж<T> or of a golib extension over it (fieldAccessCollisions.txt):
//     C# binds the box's instance member before any extension, so `p.Value()` would not reach fn;
//   - fn is hand-owned by registry (manualConversionTypes, manualConversionFuncs), or its receiver is
//     a type a hand-owned file of this package declares (isHandOwnedType): such a body's receiver
//     form is the hand author's, so the call keeps the spelling that does not depend on it.
//
// Hand-owned value methods outside those registries are declared `this T` in their package class and
// get their twin like any converted method.
func (v *Visitor) valueMethodHasBoxTwin(fn *types.Func, sig *types.Signature) bool {
	if fn.Pkg() == nil || isNonConvertedStdLibPackage(fn.Pkg().Path()) {
		return false
	}

	if fieldAccessCollisions[removeLeadingSanitizationMarker(getCoreSanitizedIdentifier(fn.Name()))] {
		return false
	}

	named, ok := types.Unalias(sig.Recv().Type()).(*types.Named)

	if !ok || isHandOwnedType(named) {
		return false
	}

	pkgPath := resolveGorootVendoredPath(fn.Pkg().Path())
	recvName := named.Origin().Obj().Name()

	if typeNames, ok := manualConversionTypes[pkgPath]; ok && typeNames[recvName] {
		return false
	}

	if funcScopes, ok := manualConversionFuncs[pkgPath]; ok {
		if scope, listed := funcScopes[recvName+"."+fn.Name()]; listed && scope.includes(v.options.targetPlatform) {
			return false
		}
	}

	return true
}

// identBoxExpr renders the box `Ꮡ<name>` of an identifier whose box is declared in scope. The box is `Ꮡ` plus the
// DECLARING-scope box-base name, which differs between a deref-aliased pointer param and an escaping value LOCAL. A
// deref-aliased pointer is declared `ref var <shadow-name> = ref Ꮡ<raw>.Value` (its box keeps the RAW name;
// visitFuncDecl / heap decls never shadow-rename the `Ꮡ` companion), so for a collision-renamed param `p`→`Δp` the box
// is `Ꮡp`. A heap-boxed value LOCAL is the OPPOSITE — it is declared `ref var <shadow-name> = ref heap(new T(), out var
// Ꮡ<shadow-name>)`, so a shadow-renamed `b`→`bΔ1` keeps its box under the RENDERED name `ᏑbΔ1` (crypto/x509
// marshalCertificate's inner `var b cryptobyte.Builder`, renamed to dodge the outer method's own `b`). Using the raw
// name for the local emitted `Ꮡb`, colliding with the outer `b`'s box declared later (CS0841/CS0103). boxBaseName
// resolves the correct box base for each — but it must read the var's DECLARING name, not the current lambda's capture
// remap: a heap-boxed local captured by a closure keeps its box under the declaring name (`Ꮡonce`, the box is captured
// directly), NOT the value-snapshot capture name `onceʗ1` (there is no `Ꮡonceʗ1` box — CS0103, sync OnceFunc).
// Disable conversionInLambda across the boxBaseName call so getIdentName falls to the shadowing name (`bΔ1`) or raw
// name (`once`), never the capture form. The box base is substituted only when the identifier renders as something
// other than its raw name (shadow-renamed local, collision-renamed param, or a capture form); boxBaseName returns the
// raw name for an unrenamed var.
func (v *Visitor) identBoxExpr(ident *ast.Ident) string {
	recvExpr := v.convExpr(ident, nil)

	if recvExpr != ident.Name {
		savedInLambda := false
		if v.lambdaCapture != nil {
			savedInLambda = v.lambdaCapture.conversionInLambda
			v.lambdaCapture.conversionInLambda = false
		}
		recvExpr = v.boxBaseName(ident)
		if v.lambdaCapture != nil {
			v.lambdaCapture.conversionInLambda = savedInLambda
		}
	}

	return AddressPrefix + recvExpr
}

// unboxedArrayElementReceiver reports whether a method receiver is an element of an array (at any depth of value
// fields and array elements, receiverStorageRoot's walk) whose root variable has no heap box, so no box spelling of
// the element's address resolves.
func (v *Visitor) unboxedArrayElementReceiver(expr ast.Expr) bool {
	if _, isPtr := v.info.TypeOf(expr).Underlying().(*types.Pointer); isPtr {
		return false
	}

	hasIndex := false

	for e := expr; ; {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
			continue
		case *ast.SelectorExpr:
			e = x.X
			continue
		case *ast.IndexExpr:
			hasIndex = true
			e = x.X
			continue
		}

		break
	}

	if !hasIndex {
		return false
	}

	root := v.receiverStorageRoot(expr)

	return root != nil && !v.isHeapBoxedExpr(root)
}

// selectorTargetIsDirectBoxMethod reports whether the method a selector names is emitted with the
// BOX as its receiver (`this ж<T>`) rather than as a `[GoRecv] ref` extension. Such a target binds
// only a real `ж<T>`, so a caller that would otherwise prefer a plain addressable member chain must
// keep the box form. Origin-keyed, matching packageDirectBoxReceiverMethods' interning.
func (v *Visitor) selectorTargetIsDirectBoxMethod(selectorExpr *ast.SelectorExpr) bool {
	funcObj, isFunc := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	return isFunc && packageDirectBoxReceiverMethods[funcObj.Origin()]
}

// structFieldBoxName returns the member name for a struct field's box accessor (`Type.Ꮡ<member>`),
// matching the field's DECLARED C# name (visitStructType uses getCoreSanitizedIdentifier plus the
// type-colliding rename) and the TypeGenerator's `Ꮡ<member>` static. It deliberately does NOT apply
// the package-level nameCollisions rename (the type-vs-method `Δ` prefix) that convExpr/convIdent
// would: a struct field is struct-scoped, so a field named like a package type/method (`trace`,
// `stack`, `p`) is declared unrenamed (`trace`) — emitting `ᏑΔtrace` here would not match the
// generated `Ꮡtrace` static (CS0117). The leading '@' keyword-escape is stripped (`Ꮡ@base` is
// invalid — '@' only leads; the generator strips it the same way via GetUnsanitizedIdentifier).
func (v *Visitor) structFieldBoxName(sel *ast.Ident, structExpr ast.Expr) string {
	return removeLeadingSanitizationMarker(v.structFieldMemberName(sel, structExpr))
}

// structFieldMemberName returns a struct field's C# name as its declaration spells it, for a member access
// (`x.<member>`): structFieldBoxName's name with the leading '@' keyword-escape KEPT. A field named after a C# keyword
// (an embedded `base`, `object` or `string`) is declared `@base`, so `x.base` does not compile (CS1001); only the
// `Ꮡ<member>` accessor, where '@' cannot stand mid-token, drops it.
func (v *Visitor) structFieldMemberName(sel *ast.Ident, structExpr ast.Expr) string {
	name := getCoreSanitizedIdentifier(sel.Name)

	if v.fieldCollidesWithType(sel, structExpr) {
		name = typeCollidingFieldName(name)
	}

	return name
}

// embedHopName is the member name of a hop of an embed path, as the hop's own struct declares it. The path's receiver
// expression does not say it: with `type Header struct{ in.Header }`, whose field is ΔHeader, `type Inline struct{ mid.Header }`
// reaches in.Header through `Inline.ᏑHeader` and then `mid.Header.ᏑΔHeader`.
func embedHopName(hop *types.Var, owner types.Type) string {
	name := getCoreSanitizedIdentifier(hop.Name())

	if fieldCollidesWithOwnerType(hop.Name(), owner) {
		name = typeCollidingFieldName(name)
	}

	return name
}

// overlappingInterfaceMethodOwner returns the interface a method selection must be called on when the receiver is an
// interface that reaches the method through two or more DISTINCT declaring interfaces, and nil otherwise. Go accepts the
// overlap (identical signatures, Go 1.14), and go/types resolves the selection to one of them, the receiver of the
// selected method. C# emits each embedded interface as a base interface and its methods only where they are declared,
// so its lookup finds two members and the bare call is ambiguous (CS0121). One declaring interface reached by two
// embed paths is not an overlap: C# finds the same member twice and binds it. A type-parameter receiver keeps its own
// constraint dispatch.
func overlappingInterfaceMethodOwner(sel *types.Selection) types.Type {
	if sel == nil || sel.Kind() != types.MethodVal {
		return nil
	}

	recv := types.Unalias(sel.Recv())

	if _, isTypeParam := recv.(*types.TypeParam); isTypeParam {
		return nil
	}

	iface, isInterface := recv.Underlying().(*types.Interface)

	if !isInterface {
		return nil
	}

	owners := interfaceMethodDeclarers(recv, iface, sel.Obj().Name())

	if len(owners) < 2 {
		return nil
	}

	if fn, isFunc := sel.Obj().(*types.Func); isFunc {
		if sig, isSig := fn.Type().(*types.Signature); isSig && sig.Recv() != nil {
			for _, owner := range owners {
				if types.Identical(owner, sig.Recv().Type()) {
					return owner
				}
			}
		}
	}

	return owners[0]
}

// interfaceMethodDeclarers returns the distinct interfaces, in embedding order, that DECLARE the named method in the
// interface owner (whose underlying type is iface): owner itself when it declares the method, else the declarers of
// each embedded interface. A union or non-interface embedded term (a constraint) declares no methods.
func interfaceMethodDeclarers(owner types.Type, iface *types.Interface, name string) []types.Type {
	for i := 0; i < iface.NumExplicitMethods(); i++ {
		if iface.ExplicitMethod(i).Name() == name {
			return []types.Type{owner}
		}
	}

	var declarers []types.Type

	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded := types.Unalias(iface.EmbeddedType(i))
		embeddedIface, isInterface := embedded.Underlying().(*types.Interface)

		if !isInterface {
			continue
		}

	nextDeclarer:
		for _, declarer := range interfaceMethodDeclarers(embedded, embeddedIface, name) {
			for _, known := range declarers {
				if types.Identical(known, declarer) {
					continue nextDeclarer
				}
			}

			declarers = append(declarers, declarer)
		}
	}

	return declarers
}

// crossPackageValuePromotion returns the embedded fields a selection walks when it promotes a concrete VALUE-receiver
// method through an embed path in which some HOP crosses packages (the embedding type and the embedded type are declared
// in different packages); nil otherwise. go2cs-gen promotes no method across packages -- a metadata embed promotes FIELDS
// only (see the pointer-embed arm below) -- so such a method has no forwarder to bind, and the bare `x.M()` binds nothing
// or an unrelated same-named extension (CS1929; golang-jwt's NumericDate, which embeds time.Time and calls Truncate and
// Add). The explicit walk, `x.Time.M()`, is itself legal Go and equivalent. A path of same-package hops keeps its
// generated forwarder, and a pointer-receiver or interface method keeps its own arm.
//
// The walk ends before the first hop the selecting package `from` cannot name: an UNEXPORTED embed of another package
// (`counter` in `type h struct{ *lib.Plain }` over `type Plain struct{ counter }`). C# keeps that field `internal`
// (CS0122 on `p.Plain.Value.counter.Read()`), and Go lets the selection through only because the method is promoted;
// the struct holding that field is declared in the field's own package, which forwards the method on it, so the call
// binds there: `p.Plain.Value.Read()`. A path ended before it crosses no package is that forwarder's alone (nil).
func crossPackageValuePromotion(sel *types.Selection, from *types.Package) []*types.Var {
	if sel == nil || (sel.Kind() != types.MethodVal && sel.Kind() != types.MethodExpr) || len(sel.Index()) < 2 {
		return nil
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok || fn.Pkg() == nil {
		return nil
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
		return nil
	}

	var path []*types.Var
	crosses := false
	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		ownerNamed := promotionNamed(owner)
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		// A struct written in place has no name, and is a method expression's operand (`struct{ time.Duration }.String`).
		if !ok || ownerNamed == nil && sel.Kind() != types.MethodExpr || idx >= structType.NumFields() {
			return nil
		}

		field := structType.Field(idx)
		fieldNamed := promotionNamed(field.Type())

		if !field.Embedded() || fieldNamed == nil {
			return nil
		}

		// An embed that is a defined type over another package's struct (`type S struct{ Local }` over `type Local lib.Outer`)
		// has the entries of that struct's promotions itself (definedTypePromotedForwarders.go). S has none, so a method
		// EXPRESSION on it, `S.Get`, walks to the embed; samePackagePromotion turns this path down as well.
		if sel.Kind() == types.MethodExpr && len(path) > 0 && ownerNamed != nil && ownerNamed.Obj().Pkg() != field.Pkg() {
			crosses = true
		}

		if !field.Exported() && field.Pkg() != nil && field.Pkg() != from {
			break
		}

		// A hop crosses where the struct DECLARING the field and the embedded type are in different packages. That is
		// the field's own package, not the owner's: a defined type over another package's struct (`type Local
		// lib.Outer`) shares its fields, and a promotion through lib's own embed is forwarded for it
		// (emitDefinedTypePromotedForwarders) as it is for lib.Outer.
		if field.Pkg() != fieldNamed.Obj().Pkg() {
			crosses = true
		}

		path = append(path, field)
		owner = field.Type()
	}

	if !crosses {
		return nil
	}

	return path
}

// samePackagePromotion reports whether a method EXPRESSION selects a concrete method promoted through an embed path
// whose every hop stays in one package: the promotions go2cs-gen forwards from the struct's own promoted-method class.
// A path with a hop that crosses packages is crossPackageValuePromotion's or crossPackagePointerPromotion's, and a method
// an embedded interface promotes has no forwarder.
func samePackagePromotion(sel *types.Selection) bool {
	if sel == nil || sel.Kind() != types.MethodExpr || len(sel.Index()) < 2 {
		return false
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok || fn.Pkg() == nil {
		return false
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) {
		return false
	}

	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		ownerNamed := promotionNamed(owner)
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return false
		}

		field := structType.Field(idx)
		fieldNamed := promotionNamed(field.Type())

		// A struct written in place (`struct{ T }.m`) has no name; its embeds are declared where it is written, and its
		// lift has forwarders as a named struct does. promotedMethodClass names no class for it, so a lambda calls one.
		ownerPkg := field.Pkg()

		if ownerNamed != nil {
			ownerPkg = ownerNamed.Obj().Pkg()
		}

		if !field.Embedded() || fieldNamed == nil || ownerPkg != fieldNamed.Obj().Pkg() {
			return false
		}

		owner = field.Type()
	}

	return true
}

// promotedMethodClass spells the class go2cs-gen writes a struct's promoted-method forwarders into, for the file being
// converted: the struct's package class with its `_package` ending replaced by the struct's name between two markers
// and `pkg` (`mainᴛouterᴛpkg`; StructTypeTemplate.PromotedHostClassName in go2cs-gen, which this must follow). The
// class sits beside the package class, so a struct of the class being emitted needs no qualifier and any other takes
// its package class's own namespace. A wrong spelling here is a CS0103 at the first method expression that uses it.
func (v *Visitor) promotedMethodClass(recv types.Type) string {
	named := promotionNamed(recv)

	if named == nil || named.Obj() == nil || named.Obj().Pkg() == nil {
		return ""
	}

	obj := named.Obj()

	// The struct's own C# identifier, as every reference to the type renders it: without its qualifier, its type
	// arguments (a generic struct's forwarders are generic methods of a non-generic class) and a keyword's `@`.
	structName := convertToCSTypeName(v.getCSharpTypeName(named))

	if open := strings.Index(structName, "<"); open != -1 {
		structName = structName[:open]
	}

	structName = strings.TrimPrefix(structName[strings.LastIndex(structName, ".")+1:], "@")

	var qualifier, packageClass string

	switch {
	case v.whiteboxProductionObject(obj):
		qualifier = "global::" + packageNamespace + "."
		packageClass = getSanitizedImport(v.options.testProductionName + PackageSuffix)
	case v.whiteboxBridgeObject(obj):
		qualifier = "global::" + packageNamespace + "."
		packageClass = v.options.testInternalBridgeName
	case obj.Pkg() != v.pkg:
		qualifier = "global::" + packageClassNamespace(obj.Pkg()) + "."
		packageClass = getSanitizedImport(obj.Pkg().Name() + PackageSuffix)
	default:
		packageClass = v.packageScopeClassName(obj)
	}

	if structName == "" || !strings.HasSuffix(packageClass, PackageSuffix) {
		return ""
	}

	return qualifier + strings.TrimSuffix(packageClass, PackageSuffix) + TempVarMarker + structName + TempVarMarker + "pkg"
}

func promotionDeref(t types.Type) types.Type {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		return ptr.Elem()
	}

	return t
}

func promotionNamed(t types.Type) *types.Named {
	named, _ := types.Unalias(promotionDeref(t)).(*types.Named)
	return named
}

// crossPackagePromotionHop renders the explicit walk of a crossPackageValuePromotion path from a rendered base whose Go
// type is baseType: a base that renders as a raw ж box (a pointer the rendering has not already dereferenced) goes
// through `.Value` first, each hop names its embed field as the struct declaration names it, and a POINTER embed is
// dereferenced (`.Value`) so the next hop, or the value-receiver method, sees the pointee.
func crossPackagePromotionHop(base string, baseIsBox bool, baseType types.Type, path []*types.Var) string {
	expr := base

	if baseIsBox {
		expr += ".Value"
	}

	owner := baseType

	for _, field := range path {
		name := getCoreSanitizedIdentifier(field.Name())

		if fieldCollidesWithOwnerType(field.Name(), owner) {
			name = typeCollidingFieldName(name)
		}

		expr += "." + name

		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			expr += ".Value"
		}

		owner = field.Type()
	}

	return expr
}

// crossPackagePointerPromotion is crossPackageValuePromotion's POINTER-receiver counterpart, for method EXPRESSIONS only:
// the embedded fields a method expression walks when it selects a pointer-receiver method promoted through a path in
// which some hop crosses packages; nil otherwise. A call of such a method already walks the embed explicitly, and its
// method VALUE binds the generated forwarder; the expression had neither and named the declaring package's group
// (`bytes.Write` for `(*myType).Write`, myType embedding bytes.Buffer: CS0123, go-cmp).
func crossPackagePointerPromotion(sel *types.Selection) []*types.Var {
	if sel == nil || sel.Kind() != types.MethodExpr || len(sel.Index()) < 2 {
		return nil
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok || fn.Pkg() == nil {
		return nil
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv {
		return nil
	}

	var path []*types.Var
	crosses := false
	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		ownerNamed := promotionNamed(owner)
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return nil
		}

		field := structType.Field(idx)
		fieldNamed := promotionNamed(field.Type())

		if !field.Embedded() || fieldNamed == nil {
			return nil
		}

		ownerPkg := field.Pkg()

		if ownerNamed != nil {
			ownerPkg = ownerNamed.Obj().Pkg()
		}

		if ownerPkg != fieldNamed.Obj().Pkg() {
			crosses = true
		}

		path = append(path, field)
		owner = field.Type()
	}

	if !crosses {
		return nil
	}

	return path
}

// crossPackagePointerPromotionHop renders the walk of a crossPackagePointerPromotion path to the BOX of the method's
// receiver type, which is where a pointer-receiver method's ж<T> form binds. A base that is a box (`(*T).M`) stays a
// box: a value hop is the field's `.of(<Owner>.Ꮡ<field>)` view, a pointer hop the field itself (`.Value.<field>`). A
// value base (`T.M`, legal only when a pointer embed puts the method in T's value set) walks by value up to its first
// pointer hop, whose field already is the box. Returns "" when the walk never reaches a box.
func (v *Visitor) crossPackagePointerPromotionHop(base string, baseIsBox bool, baseType types.Type, path []*types.Var) string {
	expr, isBox := base, baseIsBox
	owner := promotionDeref(baseType)

	for _, field := range path {
		name := getCoreSanitizedIdentifier(field.Name())

		if fieldCollidesWithOwnerType(field.Name(), owner) {
			name = typeCollidingFieldName(name)
		}

		_, isPtr := types.Unalias(field.Type()).(*types.Pointer)

		switch {
		case isBox && !isPtr:
			ownerTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(owner, false))
			expr = fmt.Sprintf("%s.of(%s.%s%s)", expr, v.boxAccessorType(ownerTypeName, "", owner), AddressPrefix,
				removeLeadingSanitizationMarker(name))
		case isBox && isPtr:
			expr += ".Value." + name
		default:
			expr += "." + name
			isBox = isPtr
		}

		owner = promotionDeref(field.Type())
	}

	if !isBox {
		return ""
	}

	return expr
}

// methodExpressionLambdaParams names a method expression's lambda parameters and the arguments it forwards: the receiver
// is p0, and the method's own parameters p1..pn are passed through in order.
func methodExpressionLambdaParams(sig *types.Signature) (params, args []string) {
	params = []string{"p0"}
	args = make([]string, 0, sig.Params().Len())

	for i := 0; i < sig.Params().Len(); i++ {
		name := fmt.Sprintf("p%d", i+1)
		params = append(params, name)
		args = append(args, name)
	}

	return params, args
}

// crossPackagePromotedPath is the path of embeds the rendered receiver of a crossPackageValuePromotion names, nil for any
// other selector. The walk stops at the first unexported embed of another package and calls the member go2cs-gen gives the
// struct it stops at (hiddenEmbedPromotion.go): `o.Value.Handle.N()`, never into lib's hidden `holder`.
func (v *Visitor) crossPackagePromotedPath(selectorExpr *ast.SelectorExpr) []*types.Var {
	path := crossPackageValuePromotion(v.info.Selections[selectorExpr], v.pkg)

	if path == nil {
		return nil
	}

	return v.pathBeforeHiddenEmbed(path)
}

// crossPackagePromotedReceiver applies crossPackagePromotionHop to a selector's rendered receiver when the selector is a
// crossPackageValuePromotion; the rendering is returned unchanged otherwise.
func (v *Visitor) crossPackagePromotedReceiver(selectorExpr *ast.SelectorExpr, rendered string) string {
	path := v.crossPackagePromotedPath(selectorExpr)

	if path == nil {
		return rendered
	}

	xType := v.info.TypeOf(selectorExpr.X)
	_, xIsPtr := types.Unalias(xType).Underlying().(*types.Pointer)

	return crossPackagePromotionHop(rendered, xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X), xType, path)
}

// unaddressablePromotedReceiver renders the receiver of a call such as `open().Log("x")`, `m[k].Log("x")` or
// `x.(service).Log("x")` over `type service struct{ *Logger }`. Log has a pointer receiver, and the embedded pointer puts
// it in service's value set, so Go calls it on a value that is not a variable. The struct's own forwarder takes the
// struct by `ref`, which C# refuses there (CS1510), so the call is made on the pointer: `open().Logger.Log("x")`. ""
// for any other selection, and for a method that takes its receiver's box, whose forwarder takes the struct by value.
func (v *Visitor) unaddressablePromotedReceiver(selectorExpr *ast.SelectorExpr) string {
	sel := v.info.Selections[selectorExpr]

	if sel == nil || len(sel.Index()) < 2 || !v.isPointerReceiverMethodCall(selectorExpr) || v.selectorTargetIsDirectBoxMethod(selectorExpr) {
		return ""
	}

	if tv := v.info.Types[selectorExpr.X]; tv.Addressable() || v.exprHopIsPointer(selectorExpr.X) {
		return ""
	}

	return v.pointerMethodFinalBox(selectorExpr, true)
}

// structFieldReachable reports whether a field named `name` is reachable on the struct — either
// as a direct field or promoted through an embedded (anonymous) field, including an embedded
// pointer. The deref decision for a pointer's field selector must consider promoted fields too:
// otherwise `x.PromotedField` on a `ж<T>` box is emitted without a deref, and the box has no such
// member (CS1061). Go forbids embedding cycles, so the recursion terminates.
func structFieldReachable(structType *types.Struct, name string) bool {
	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == name {
			return true
		}

		if !field.Embedded() {
			continue
		}

		embType := field.Type()

		if ptr, ok := embType.Underlying().(*types.Pointer); ok {
			embType = ptr.Elem()
		}

		if embStruct, ok := embType.Underlying().(*types.Struct); ok {
			if structFieldReachable(embStruct, name) {
				return true
			}
		}
	}

	return false
}

// exprIsPointerLocalField reports whether expr is a field selector `base.field` whose base is a
// pointer LOCAL (a `*T` variable that is neither a parameter nor the receiver). Such a local holds
// the heap box `ж<T>` directly, so `base.field` reached through the value-returning `~` deref is an
// rvalue; the field's address `&base.field` must instead go through the box accessor
// `base.of(T.Ꮡfield)`. A pointer parameter and the receiver are deref-aliased to a value
// (`ref var p = ref Ꮡp.Value`), so their fields are already assignable — those are excluded (handled
// by exprIsDerefdPointerParam / the receiver paths).
func (v *Visitor) exprIsPointerLocalField(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	baseIdent, ok := sel.X.(*ast.Ident)

	if !ok {
		return false
	}

	baseType := v.info.TypeOf(baseIdent)

	if baseType == nil {
		return false
	}

	if _, isPtr := baseType.Underlying().(*types.Pointer); !isPtr {
		return false
	}

	if v.identIsParameter(baseIdent) {
		return false
	}

	if obj := v.info.ObjectOf(baseIdent); obj != nil && v.currentFuncSignature != nil && v.currentFuncSignature.Recv() == obj {
		return false
	}

	return true
}

// exprFieldRootsAtAddressedGlobal reports whether expr is a VALUE field selector (`global.field`,
// possibly nested through further value fields) that roots at a package value global whose address
// is taken (heap-boxed). Such a field's real address is `Ꮡglobal.of(T.Ꮡfield)`; a ж-only method
// (e.g. an atomic `func (x *Uint32) Store`) called on it must route through that box, since a plain
// value/ref of the field cannot bind the box receiver (CS1929). The walk bails at any pointer hop —
// beyond a pointer the field already has a real address, and those forms (pointer locals/params,
// the deref'd receiver) are handled by the boxed/local-field branches above and must not be
// disturbed (routing a ref-accessible receiver field through `&` would need a `Ꮡrecv` box that a
// non-direct-ж receiver lacks → CS0103). A pointer FIELD carries its own box and is excluded.
func (v *Visitor) exprFieldRootsAtAddressedGlobal(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	selection, ok := v.info.Selections[sel]

	if !ok || selection.Kind() != types.FieldVal {
		return false
	}

	if _, isPtr := types.Unalias(v.info.TypeOf(sel)).(*types.Pointer); isPtr {
		return false
	}

	base := sel.X

	for {
		if t := v.info.TypeOf(base); t != nil {
			if _, isPtr := t.Underlying().(*types.Pointer); isPtr {
				return false
			}
		}

		if s, ok := base.(*ast.SelectorExpr); ok {
			base = s.X
			continue
		}

		break
	}

	ident, ok := base.(*ast.Ident)

	return ok && v.isAddressedGlobal(ident)
}

// exprIsValueFieldOfPointerRvalue reports whether expr is a VALUE (non-pointer) struct field whose
// selector chain, after peeling value-field selectors, roots at a pointer-to-struct RVALUE expression
// that already yields a box `ж<T>` directly — a pointer-returning CALL (`getg()`, `q.tail.ptr()`,
// `Δp.chunkOf(ci)`, `getg().m.p.ptr()`) or a pointer ELEMENT index (`batch[i]`). The Go auto-deref
// renders the field access as `(~root).field`, an rvalue, so a `[GoRecv] ref` (pointer-receiver)
// method called on it cannot bind (CS1510). Unlike a deref-aliased ident param/receiver (which has a
// `ref`), the root call/index value IS the box, so the receiver is materialized through the
// &-machinery as `root.of(T.Ꮡfield)` — never a `Ꮡ(value)` copy (which would lose the write).
//
// This is the rvalue COMPLEMENT of exprIsValueFieldOfPointer: that one roots at a pointer FIELD
// selector or pointer LOCAL ident; this one roots at a NON-ident, NON-selector pointer expression (a
// call/index). The two domains are disjoint, so the routing branches never overlap.
func (v *Visitor) exprIsValueFieldOfPointerRvalue(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	if selection, ok := v.info.Selections[sel]; !ok || selection.Kind() != types.FieldVal {
		return false
	}

	// The field itself must be a VALUE — a pointer field is already a box.
	if _, isPtr := types.Unalias(v.info.TypeOf(sel)).(*types.Pointer); isPtr {
		return false
	}

	base := sel.X

	for {
		switch b := base.(type) {
		case *ast.SelectorExpr:
			// A pointer field/chain mid-way is exprIsValueFieldOfPointer's territory, not this.
			if _, ok := types.Unalias(v.getType(b, false)).(*types.Pointer); ok {
				return false
			}

			// Keep peeling only through VALUE-field selectors.
			if selection, ok := v.info.Selections[b]; !ok || selection.Kind() != types.FieldVal {
				return false
			}

			base = b.X
		case *ast.Ident:
			// An ident root (pointer local/param/receiver) is handled by the sibling predicates — not
			// this rvalue case.
			return false
		default:
			// A type CONVERSION (`(*T)(p)`) renders as a C# CAST — a low-precedence form on which a
			// trailing `.of(…)` mis-binds to the inner operand. Exclude it so a pointer reinterpret
			// (`(*structTypeUncommon)(unsafe.Pointer(t))`) keeps its existing `Ꮡ(…)` form (S1 territory).
			if call, ok := b.(*ast.CallExpr); ok && v.callExprIsTypeConversion(call) {
				return false
			}

			// A genuine CALL / INDEX / other rvalue: route only when it is a pointer-to-struct box (the
			// value it yields IS a `ж<T>`, so `root.of(T.Ꮡfield)` field-refs the real storage).
			ptrType, ok := types.Unalias(v.getType(b, false)).(*types.Pointer)

			if !ok {
				return false
			}

			_, ok = ptrType.Elem().Underlying().(*types.Struct)

			return ok
		}
	}
}

// callExprIsTypeConversion reports whether a CallExpr is a Go type CONVERSION (`T(x)`, `(*T)(p)`) —
// its Fun denotes a TYPE — rather than a genuine function/method call. A conversion renders as a C#
// cast (`(T)x`), a low-precedence form on which a trailing `.of(…)` would mis-bind to the inner
// operand; a genuine call renders as a postfix `f(…)` that `.of(…)` chains off cleanly. The
// pointer-rvalue field-receiver routing excludes conversions for this reason.
func (v *Visitor) callExprIsTypeConversion(callExpr *ast.CallExpr) bool {
	tv, ok := v.info.Types[callExpr.Fun]
	return ok && tv.IsType()
}

// exprIsValueFieldOfPointer reports whether expr is a VALUE (non-pointer) struct field whose base is
// a pointer-to-struct *field selector* (`o.h.wait`, `gp.m.mLockProfile`) — a pointer reached by
// dereferencing another field. Such a pointer deref is an rvalue (`(~o.h)`), so the value field on it
// is NOT addressable, and a pointer-receiver method called on it cannot bind ([GoRecv] ref / ж
// overload, CS1510 / CS1929). Taking the field's address goes through the box-field accessor
// (`o.h.of(holder.Ꮡwait)`, real storage), which the &-machinery renders. The base is intentionally
// restricted to a SELECTOR: a bare ident base is the method's RECEIVER or a deref'd pointer PARAMETER
// (both emitted as an addressable `ref`, so `f.c.Get()` binds directly — routing them through `&`
// would emit `Ꮡf.of(…)`, but a value-ref receiver has no `Ꮡf` box → regression, the historical
// ReceiverFieldMethodCall failure) or a pointer LOCAL (handled by exprIsPointerLocalField above). A
// pointer FIELD is excluded (it is already a box — exprIsAlreadyBoxedPointerFieldOrElement).
func (v *Visitor) exprIsValueFieldOfPointer(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	if selection, ok := v.info.Selections[sel]; !ok || selection.Kind() != types.FieldVal {
		return false
	}

	// The field itself must be a VALUE — a pointer field is already a box.
	if _, isPtr := types.Unalias(v.info.TypeOf(sel)).(*types.Pointer); isPtr {
		return false
	}

	// Walk the base, peeling value-field selectors, until reaching the pointer the chain is rooted
	// at — `o.h.wait` (base `o.h` is the pointer field) or `mp.mLockProfile.waitTime` (peel
	// `mp.mLockProfile` to `mp`, a `*m` pointer local). The root may be a pointer-to-struct SELECTOR
	// (always an rvalue deref) or a pointer-to-struct LOCAL identifier (the box is accessed via `~`,
	// also an rvalue). It must NOT be the method's RECEIVER or a deref'd pointer PARAMETER: those are
	// emitted as an addressable `ref`, so `f.c.Get()` binds directly and routing them through `&`
	// would emit `Ꮡf.of(…)` with no `Ꮡf` box (the historical ReceiverFieldMethodCall regression).
	base := sel.X

	for {
		switch b := base.(type) {
		case *ast.SelectorExpr:
			if ptrType, ok := types.Unalias(v.getType(b, false)).(*types.Pointer); ok {
				_, ok := ptrType.Elem().Underlying().(*types.Struct)
				return ok
			}

			// A value-field selector — peel to its own base and keep walking toward the root.
			base = b.X
		case *ast.Ident:
			// Root identifier: route a pointer-to-struct LOCAL only (its box is dereferenced via `~`,
			// an rvalue). A deref'd pointer parameter and the receiver are addressable refs.
			ptrType, ok := types.Unalias(v.getType(b, false)).(*types.Pointer)

			if !ok {
				// A NAMED pointer type (`type PS *St`), a parameter or a local, is a generated wrapper over the box,
				// never a deref-aliased ref, so its value-field chain routes through it as a pointer local's does.
				// Unrouted, `&q.in.x` fell to `Ꮡ(q.@in).Ꮡx`, a box over a COPY of `q.in`, and the write was lost.
				return pointerToStruct(v.getType(b, false))
			}

			if _, ok := ptrType.Elem().Underlying().(*types.Struct); !ok {
				return false
			}

			if v.identIsParameter(b) {
				return false
			}

			// Object identity, not name: a pointer-to-struct LOCAL shadowing the receiver name
			// must still be routed here (identResolvesToReceiver).
			if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(b, recvName) {
				return false
			}

			return true
		case *ast.ParenExpr:
			// `(*p).in` with p a type parameter, erased or with one core pointer type, whose pointer is to a struct: the
			// dereferenced parameter is the chain's pointer root, as the pointer itself is for `p.in`.
			star, ok := b.X.(*ast.StarExpr)
			return ok && v.typeParamPointerToStruct(star.X)
		default:
			return false
		}
	}
}

// addressBaseCrossesPointerHop reports whether expr -- the base of a field address `&expr.f` -- lives
// behind a pointer that its chain crosses on the way down from its root: a field promoted through an
// EMBEDDED pointer (`r.e`, where `r` embeds `*E`), a pointer RVALUE mid-chain (a map of pointers
// `m[k].f`, a pointer field or call result `x.p.f`, `get().f`), or a SLICE element (`(*p)[i].f`, whose
// backing the slice header shares). Value-field selectors and array elements are peeled toward the
// root; reaching a root identifier, or anything else, reports false.
//
// Such a base's address is the base's own `&` (which the &-machinery takes through the hop) plus
// this level's field step. The `Ꮡ(value)` fallback boxes a COPY of the base instead, and the write
// lands in the copy -- `p := &r.e.f; p.n += 5` left `r.e.f.n` unchanged, silently (the address-chain
// hunt's A1, 259 cells). It is the copy that is wrong; the root identifier keeps its own arms.
func (v *Visitor) addressBaseCrossesPointerHop(expr ast.Expr) bool {
	b := ast.Unparen(expr)

	for {
		switch x := b.(type) {
		case *ast.SelectorExpr:
			selection := v.info.Selections[x]

			if selection == nil || selection.Kind() != types.FieldVal {
				return false
			}

			if selectionCrossesEmbeddedPointer(selection) {
				return true
			}

			b = ast.Unparen(x.X)
		case *ast.IndexExpr:
			switch t := types.Unalias(v.getType(x.X, false)).Underlying().(type) {
			case *types.Slice:
				return true
			case *types.Pointer:
				_, isArray := t.Elem().Underlying().(*types.Array)
				return isArray
			case *types.Array:
				b = ast.Unparen(x.X)
			default:
				return false
			}
		case *ast.StarExpr:
			// `(*get()).f` is `get().f`, and a dereferenced identifier is a root, as the identifier is.
			_, isIdent := ast.Unparen(x.X).(*ast.Ident)
			return !isIdent && pointerToStruct(v.getType(x.X, false))
		default:
			return false
		}

		// A pointer reached mid-chain -- a pointer field, a map's pointer value, a pointer element, a
		// pointer-returning call -- is the hop itself. A pointer IDENTIFIER is a root, not a hop.
		if _, isIdent := b.(*ast.Ident); !isIdent {
			if _, isPtr := types.Unalias(v.getType(b, false)).Underlying().(*types.Pointer); isPtr {
				return true
			}
		}
	}
}

// valueFieldChainRootsAtIndexableElement reports whether expr -- the base of a field address `&expr.f` -- is a chain of
// VALUE-field selectors over an element the &-machinery aliases (exprIsIndexableElement): `ah.arr[1].base`, or
// `ah.wsh[i].shard`. Its address is the element's aliasing address plus a field step per selector. A selection that
// crosses an embedded POINTER lives behind that pointer, not in the element, and keeps addressBaseCrossesPointerHop's
// form.
func (v *Visitor) valueFieldChainRootsAtIndexableElement(expr ast.Expr) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)

	for ok {
		if selection := v.info.Selections[sel]; selection == nil || selection.Kind() != types.FieldVal || selectionCrossesEmbeddedPointer(selection) {
			return false
		}

		switch x := ast.Unparen(sel.X).(type) {
		case *ast.IndexExpr:
			return v.exprIsIndexableElement(x)
		case *ast.SelectorExpr:
			sel = x
		default:
			return false
		}
	}

	return false
}

// selectionCrossesEmbeddedPointer reports whether a field selection's implicit path -- the embedded
// fields Go walks to promote it -- passes through an embedded POINTER (`r.e` with `r` embedding `*E`).
func selectionCrossesEmbeddedPointer(selection *types.Selection) bool {
	t := selection.Recv()

	if ptr, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}

	index := selection.Index()

	for _, i := range index[:len(index)-1] {
		st, ok := types.Unalias(t).Underlying().(*types.Struct)

		if !ok {
			return false
		}

		t = st.Field(i).Type()

		if _, isPtr := types.Unalias(t).Underlying().(*types.Pointer); isPtr {
			return true
		}
	}

	return false
}

// exprIsIndexableElement reports whether indexExpr indexes storage whose ELEMENT the &-machinery can
// alias — a slice, an array, or a pointer-to-array (Go's auto-deref). For those three the index
// branch of convUnaryExpr renders an element-ALIASING address (`Ꮡ(s, i)` / `Ꮡ(a, i)` / `p.at<E>(i)`)
// that shares the backing storage, so `&s[i].field` can be built as that address plus a field ref
// rather than as `Ꮡ(s[i])` — a box over a COPY of the element, through which every write is lost.
//
// A MAP is deliberately excluded: Go does not permit `&m[k]` at all (a map element is not
// addressable), so an index over one can never legitimately reach the address-of machinery, and
// admitting it would only mask a front-end error as a plausible emission. A STRING is excluded for
// the same reason (`&s[i]` is illegal) — and neither has a field to select in any case. A GENERIC
// instantiation shares *ast.IndexExpr's shape but is not an index at all; it types as a signature or
// a named type rather than a slice/array/pointer-to-array, so it falls out here without a special
// case.
func (v *Visitor) exprIsIndexableElement(indexExpr *ast.IndexExpr) bool {
	baseType := v.getType(indexExpr.X, true)

	if baseType == nil {
		return false
	}

	// A TYPE PARAMETER whose core type is an array, `a[i]` with `var a A` and `[A ~[2]T]`: its underlying type is its
	// constraint, so the switch below does not see it, and coreArrayElementBox aliases its element through its box.
	if _, isArray := arrayCore(v.getType(indexExpr.X, false)); isArray {
		return true
	}

	// A type parameter's slice, `s[i]` with `[S ~[]E]`, for the same reason: its element's address is `Ꮡ(s, i)`.
	if v.isTypeParamSlice(indexExpr.X) {
		return true
	}

	switch t := baseType.Underlying().(type) {
	case *types.Slice, *types.Array:
		return true
	case *types.Pointer:
		// `&t[i].field` where t is `*[N]E`: Go auto-derefs the index, and the element lives in the
		// pointed-to array, which `.at<E>(i)` aliases through the box.
		_, isArray := pointerArrayCore(t)
		return isArray
	}

	// A type parameter whose type is a pointer to an array, erased or with one core pointer type, is the third case:
	// its underlying type is its constraint, and the index branch aliases its element through the box too.
	xType := v.getType(indexExpr.X, false)
	pointer, ok := v.paramPointerType(xType)

	if !ok {
		pointer, ok = v.unerasedCorePointerType(xType)
	}

	if ok {
		_, isArray := pointer.Elem().Underlying().(*types.Array)
		return isArray
	}

	return false
}

// exprIsValueFieldOfDerefdPointerRoot reports whether expr is a VALUE struct field whose selector
// chain, after peeling value-field selectors, roots at a deref-aliased pointer PARAMETER or the
// pointer RECEIVER — a bare ident emitted as `ref var x = ref Ꮡx.Value`, whose box is `Ꮡx`. Examples:
// `Δp.scav.index` (root `p`, a `*pageAlloc` receiver), `mp.trace.seqlock` (root `mp`, a `*m` param),
// `h.userArena.readyList` (root `h`, a `*mheap` param).
//
// This is the deliberate COMPLEMENT of exprIsValueFieldOfPointer, which roots at a pointer FIELD/chain
// or a pointer LOCAL and EXCLUDES the param/receiver root: a value field-chain on such a root is
// addressable, so a `[GoRecv] ref` method binds on it directly and must be left alone. A DIRECT-ж
// (box-receiver) method, however, needs the real nested field box `Ꮡx.of(T.Ꮡf1).of(…Ꮡf2)` (which the
// &-machinery renders once it recurses through this root) — the value chain is not a box (CS1929).
// Callers MUST therefore gate on a direct-ж method (selectorCallsDirectBoxMethod), so a `[GoRecv]` ref
// method on the same chain keeps binding directly (no churn).
func (v *Visitor) exprIsValueFieldOfDerefdPointerRoot(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	if selection, ok := v.info.Selections[sel]; !ok || selection.Kind() != types.FieldVal {
		return false
	}

	// The field itself must be a VALUE — a pointer field is already a box.
	if _, isPtr := types.Unalias(v.info.TypeOf(sel)).(*types.Pointer); isPtr {
		return false
	}

	base := sel.X

	for {
		switch b := base.(type) {
		case *ast.SelectorExpr:
			// A pointer field/chain mid-way is exprIsValueFieldOfPointer's territory, not this.
			if _, ok := types.Unalias(v.getType(b, false)).(*types.Pointer); ok {
				return false
			}

			// Keep peeling only through VALUE-field selectors.
			if selection, ok := v.info.Selections[b]; !ok || selection.Kind() != types.FieldVal {
				return false
			}

			base = b.X
		case *ast.Ident:
			// Root identifier: a deref-aliased pointer PARAMETER or the pointer RECEIVER (box `Ꮡx`).
			// A pointer LOCAL is excluded — it is handled by exprIsValueFieldOfPointer / the
			// exprIsPointerLocalField branch.
			if _, ok := types.Unalias(v.getType(b, false)).(*types.Pointer); !ok {
				return false
			}

			// The pointer RECEIVER has a box `Ꮡrecv` ONLY when the enclosing method is itself direct-ж
			// (`this ж<T> Ꮡrecv`). A `[GoRecv] ref` receiver has no box, so routing through `Ꮡrecv`
			// would be CS0103 — leave it (that would need transitive direct-ж propagation, a separate
			// capture-mode concern). Checked before identIsParameter since the receiver is not a param.
			// Object identity, not name: a pointer LOCAL shadowing the receiver name is not the
			// receiver and keeps its own routing (identResolvesToReceiver).
			if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(b, recvName) {
				return isDirectBoxReceiverMethod(v.currentFuncDecl, v.info)
			}

			// A genuine pointer PARAMETER is always deref-aliased with a box `Ꮡp`.
			if v.identIsParameter(b) {
				return true
			}

			return false
		default:
			return false
		}
	}
}

// exprIsAlreadyBoxedPointerFieldOrElement reports whether expr is a field selector or an indexed
// element whose OWN type is a Go pointer — so its C# value is already a `ж<T>` box (e.g.
// cpuProfile's `log *profBuf`, accessed as `cpuprof.log`). A direct-ж (capture-mode) or
// pointer-receiver method called on it binds to that box directly; taking its address via the
// &-machinery would double-box to `ж<ж<T>>` (CS1929). A VALUE field/element (an atomic `Int32`, a
// plain struct field) is NOT already a box and still needs the box machinery. This discriminates a
// pointer FIELD of a boxed global (`cpuprof.log`, already a box) from a deref'd pointer PARAMETER
// (`s` in `s.Prev()`, a value alias whose box is `Ꮡs`) — the latter is a bare ident, not a
// selector/index, so it is correctly left to the box routing.
func (v *Visitor) exprIsAlreadyBoxedPointerFieldOrElement(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.SelectorExpr, *ast.IndexExpr:
		_, isPtr := types.Unalias(v.info.TypeOf(expr)).(*types.Pointer)
		return isPtr
	}

	return false
}

// exprIsIndexedValueElement reports whether expr is an indexed element `container[i]` of an
// ADDRESSABLE container (an array or slice — NOT a map, whose elements are not addressable) whose
// element type is a VALUE (not already a pointer/box). A pointer-receiver / direct-ж method called
// on such an element — `bh.Value[i].Load()` (an array of atomic `UnsafePointer`) — operates on the
// element VALUE, so the `[GoRecv] ref` / `ж` overload cannot bind (CS1510 / CS1929). The receiver
// must be routed through the element's box via the &-machinery (`Ꮡ(slice, i)` / `…at<T>(i)`).
func (v *Visitor) exprIsIndexedValueElement(expr ast.Expr) bool {
	indexExpr, ok := expr.(*ast.IndexExpr)

	if !ok {
		return false
	}

	// A generic instantiation `Type[Arg]` is also an *ast.IndexExpr; require the indexed operand to
	// be an array/slice VALUE so a type-instantiation (or a map index) is excluded.
	containerType := v.getType(indexExpr.X, true)

	if containerType == nil {
		return false
	}

	var elem types.Type

	switch container := containerType.Underlying().(type) {
	case *types.Array:
		elem = container.Elem()
	case *types.Slice:
		elem = container.Elem()
	default:
		return false
	}

	// A pointer element is already a box (exprIsAlreadyBoxedPointerFieldOrElement); only a value
	// element needs the box machinery.
	_, isPtr := elem.Underlying().(*types.Pointer)

	return !isPtr
}

// selectorCallsDirectBoxMethod reports whether the selector calls a DIRECT-ж (box-receiver) method —
// one emitted as `this ж<T>` (it takes the address of a field of its receiver, or otherwise needs
// the box), rather than `[GoRecv] this ref T`. Only a direct-ж method requires its receiver be a
// box; a `[GoRecv] ref` method binds to any addressable value directly. Used to decide whether an
// indexed value element must be routed through its box for the call (an addressable element already
// satisfies a `[GoRecv] ref` method, so routing it would be needless churn).
func (v *Visitor) selectorCallsDirectBoxMethod(selectorExpr *ast.SelectorExpr) bool {
	funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	return ok && funcObj != nil && packageDirectBoxReceiverMethods[funcObj.Origin()]
}

// isPointerReceiverMethodCall reports whether the selector calls a method with a POINTER receiver
// (`func (x *T) M()`), emitted as a `[GoRecv]` extension over `ref T` / a `ж<T>` overload. Such a
// method needs an addressable receiver, so a value-returning `~` deref of a field receiver is an
// rvalue (CS1510 on the generated `ref`).
func (v *Visitor) isPointerReceiverMethodCall(selectorExpr *ast.SelectorExpr) bool {
	sel, ok := v.info.Selections[selectorExpr]

	if !ok || sel.Kind() != types.MethodVal {
		return false
	}

	sig, ok := sel.Obj().Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return false
	}

	_, isPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	return isPtr
}

// aliasResolvedSelector applies the imported-type-alias resolution (getAliasedTypeName) to a
// rendered `base.member` — but ONLY when the selector's base actually denotes a PACKAGE.
//
// getAliasedTypeName is a QUALIFIED-NAME resolver: it reads its argument as `<package>.<member>`
// and rewrites either half (a collision-renamed foreign member `time.Second` → `time.ΔSecond`, a
// Δ-shadowed import qualifier `color.RGBA` → `Δcolor.RGBA`, a type alias `color.RGBA` →
// `colorꓸRGBA`). Every convSelectorExpr emission used to be passed through it unconditionally,
// which made those rewrites fire on a rendered EXPRESSION whose base merely SHARED A NAME with an
// imported package — a local variable, parameter or field. Go allows exactly that, and the stdlib's
// own test code does it: `format_test.go`'s `func checkTime(time Time, …)` and `TestFormat`'s
// `time := Unix(…)` shadow the `time` import inside a package that also dot-imports it. Every
// method call on that value was then rewritten as a package reference — `time.Year()` → `Δtime.Year()`
// (the import alias), `time.Hour()` → `time.ΔHour()` (the const rename applied to the METHOD name),
// `time.Month()` → `timeꓸMonth()` (the type alias) — 33 errors of five distinct codes, all from one
// name-based rewrite applied where the AST already knows the answer.
//
// The base is asked through go/types, never by name, so a shadowing binding is excluded by
// construction. Non-package bases (a field/box chain, an indexed element, a call result) can never
// resolve through the alias maps anyway — those are keyed `<package>.<member>` — so gating here is
// the property stated once rather than a special case per emission site.
func (v *Visitor) aliasResolvedSelector(selectorExpr *ast.SelectorExpr, rendered string) string {
	pkgName := v.selectorBasePackageObj(selectorExpr)

	if pkgName == nil {
		return rendered
	}

	// An ALIASED import (`import pl "PALib"`) renders its base as the file's alias, but the table
	// is keyed by the package's DECLARED name, so `pl.B2` found nothing and a composite literal of
	// the imported type alias `B2` rendered `new pl.B2(…)`: B2 is a `global using`, not a member of
	// the package class (CS0426). A published type alias is looked up under the declared name
	// instead, and renders as its `global using` name (`PALibꓸB2`), as the canonical import does.
	// Only a non-const type alias is redirected: every other member keeps the file-alias spelling.
	// Two same-named imports both publish this alias name (see ambiguousImportedTypeAliases), so no
	// `global using` declares it: render the alias's TARGET, which go/types resolved to the right
	// package (`afoo.Alias{N: 2}` constructs `afoo.Inner`). The target is rooted, so it takes `global::` where a
	// `go.go` namespace hides the root (CS0234, grpc's status tests).
	if obj, ok := v.info.Uses[selectorExpr.Sel].(*types.TypeName); ok && obj.IsAlias() && obj.Pkg() != nil && obj.Pkg() != v.pkg && importedTypeAliasIsAmbiguous(obj) {
		target := v.getCSharpTypeName(obj.Type())

		if strings.HasPrefix(target, RootNamespace+".") {
			return globalQualifyRooted(target)
		}

		return target
	}

	// The same for `type Token interface{}`, no alias in Go and one in C#: it is `object`, and no member of its class.
	if obj, ok := v.info.Uses[selectorExpr.Sel].(*types.TypeName); ok && !obj.IsAlias() {
		key := getSanitizedIdentifier(pkgName.Imported().Name()) + "." + getCoreSanitizedIdentifier(obj.Name())

		if target, ok := ambiguousImportedTypeAliasTarget(key, pkgName.Imported()); ok && isCSharpBuiltinTypeName(target) {
			return target
		}
	}

	if declared := pkgName.Imported().Name(); pkgName.Name() != declared {
		// A Δ-renamed import qualifier (`plugin`, beside a sibling package's namespace of that name) renders its
		// base as `Δplugin`: golang/protobuf's `&plugin.CodeGeneratorResponse_File{…}` over `package plugin_go`.
		if member, ok := strings.CutPrefix(strings.TrimPrefix(rendered, ShadowVarMarker), pkgName.Name()+"."); ok {
			key := getSanitizedIdentifier(declared) + "." + member

			packageLock.Lock()
			_, published := importedTypeAliases[key]
			isConst := constImportedTypeAliases.Contains(key)
			packageLock.Unlock()

			if published && aliasSourceMatchesPackage(key, pkgName.Imported()) {
				if !isConst {
					return getAliasedTypeName(key)
				}

				// A CONST entry is a collision-renamed member that stays qualified through its package
				// (`time.Second` is `time.ΔSecond`, `time.UTC` is `time.ΔUTC`). getAliasedTypeName would
				// qualify it with the DECLARED package name, which this file does not import under that
				// name, so keep this file's own alias and swap the member: libc's `gotime "time"` renders
				// `gotime.ΔSecond` (sqlite-cs S10; CS1503 and CS0019 before).
				packageLock.Lock()
				target := importedTypeAliases[key]
				packageLock.Unlock()

				return rendered[:len(rendered)-len(member)] + target
			}
		}
	}

	if !aliasSourceMatchesPackage(rendered, pkgName.Imported()) {
		return rendered
	}

	return getAliasedTypeName(rendered)
}

// aliasSourceMatchesPackage reports whether a published entry for the raw "pkg.Member" key
// (importedTypeAliasSourceDirs — see applyExportedTypeAliases), if one exists, actually came from
// the package THIS reference resolves to. go2cs's alias table is keyed by short DECLARED package
// name, not import path, so two different import paths that declare the same package name collide
// on one key — runtime/trace and internal/trace are both literally `package trace`. Without this
// check, a reference to the package that published NOTHING under the key silently adopted the
// OTHER package's entry (CS1955: a bare `trace.Log` resolving through go's own type-checker to
// runtime/trace picked up internal/trace's unrelated `Log` → `ΔLog` rename instead).
//
// No published entry at all is NOT a mismatch — most keys are published by exactly the package
// being referenced, and a package that publishes no aliases (needs no rename) must fall through to
// its own unrenamed spelling exactly as if this check did not exist.
func aliasSourceMatchesPackage(rendered string, pkg *types.Package) bool {
	if pkg == nil {
		return true
	}

	packageLock.Lock()
	sourceDir, published := importedTypeAliasSourceDirs[rendered]
	packageLock.Unlock()

	if !published {
		return true
	}

	dir, ok := importPackageDirs[pkg.Path()]

	if !ok || dir.Dir == "" {
		return true
	}

	if filepath.Clean(dir.Dir) == sourceDir {
		return true
	}

	// The entry names the package that was loaded last. Another one of its name that publishes the same target under the
	// key is that package as well: two packages ersatz, each with `type Return interface{}`, are one `object` (golang/mock).
	packageLock.Lock()
	defer packageLock.Unlock()

	own, publishes := importedTypeAliasTargetsByDir[filepath.Clean(dir.Dir)+"\x00"+rendered]

	return publishes && own == importedTypeAliases[rendered]
}

// importedTypeAliasIsAmbiguous reports whether a foreign type alias's imported-type-alias key is one
// that two same-named dependencies published with different targets (see ambiguousImportedTypeAliases).
func importedTypeAliasIsAmbiguous(aliasObj *types.TypeName) bool {
	key := getSanitizedIdentifier(aliasObj.Pkg().Name()) + "." + getCoreSanitizedIdentifier(aliasObj.Name())

	packageLock.Lock()
	defer packageLock.Unlock()

	return ambiguousImportedTypeAliases.Contains(key)
}

// ambiguousImportedTypeAliasTarget returns the fully-qualified target that pkg ITSELF published under
// an ambiguous key (see ambiguousImportedTypeAliases), read by pkg's source directory; false for every
// other key, and for a package whose directory is unknown.
func ambiguousImportedTypeAliasTarget(key string, pkg *types.Package) (string, bool) {
	if pkg == nil {
		return "", false
	}

	dir, ok := importPackageDirs[pkg.Path()]

	if !ok || dir.Dir == "" {
		return "", false
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	if !ambiguousImportedTypeAliases.Contains(key) {
		return "", false
	}

	target, ok := importedTypeAliasTargetsByDir[filepath.Clean(dir.Dir)+"\x00"+key]

	return target, ok
}

// selectorBasePackageObj extracts the *types.PkgName the selector's base identifier is bound to,
// peeling parens first, or nil if the base is not a bare package-qualifying identifier.
func (v *Visitor) selectorBasePackageObj(selectorExpr *ast.SelectorExpr) *types.PkgName {
	base := selectorExpr.X

	for {
		paren, isParen := base.(*ast.ParenExpr)

		if !isParen {
			break
		}

		base = paren.X
	}

	ident, isIdent := base.(*ast.Ident)

	if !isIdent {
		return nil
	}

	pkgName, _ := v.info.ObjectOf(ident).(*types.PkgName)

	return pkgName
}

func (v *Visitor) convSelectorExpr(selectorExpr *ast.SelectorExpr, context LambdaContext) string {
	// The selected operand may be an interface-literal conversion, whose cast must then be wrapped
	// (interfaceLiteralPostfix.go).
	v.markInterfaceLiteralPostfixOperand(selectorExpr.X)

	// A word read back as a func through a one-func-field struct (funcWordOperations.go, r2).
	if emission, ok := v.funcWordEmission(selectorExpr); ok {
		return emission
	}

	// A store TARGET on a readonly zero-size layout field (see markZeroSizeFieldStores): emit the plain
	// selector, then route it through the generated accessor so the store lands on the shared slot.
	if accessor, ok := v.zeroSizeFieldStores[selectorExpr]; ok {
		delete(v.zeroSizeFieldStores, selectorExpr)
		v.zeroSizeStorePlain = selectorExpr
		plain := v.convSelectorExpr(selectorExpr, context)
		v.zeroSizeStorePlain = nil
		v.zeroSizeFieldStores[selectorExpr] = accessor

		return v.zeroSizeFieldStoreTarget(selectorExpr, accessor, plain)
	}

	// A store TARGET on a field of an interface's header reached through a pointer the statement evaluated ahead of itself
	// (see interfaceHeaderFieldCommits).
	if box, ok := v.headerFieldStoreBoxes[selectorExpr]; ok {
		_, store := headerFieldThroughPointer(selectorExpr, v.info)

		if len(store.embeds) == 0 && v.fieldPropertyServesSelection(selectorExpr, store.header) {
			v.recordFieldAccessType(store.header)
		} else {
			box += ".Value"
		}

		return fmt.Sprintf("%s.%s", box, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
	}

	// A store TARGET on a field of a slice's or string's header commits the header (see markHeaderFieldStores).
	if store, ok := v.headerFieldStores[selectorExpr]; ok {
		return v.headerFieldStoreTarget(selectorExpr, store)
	}

	// A POINTER-receiver method selected on a readonly zero-size field (`v.baseAny.Size()`) takes its `ref` receiver
	// through the field's accessor, as a store target does (see markZeroSizeMethodReceiver).
	v.markZeroSizeMethodReceiver(selectorExpr)

	if base, ok := selectorExpr.X.(*ast.Ident); ok {
		if _, isPackage := v.info.ObjectOf(base).(*types.PkgName); isPackage && v.whiteboxBridgeUse(selectorExpr.Sel) {
			return v.whiteboxBridgeMember(selectorExpr.Sel)
		}
	}

	// A package-qualified sstring TWIN referenced as a VALUE (`fmt.Sprintf` as a func value) names
	// its canonical delegate, as the bare reference does in convIdent (sstringTwinOperations.go). It
	// is decided FIRST: the arms below include ones that return a package selector early (an
	// assignment's `f := fmt.Sprintf`), and every one of them would emit the method group, which is
	// CS0123 for a twin. A call's callee (isCallExpr, or a suppressed-type-args callee context) is
	// not a value, and a method value has a selection, which sstringTwinFuncValue refuses.
	if !context.isCallExpr && !context.suppressGenericTypeArgs && v.info.Selections[selectorExpr] == nil {
		if funcObj, isFunc := v.info.Uses[selectorExpr.Sel].(*types.Func); isFunc {
			if canonical, isTwin := v.sstringTwinFuncValue(funcObj, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))); isTwin {
				return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), canonical))
			}
		}
	}

	// A Go method becomes a C# extension method on the receiver box (`Method(this ж<T>, …)`) emitted in
	// its DEFINING package's class. C# only finds an extension method when that class's NAMESPACE is in
	// scope. For a method whose receiver type lives in a sub-namespace package (e.g. `internal/runtime/
	// atomic` → `go.@internal.runtime`), a file that calls the method but does NOT import the package
	// (legal in Go — calling a method on a value never requires importing the value's package) gets no
	// `using @internal.runtime;`, so the extension method is invisible and the call mis-binds to a wrong
	// promoted overload (CS1929). Register the method's package namespace here so the file-local `using`
	// is emitted regardless of whether the package was explicitly imported.
	if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodVal {
		if obj := sel.Obj(); obj != nil {
			v.addMethodPackageNamespaceUsing(obj.Pkg())
		}
	}

	// A CALL of a VALUE-receiver method promoted through an embed hop that CROSSES packages walks the embed path
	// explicitly — `s.Time.Truncate(d)`, `p.Value.Time.Add(d)`, `o.inner.Time.Truncate(d)` — because go2cs-gen promotes
	// no method across packages and the bare call binds nothing (crossPackageValuePromotion). Every other selector,
	// same-package paths included, is untouched.
	if context.isCallExpr {
		if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodVal && crossPackageValuePromotion(sel, v.pkg) != nil {
			return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s",
				v.crossPackagePromotedReceiver(selectorExpr, v.convExpr(selectorExpr.X, nil)), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
		}
	}

	// A CALL of a pointer-receiver method promoted through a pointer, on a value that is not a variable: the bare call
	// binds a `this ref` forwarder, which takes none (unaddressablePromotedReceiver).
	if context.isCallExpr {
		if receiver := v.unaddressablePromotedReceiver(selectorExpr); receiver != "" {
			return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", receiver, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
		}
	}

	// A CALL on an interface receiver whose method two embedded interfaces BOTH declare — go1.26.9 archive/zip's
	// `s.Name()` on `interface { fs.FileInfo; fs.DirEntry }` — is legal Go, and go/types resolves it to one method.
	// C# finds the method through both base interfaces and rejects the bare call (CS0121), so call it on the
	// interface go/types resolved: `((fs.FileInfo)(s)).Name()` (overlappingInterfaceMethodOwner).
	if context.isCallExpr {
		if sel, ok := v.info.Selections[selectorExpr]; ok {
			if owner := overlappingInterfaceMethodOwner(sel); owner != nil {
				return fmt.Sprintf("((%s)(%s)).%s", convertToCSTypeName(v.getCSharpTypeName(owner)),
					v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
			}
		}
	}

	// A pointer-receiver method of an inline array's defined type is called on, or bound to, the array's address.
	if address := v.inlineArrayPointerReceiver(selectorExpr); address != "" {
		return fmt.Sprintf("%s.%s", address, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
	}

	// A Go METHOD EXPRESSION — `(*timers).run`, the unbound method as a func value whose first
	// parameter is the receiver (runtime time.go's `abi.FuncPCABIInternal((*timers).run)`) —
	// selects a method off a TYPE. Emitting the selector naively renders the type in value
	// position (`(ж<timers>).run` — CS0119/CS1503). Go types the expression as the func signature
	// with the receiver prepended; render that signature as the concrete delegate type and cast
	// the method's static form to it: `(Func<ж<timers>, int64, int64>)run` — for a `[GoRecv]`
	// method the RecvGenerator's ж-overload matches the delegate exactly, and a direct-ж method's
	// primary form does. FuncPCABIInternal-style `any` parameters then take a real delegate. All
	// three return sites below wrap the cast in an OUTER paren pair: a cast-expression is a
	// unary-expression, not a postfix-expression, so a directly-invoked method expression
	// (`I.M(nil)`) parses `(T)(x)(args)` as `(T)(x(args))` — invoking the uncast x first, CS0149 —
	// unless the whole cast is `((T)(x))(args)`.
	if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodExpr {
		// A type written in place (`interface{ M() int }.M`, `(*struct{ T }).M`) gets its lifted declaration here,
		// before the delegate type names it: the expression converts no operand, so nothing else would declare it.
		operand := ast.Unparen(selectorExpr.X)

		if pointer, isPointer := operand.(*ast.StarExpr); isPointer {
			operand = ast.Unparen(pointer.X)
		}

		switch literal := operand.(type) {
		case *ast.InterfaceType:
			v.convInterfaceType(literal, DefaultIdentContext())
		case *ast.StructType:
			v.convStructType(literal, DefaultIdentContext())
		}

		delegateType := v.getCSharpTypeName(v.info.TypeOf(selectorExpr))
		methodName := v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))

		// An INTERFACE method expression (`I.M`, runtime stack_test.go's `I.M(nil)` /
		// `reflect.ValueOf(I.M)`) has no static/extension form to reference at all — unlike a
		// concrete type, Go's interface methods become genuine C# instance methods on the
		// interface, callable only as `recv.M(...)`, never as a bare or qualified method group
		// (bare `M` is CS0246/CS0123: no such symbol exists outside instance-call position).
		// Render the dispatch directly as a lambda: `(Action<I>)((p0) => p0.M())`. This bypasses
		// the qualifier logic below entirely: package qualification belongs to delegateType's own
		// (already-correct) rendering of I, never to the instance-called method name.
		if _, isInterface := types.Unalias(sel.Recv()).Underlying().(*types.Interface); isInterface {
			if fn, ok := sel.Obj().(*types.Func); ok {
				if sig, ok := fn.Type().(*types.Signature); ok {
					params, args := methodExpressionLambdaParams(sig)

					// wrapperRecv: a nil receiver faults IN the wrapper, as Go's does, raised as the
					// wrapper's own panic (the emitter's marker runtime.Callers keeps the frame on).
					recv := "builtin.wrapperRecv(p0)"

					// A TYPE PARAMETER's method expression, `T.String` with `T fmt.Stringer`, reaches here
					// because its underlying is the constraint's interface, but its receiver may be a value
					// type: wrapperRecv's class constraint refuses it (CS0452), and C#'s constrained call on
					// the parameter itself is the dispatch.
					if tp, isTypeParam := types.Unalias(sel.Recv()).(*types.TypeParam); isTypeParam {
						recv = "p0"

						// Inside a declaration that carries a shape witness for the parameter (a generic type's method,
						// `Bag[T]` instantiated at `*Ref`), T has no C# constraint to call through: the call goes to the
						// witness, `TΔStringer.String(p0)`, as a method call through a T value does.
						if witness := v.currentShapeWitnessScope()[tp]; witness != "" {
							return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, false), strings.Join(params, ", "), witness, methodName, strings.Join(append([]string{"p0"}, args...), ", "))
						}
					}

					return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, false), strings.Join(params, ", "), recv, methodName, strings.Join(args, ", "))
				}
			}
		}

		// A method a defined type over a named struct takes from that struct's embeds (`(*Local).Bump`, `type Local
		// dtpmlib.Outer`) is an entry of the defined type's own (definedTypePromotedForwarders.go), so the expression names
		// it there, as it names a method the type declares, and walks no embed: the walk would reach an unexported embed of
		// another package, and go2cs-gen's promoted-method class of the type holds none of these entries.
		if expr := v.definedTypePromotedMethodExpression(sel, delegateType, methodName); expr != "" {
			return expr
		}

		// A method an embedded INTERFACE promotes (`S.Name`, `type S struct{ namer }`) has no static form to cast: it is
		// the interface value's method, and no forwarder or group names it, so the bare group bound an unrelated
		// extension of the same name (CS0123) and `(*S).Name` handed it the struct (CS1503). Forward through a lambda
		// that walks the embed path to the interface field and calls the method there, as a call hops through the field
		// (`(~c).Context.Done()`): `((Func<S, @string>)((p0) => p0.namer.Name()))`. The walk stops at the first
		// unexported embed of another package and calls the member go2cs-gen gives the struct it stops at
		// (hiddenEmbedPromotion.go). A `(*S).Name` receiver reads through the wrapper's nil fault.
		if path := interfacePromotionPath(sel); path != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				if sig, ok := fn.Type().(*types.Signature); ok {
					params, args := methodExpressionLambdaParams(sig)

					_, recvIsPtr := types.Unalias(sel.Recv()).(*types.Pointer)
					recv, mark := "p0", ""

					if recvIsPtr {
						recv, mark = v.methodExpressionWrapperReceiver(sel), v.methodExpressionWrapperMark(sel, true)
					}

					return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, mark, strings.Join(params, ", "),
						crossPackagePromotionHop(recv, recvIsPtr, sel.Recv(), v.pathBeforeHiddenEmbed(path)), methodName, strings.Join(args, ", "))
				}
			}
		}

		// A VALUE-receiver method promoted through an embed hop that CROSSES packages (`Stamp.Add`, Stamp embedding
		// time.Time) has no static form on the receiver type to cast: go2cs-gen promotes no method across packages.
		// Forward through a lambda that walks the embed path explicitly (crossPackageValuePromotion), before the
		// qualification below turns the method into a foreign static group: `((Func<Stamp, Duration, Time>)((p0, p1)
		// => p0.Time.Add(p1)))`. A `(*Stamp).Add` receiver reads through the wrapper's nil fault, as the pointer-type
		// arm below does.
		if path := crossPackageValuePromotion(sel, v.pkg); path != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				if sig, ok := fn.Type().(*types.Signature); ok {
					params, args := methodExpressionLambdaParams(sig)

					_, recvIsPtr := types.Unalias(sel.Recv()).(*types.Pointer)
					recv, mark := "p0", ""

					if recvIsPtr {
						recv, mark = v.methodExpressionWrapperReceiver(sel), v.methodExpressionWrapperMark(sel, true)
					}

					return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, mark, strings.Join(params, ", "),
						crossPackagePromotionHop(recv, recvIsPtr, sel.Recv(), v.pathBeforeHiddenEmbed(path)), methodName, strings.Join(args, ", "))
				}
			}
		}

		// The POINTER-receiver counterpart (crossPackagePointerPromotion): `(*myType).Write`, myType embedding
		// bytes.Buffer, forwards through a lambda that walks the path to the receiver BOX the method's ж<T> form binds
		// on: `((Func<ж<myType>, slice<byte>, (nint, error)>)((p0, p1) => wrapperRecv(p0).of(myType.ᏑBuffer).Write(p1)))`.
		// Without it the qualification below named the declaring package's group, which has no overload for the
		// embedding type (CS0123).
		if path := crossPackagePointerPromotion(sel); path != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				if sig, ok := fn.Type().(*types.Signature); ok {
					params, args := methodExpressionLambdaParams(sig)

					_, recvIsPtr := types.Unalias(sel.Recv()).(*types.Pointer)
					recv := "p0"

					if recvIsPtr {
						recv = v.methodExpressionWrapperReceiver(sel)
					}

					visible := v.pathBeforeHiddenEmbed(path)
					hop := v.crossPackagePointerPromotionHop(recv, recvIsPtr, sel.Recv(), visible)

					// A value receiver's walk that stops above a hidden POINTER embed ends in a struct value, not in a box
					// (`panel.Turn`, panel embedding lib.Gauge over `type Gauge struct{ *meter }`). The pointer is in that
					// struct, whose own package forwards the method on it: `(p0, p1) => p0.Gauge.Turn(p1)`.
					if hop == "" && len(visible) > 0 && len(visible) < len(path) {
						hop = crossPackagePromotionHop(recv, recvIsPtr, sel.Recv(), visible)
					}

					if hop != "" {
						v.addMethodPackageNamespaceUsing(fn.Pkg())

						return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, recvIsPtr),
							strings.Join(params, ", "), hop, methodName, strings.Join(args, ", "))
					}
				}
			}
		}

		// A method promoted through embeds of ONE package (`(*outer).Add`, outer embedding inner beside it) has a
		// forwarder, but not in a package class: go2cs-gen writes each struct's forwarders into a class of that struct's
		// own, so no bare or package-qualified method group names one (CS0123 on the embed's own `Add`). The forwarder IS
		// the one function Go's compiler emits for the expression, and the one go2cs-gen's method set hands reflect for
		// the struct's method table (reflect's TestEmbeddedMethods compares the two), so the expression is the method group
		// over that class: `((Func<ж<outer>, nint, nint>)(mainᴛouterᴛpkg.Add))`. A lambda is a second method, and
		// another one at each site.
		//
		// The group is taken where a forwarder has the delegate's own receiver: the `this ж<T>` forwarder of a
		// pointer-receiver method off the pointer type, and the `this T` forwarder of a value-receiver method off the value
		// type. The other two shapes have none (a value-receiver method off the pointer type, `(*outer).Get`; a
		// pointer-receiver method off the value type, reached through a pointer embed), and forward through a lambda that
		// calls the forwarder as the extension method it is, marked as Go's wrapper: `((Func<ж<outer>, nint>)(
		// [GoWrapper("(*outer).Get")] (p0) => wrapperRecv(p0).Get()))`. A nil `*outer` faults in the wrapper, as Go's does.
		if samePackagePromotion(sel) {
			if fn, ok := sel.Obj().(*types.Func); ok {
				if sig, ok := fn.Type().(*types.Signature); ok {
					_, exprRecvIsPointer := types.Unalias(sel.Recv()).(*types.Pointer)
					_, declRecvIsPointer := types.Unalias(sig.Recv().Type()).(*types.Pointer)
					boxForwarder := declRecvIsPointer || packageDirectBoxReceiverMethods[fn.Origin()]

					if exprRecvIsPointer == boxForwarder {
						if class := v.promotedMethodClass(sel.Recv()); class != "" {
							return fmt.Sprintf("((%s)(%s.%s))", delegateType, class, methodName)
						}
					}

					params, args := methodExpressionLambdaParams(sig)

					recv := "p0"

					if exprRecvIsPointer {
						recv = v.methodExpressionWrapperReceiver(sel)
					}

					v.addMethodPackageNamespaceUsing(fn.Pkg())

					return fmt.Sprintf("((%s)(%s(%s) => %s.%s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, exprRecvIsPointer),
						strings.Join(params, ", "), recv, methodName, strings.Join(args, ", "))
				}
			}
		}

		// A method expression names the method's STATIC form, which is a member of the method's HOLDER: the
		// class of its receiver type beside the package class (methodHolder.go), in this package as in any
		// other: `mainᴛwords.Len`, `global::go.net.httpᴛRequest.Write` for `(*http.Request).Write`, and the
		// package class for a method of package main that stays there: `main_package.Size`. The
		// bare name binds nothing outside the holder (a `using static` exposes an extension method for
		// `recv.M()` only, never as a method group), and inside one it could bind a package function of
		// the same name. The holder is derived from the method's own receiver type through go/types, never
		// from the Go spelling: a dot-imported type is a bare ident (`Reader`) with no selector to peel.
		//
		// A method in the suffix form (GlyphMethodSuffix) of this package is bound at its BODY where the body takes the
		// delegate's receiver as declared (methodExpressionBody): `main_package.Len⁔`, so the delegate's frame is the
		// method's own, with no forwarder between.
		if fn, ok := sel.Obj().(*types.Func); ok {
			if body := v.methodExpressionBody(fn); body != "" {
				methodName = body
			} else if holder := v.methodHolderRef(fn); holder != "" {
				methodName = holder + "." + methodName
			}
		}

		// A method expression on the POINTER type (`(*T).Method`) whose underlying declaration
		// has a Go VALUE receiver — legal, since a value-receiver method is in *T's method set
		// too (runtime stack_test.go's `(*structWithMethod).caller`). Neither of the two forms
		// the comment above relies on applies: it isn't `[GoRecv]` (that's the POINTER-receiver
		// case) and it isn't direct-ж, so its only C# form is the plain-value primary (`this T`),
		// which cannot bind the delegate's `ж<T>` first parameter (CS1503/CS0123). Wrap it in a
		// lambda that dereferences the box and forwards: `(Func<ж<T>, R>)(p0 => Method(p0.Value))`.
		if fn, ok := sel.Obj().(*types.Func); ok {
			if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
				_, exprRecvIsPointer := types.Unalias(sel.Recv()).(*types.Pointer)
				_, declRecvIsPointer := types.Unalias(sig.Recv().Type()).(*types.Pointer)

				if exprRecvIsPointer && !declRecvIsPointer && !packageDirectBoxReceiverMethods[fn.Origin()] {
					params, args := methodExpressionLambdaParams(sig)

					// The receiver of a func type may be a nil func, and Go calls the method on it: a pointer to one
					// reads the held value with no nil check, as `*p` does (convStarExpr).
					member := ".Value"

					if _, recvIsFunc := sig.Recv().Type().Underlying().(*types.Signature); recvIsFunc {
						member = ".ValueSlot"
					}

					args = append([]string{v.methodExpressionWrapperReceiver(sel) + member}, args...)

					return fmt.Sprintf("((%s)(%s(%s) => %s(%s)))", delegateType, v.methodExpressionWrapperMark(sel, true), strings.Join(params, ", "), methodName, strings.Join(args, ", "))
				}
			}
		}

		return fmt.Sprintf("((%s)(%s))", delegateType, methodName)
	}

	// A method call on a manually-converted foreign-receiver method (`gp.guintptr()` on a *g —
	// see manualTypeOperations.go): the manual implementation captures the receiver's IDENTITY,
	// so it takes the receiver BOX (`this ж<g>`). A deref-aliased pointer receiver (`ref var gp
	// = ref Ꮡgp.Value`) renders as the value alias, which binds neither the box form nor identity;
	// emit the box itself — `Ꮡgp.guintptr()`.
	//
	// The box must actually EXIST, which is why the gate is exprHasReceiverBoxInScope and not the
	// broader exprIsDerefAliasedPointer it reads like. A registration displaces a BODY; it does not
	// decide the declaration's receiver FORM, and a hand-own of a `[GoRecv] this ref T` method is
	// called exactly as the converted one was. Gating on "is deref-aliased" spelled `Ꮡrecv` inside
	// `[GoRecv] this ref T` bodies, where nothing declares it — reflect's `addArg` emitted
	// `Ꮡa.regAssign(Ꮡt, 0)` (CS0103) the moment `abiSeq.regAssign` was registered. Where the box is
	// genuinely in scope both forms bind (RecvGenerator mints the ж twin beside a `ref` primary),
	// so keeping the box route there is what makes this narrowing corpus-inert.
	//
	// DIRECT selections only (len(sel.Index()) == 1). A registered method reached THROUGH an
	// embedded field — `a.add(r)` on `AddrRanges{addrRanges}` with `addrRanges.add` displaced — is a
	// PROMOTED selection whose receiver is the EMBED, not `selectorExpr.X`: spelling `Ꮡa.add(…)`
	// names the embedding type's box, which the hand-own's receiver (`ж<addrRanges>` or
	// `ref addrRanges`) cannot bind, and the promoted forwarder the generators would otherwise mint
	// is refused whenever the name collides with a package-level function (runtime's `add`) — a
	// CS1929 in the `-tests` host that no production build reaches (measured 2026-09-05, runtime
	// increment 7). The hop machinery below already answers the promoted shape from the Go body
	// (the box hop `Ꮡa.of(AddrRanges.ᏑaddrRanges).add(…)` for a direct-ж callee), displaced or not,
	// so a promoted selection falls through to it exactly as an unregistered method's does.
	if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
		if obj := sel.Obj(); obj != nil && v.isManualBoxReceiverMethod(obj) && v.exprHasReceiverBoxInScope(selectorExpr.X) {
			if ident, ok := selectorExpr.X.(*ast.Ident); ok {
				return fmt.Sprintf("%s%s.%s", AddressPrefix, v.getIdentName(ident), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
			}
		}

		// B′-S0 arm (a), OQ-7's row at the caller: a RESULT-USED call of a ref-return primary
		// (`return v.carryPropagateGeneric()` in a ж-form sibling) must bind the TWIN — the
		// primary returns `ref T`, which cannot satisfy the ж-typed consumer, and the twin
		// returns its own box, which IS Go's value here. The box must actually EXIST in scope,
		// so this gates on exprHasReceiverBoxInScope — the sub-agent's narrowing of the sibling
		// arm above, for the same reason (a `[GoRecv] this ref T` body declares no `Ꮡv`). B′-S1:
		// inside a ref-return-primary body the cascade promotes, there is no box, so the arm
		// falls through and the call binds the PRIMARY on the bare `ref` receiver — which
		// visitReturnStmt's forwarding-return prefix then returns as `return ref v.M(…)`. A
		// DISCARDED call keeps the plain alias and binds the primary — the mint-free direct form.
		if obj := sel.Obj(); obj != nil {
			if fn, isFunc := obj.(*types.Func); isFunc && packageRefReturnPrimaryMethods[fn.Origin()] && v.exprHasReceiverBoxInScope(selectorExpr.X) {
				resultUsed := true

				if discarded, isCall := v.resultDiscardedExpr.(*ast.CallExpr); isCall && discarded.Fun == selectorExpr {
					resultUsed = false
				}

				if resultUsed {
					if ident, ok := selectorExpr.X.(*ast.Ident); ok {
						return fmt.Sprintf("%s%s.%s", AddressPrefix, v.getIdentName(ident), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
					}
				}
			}
		}
	}

	// A POINTER-RECEIVER method called on an ELEMENT of a pointer-to-ARRAY, named or not —
	// `bh[i].Load()` where bh is `*buckhashArray` (`[N]atomic.UnsafePointer`, runtime
	// mprof.go), or `e[0].Set(&v.x)` where e is `*[4]field.Element`. The wrapper's ref indexer
	// yields `ref TElem`, which cannot bind a ж-form (direct-ж) extension method; route through
	// the ELEMENT BOX — `bh.at<TElem>(i).Load()` — which binds both the ж form and a [GoRecv]
	// ref form (via its generated ж overload), and whose array-index backing writes through to
	// the real element storage. The pointee is tested by its UNDERLYING type: an unnamed array
	// (or an alias of one) took the value form until 2026-12-05 and failed CS1929 on every
	// direct-ж method (filippo.io/edwards25519, go-sql-driver/mysql's dependency).
	if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodVal {
		if fn, ok := sel.Obj().(*types.Func); ok {
			if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
				if _, recvIsPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer); recvIsPtr {
					if indexExpr, ok := selectorExpr.X.(*ast.IndexExpr); ok {
						if ptr, ok := types.Unalias(v.info.TypeOf(indexExpr.X)).(*types.Pointer); ok {
							// An element that is itself a pointer is the receiver, not an address to take.
							if arrayType, ok := ptr.Elem().Underlying().(*types.Array); ok && !isPointerType(arrayType.Elem()) {
								elemTypeName := v.scopeCheckedCSTypeName(arrayType.Elem())

								// The pointer RECEIVER itself has no box to call `at` on: it renders as
								// `this ref T recv`, so `recv.at<E>(i)` named a member the value does not
								// have (CS1061, the address-chain hunt's K5: `(*r[1].get()).Inc()`). Its
								// element address is the `&recv[i]` arm's two-arg element alias, which
								// binds the ж form and, through its generated ж overload, a [GoRecv] ref one.
								// A parenthesized receiver, `(r)[1].Inc()`, is the receiver too. A direct-ж
								// receiver (`this ж<T> Ꮡr`) HAS the box and keeps the `at` form below.
								if baseIdent, isIdent := ast.Unparen(indexExpr.X).(*ast.Ident); isIdent && !v.exprIsCurrentDirectBoxReceiver(baseIdent) {
									if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(baseIdent, recvName) {
										return fmt.Sprintf("%s.%s",
											v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: indexExpr}, DefaultUnaryExprContext()),
											v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
									}
								}

								// The base renders in POINTER context so it yields the BOX, exactly as the
								// `&x[i]` arm in convUnaryExpr does: a deref-aliased pointer receiver or
								// parameter (`ref var table = ref Ꮡtable.DerefOrNull();`) otherwise renders
								// the value alias `table`, a `ref [N]E` wrapper with no `at` — CS1061 ×3 on
								// crypto/internal/fips140/nistec's `func (table *p256Table) Compute`, new at
								// 1.24 (`table[0].Set(q)`). A box-valued local is spelled the same either way.
								boxIdentContext := DefaultIdentContext()
								boxIdentContext.isPointer = true

								return fmt.Sprintf("%s.at<%s>(%s).%s",
									v.convExpr(indexExpr.X, []ExprContext{boxIdentContext}), elemTypeName,
									v.convExpr(indexExpr.Index, nil),
									v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}
						}
					}
				}
			}
		}
	}

	// When this selector is the LHS of an assignment, any nested pointer dereference in its base
	// expression must use the assignable `.Value` form, not the value-returning `~` operator — a
	// chained `(~o).stack.hi = …` (the inner `o.stack` deref via `~`) is not a variable/property
	// (CS0131). Propagate the assignment context down to the base so inner pointer-field selectors
	// emit `o.Value.stack` instead of `(~o).stack`. Only set when assigning, so reads are unchanged.
	var xContexts []ExprContext

	if context.isAssignment {
		assignContext := DefaultLambdaContext()
		assignContext.isAssignment = true
		xContexts = []ExprContext{assignContext}
	}

	// A method value through a WITNESSED type parameter calls the witness's static member (shapeWitnessMethodValue).
	if v.isMethodValue(selectorExpr, context.isCallExpr) {
		if value, ok := v.shapeWitnessMethodValue(selectorExpr); ok {
			return value
		}

		if value, ok := v.proxiedInterfaceMethodValue(selectorExpr); ok {
			return value
		}

		// One through a type parameter that keeps its C# constraint is a method group over the value, which C# boxes
		// here. The boxed struct shares its arrays with the variable it was read from, so it takes Go's receiver copy.
		if recvType := v.getExprType(selectorExpr.X); recvType != nil && typeIsTypeParam(recvType) && v.exprReadsValueNeedingClone(selectorExpr.X) {
			return fmt.Sprintf("%s.%s", appendValueClone(v.convExpr(selectorExpr.X, nil), recvType), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
		}
	}

	// A method of an embedded INTERFACE, in any position: the method group binds over the interface value the walk reaches,
	// which C# evaluates once, when the delegate is created (promotedInterfacePath).
	if v.isMethodValue(selectorExpr, context.isCallExpr) {
		if receiver := v.promotedInterfaceReceiver(selectorExpr); receiver != "" {
			return fmt.Sprintf("%s.%s", receiver, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
		}

		// A generic type of this package over the other's struct, one a function declares, and a type that the other package
		// defines over its struct have the method as an extension alone, and take a lambda.
		if path := promotedInterfacePath(v.info.Selections[selectorExpr]); path != nil {
			if cut := v.pathBeforeHiddenEmbed(path); len(cut) < len(path) {
				walk := v.pointerPromotedWalk(selectorExpr, v.convExpr(selectorExpr.X, nil), cut)

				if bound := v.definedTypeEntryValue(v.info.Selections[selectorExpr], cut, walk, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))); bound != "" {
					return bound
				}
			}
		}
	}

	// The callee of a `defer` or `go` statement selected on a type parameter's value: the method group boxes the value at the
	// statement, as a method value's above does, and takes the same copy.
	if selectorExpr == v.deferGoCallSelector {
		if copyType := v.typeParamReceiverCopyType(selectorExpr); copyType != nil && v.shapeWitnessReceiverCall(selectorExpr.X) == "" {
			return fmt.Sprintf("%s.%s", appendValueClone(v.convExpr(selectorExpr.X, nil), copyType), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
		}
	}

	// The callee of a `defer` or `go` statement, promoted from an interface two or more embeds down: the method group
	// binds over the interface itself, so a nil one panics at the statement (deferNilInterface.go).
	if selectorExpr == v.deferGoCallSelector {
		if receiver := v.deferGoInterfaceReceiver(selectorExpr); receiver != "" {
			return fmt.Sprintf("%s.%s", receiver, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
		}
	}

	// Check if this is a method value being used in an assignment
	if v.isMethodValue(selectorExpr, context.isCallExpr) && context.isAssignment {
		// A POINTER-receiver method value over a VALUE receiver expression binds the ADDRESS,
		// so it takes the method-group-over-the-box emission below and needs no receiver
		// snapshot — see methodValueBindsReceiverAddress, which visitAssignStmt consults to
		// suppress the snapshot this arm would otherwise render through.
		// Check if selector expression needs to be converted to a lambda function for assignment
		if ident, ok := selectorExpr.X.(*ast.Ident); ok {
			if v.isPackageIdentifier(ident) {
				// This is a package selector (like fmt.Println) -- no need for lambda
				return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
			}
		}

		// An INTERFACE-receiver method value delegate-binds directly: the interface method is a
		// genuine C# instance method, so a method GROUP over the evaluated receiver expression
		// both compiles and preserves Go's bind-once semantics. The synthesized lambda below both
		// re-evaluated the receiver per call AND captured it — capturing a `ref` receiver is
		// CS1628 (go/types sizes.go's `f = conf.Sizes.Alignof` inside `func (conf *Config)`).
		// Mirrors the value-context arm below, which already leaves interface receivers on the
		// plain method-group emission.
		if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
			if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil && types.IsInterface(sig.Recv().Type()) {
				return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
			}
		}

		// A POINTER-receiver method value whose receiver expression is ALREADY a pointer binds
		// the method group over the BOX, not the deref'd value alias — `resolverFunc := r.lookupIP`
		// with `r *Resolver` otherwise renders `Ꮡr.Value.lookupIP(…)` inside the lambda, a struct
		// VALUE receiver against the [GoRecv] ж<T> extension (CS1929, net lookup.go). Render the
		// receiver ident in pointer context (`Ꮡr` for a deref'd param, the plain local otherwise).
		recvExpr := ""

		if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
			if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil {
				if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
					if recvType := v.getType(selectorExpr.X, false); recvType != nil {
						if _, alreadyPtr := types.Unalias(recvType).(*types.Pointer); alreadyPtr {
							if identX, ok := selectorExpr.X.(*ast.Ident); ok {
								ptrContext := DefaultIdentContext()
								ptrContext.isPointer = true
								recvExpr = v.convIdent(identX, ptrContext)
							}
						} else {
							// A VALUE receiver expression under a POINTER-receiver method value is
							// Go's implicit address-of: `sw.Closesocket` IS `(&sw).Closesocket`. The
							// address binds ONCE and aliases the receiver's own storage — so this
							// arm takes the VALUE-context arm's emission wholesale: a method GROUP
							// over the box, with no receiver snapshot and no forwarding lambda.
							// Both of those are wrong here. The snapshot exists to preserve a VALUE
							// receiver's bind-a-COPY semantics, which a pointer receiver does not
							// have — the escape analysis already ruled the other way by heap-boxing
							// the local (see "A pointer-receiver METHOD VALUE heap-boxes its
							// receiver"), so snapshotting it produced `Ꮡcʗ1`, a box nothing
							// declares (CS0103). The lambda, in turn, called the [GoRecv] ж<T>
							// extension with a struct VALUE receiver (CS1929 / CS1501 — net's
							// `poll.CloseFunc = sw.Closesocket`, six hook installs).
							// A method promoted through a pointer EMBED binds past that pointer: Go evaluates the final receiver
							// here, so `f := o.Show; o.point = other` keeps calling the first point, where a group over `Ꮡ(o)`
							// would read o.point at each call. The group is over the box of the last pointer on the path
							// (hoistPointerPromotedReceiver), declared at the statement.
							if promotedTemp := v.hoistPointerPromotedReceiver(selectorExpr); promotedTemp != "" {
								return fmt.Sprintf("%s.%s", promotedTemp, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}

							boundRecv := v.methodValueReceiverAddress(selectorExpr)
							return fmt.Sprintf("%s.%s", boundRecv, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
						}
					}
				}
			}
		}

		// The ASSIGNMENT member of the receiver-snapshot family (the non-assignment members are
		// handled at the value-context arm below, which carries the full account). visitAssignStmt
		// asks the capture machinery for the receiver snapshot that gives `m := x.label` Go's
		// bind-a-COPY semantics, and gets one — UNLESS something has heap-boxed the variable, at
		// which point processPotentialCapture returns early on `boxRefVars` ("must NOT be
		// snapshot-captured"). That early return is right for a CLOSURE, which has to observe later
		// writes through the shared box, and wrong for a value-receiver method value, which must
		// not. With no snapshot the receiver renders as the box and is read at CALL time:
		//
		//	x := frame{Name: "a"}; f := func() string { return x.Name }; m := x.label; x.Name = "b"
		//	    Go   "a b"        the method value copied at evaluation, the closure sees the write
		//	    C#   "b b"        `var m = () => Ꮡx.Value.label();`   -- measured, built and run
		//
		// So the site mints its OWN temp exactly where the machinery declines, and only there:
		// gated on the variable actually being box-ref, so the ordinary path keeps producing the
		// one snapshot it already produces correctly (two would be a second copy of one evaluation).
		// Gated on a VALUE, non-interface receiver besides — a pointer receiver binds the ADDRESS
		// and must not be copied at all, and marking one for snapshot is what turned an earlier
		// attempt at this family into CS1003/CS1002 across production files. A seeded census of the
		// whole standard library found 54 assignment-context method-value sites, of which 8 are
		// box-ref and ALL 8 are pointer-receiver (database/sql, go/parser x4, go/types x2, net) —
		// so this arm fires nowhere in the corpus today and the emission is expected byte-identical;
		// it closes a shape that is one refactor away, not an observed wrong answer.
		if recvExpr == "" {
			if recvIdent, isIdent := selectorExpr.X.(*ast.Ident); isIdent && v.receiverCopySinkExists() && v.lambdaCapture != nil && v.isLambdaBoxRefVar(v.info.ObjectOf(recvIdent)) {
				if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
					if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil {
						_, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

						if !isPtrRecv && !types.IsInterface(sig.Recv().Type()) {
							if recvType := v.getType(selectorExpr.X, false); recvType != nil {
								if _, isPtr := types.Unalias(recvType).(*types.Pointer); !isPtr {
									v.lambdaCapture.detectingCaptures = false
									snapshotName := v.getCapturedVarName(recvIdent.Name)

									snapshotInit := v.convExprAtHoistSite(selectorExpr.X)

									v.declareReceiverCopy(snapshotName, snapshotInit, selectorExpr)
									recvExpr = snapshotName
								}
							}
						}
					}
				}
			}
		}

		if recvExpr == "" {
			recvExpr = v.convExpr(selectorExpr.X, nil)
		}

		// EVALUATE-ONCE. Go saves the receiver when the method value is created, not when the
		// resulting func is called; every emission below wraps the receiver in a LAMBDA, which
		// defers it to each invocation instead. Hoisting the already-rendered receiver into a
		// statement-level temp is kind-correct BY CONSTRUCTION rather than by a per-kind rule:
		// whatever `recvExpr` holds at this point is exactly what Go saves — a value COPY for a
		// value receiver, the bound ADDRESS for a pointer receiver (the `Ꮡ…` forms computed
		// above), the interface VALUE for an interface receiver — because the arms above have
		// already produced the kind-appropriate expression. Re-deriving it per kind here would be
		// the shape-first mistake that binds the address of a COPY.
		//
		// Measured at the family tip, all four in this arm (Go vs converted C#):
		//
		//	callRecv := makeFrame().label   receiver fn re-executed per call   1  vs  2
		//	idxMapV  := m13["k"].label      map lookup re-done per call        m13 vs M13
		//	chainPtr := p15.f.label         chain re-read through the pointer  p15 vs P15
		//	callPtr  := makePtr().bump      POINTER receiver, same as the first 1  vs  2
		//
		// The last one is why this is not restricted to value receivers: a pointer receiver's
		// expression can carry a side effect in exactly one legal shape (a call RETURNING a
		// pointer — a value result is not addressable), and it defers identically.
		promotedTemp := v.hoistPointerPromotedReceiver(selectorExpr)

		if promotedTemp == "" {
			recvExpr = v.hoistReceiverEvaluation(selectorExpr, recvExpr)
		}

		// The receiver the wrapper calls the method on: the promoted embed's own copy needs no walk.
		boundRecv := promotedTemp

		if boundRecv == "" {
			boundRecv = v.crossPackagePromotedReceiver(selectorExpr, recvExpr)
		}

		// A BOUND METHOD VALUE with parameters — `d.compute = metricReader(read).compute`
		// (runtime metrics.go; compute takes (*statAggregate, *metricValue)) — forwards through
		// a lambda carrying the METHOD'S OWN parameters: the previous emission hardcoded arity
		// zero, mismatching any non-nullary target delegate (CS1593). Parameters are explicitly
		// typed (fresh pN names — no collision with the receiver expression) so the lambda binds
		// without a target-typed inference context. Note the receiver expression is evaluated
		// inside the lambda (per call) — Go binds it once at method-value creation; acceptable
		// for the compile milestone and the simple receivers observed (documented).
		if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
			if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Params().Len() > 0 {
				paramDecls, paramUses := v.methodValueLambdaParams(sig)

				return fmt.Sprintf("%s(%s) => %s.%s(%s)", v.methodValueWrapperMark(selectorExpr), paramDecls, boundRecv,
					v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)), paramUses)
			}
		}

		return fmt.Sprintf("%s() => %s.%s()", v.methodValueWrapperMark(selectorExpr), boundRecv, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
	}

	// A method VALUE over a POINTER-receiver method in a VALUE context — a call argument
	// (`s.nonDefaultOnce.Do(s.register)`, `registerMetric(…, s.nonDefault.Load)`; internal/godebug).
	// The [GoRecv] emission is a `ref`-receiver extension, and C# cannot create a delegate from an
	// extension whose first parameter is a value type (CS1113/CS1061). Go binds the receiver ADDRESS
	// once at method-value creation (`s.register` ≡ `(&s).register`); emit that same binding through
	// the box — `Ꮡs.register` / `Ꮡs.of(Setting.ᏑnonDefault).Load` — a method group over the
	// generated ж<T> receiver overload (class-typed, delegate-legal). A receiver expression that is
	// already a pointer needs no &-synthesis and keeps the plain emission (the base renders as the
	// box itself).
	if v.isMethodValue(selectorExpr, context.isCallExpr) && !context.isAssignment {
		if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
			if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil {
				if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
					if recvType := v.getType(selectorExpr.X, false); recvType != nil {
						if _, alreadyPtr := types.Unalias(recvType).(*types.Pointer); !alreadyPtr {
							// A method promoted through a pointer EMBED binds past that pointer: Go evaluates the final receiver
							// here, so `f := o.Show; o.point = other` keeps calling the first point, where a group over `Ꮡ(o)`
							// would read o.point at each call. The group is over the box of the last pointer on the path
							// (hoistPointerPromotedReceiver), declared at the statement.
							if promotedTemp := v.hoistPointerPromotedReceiver(selectorExpr); promotedTemp != "" {
								return fmt.Sprintf("%s.%s", promotedTemp, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}

							boundRecv := v.methodValueReceiverAddress(selectorExpr)
							return fmt.Sprintf("%s.%s", boundRecv, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
						}

						// The address of a promoted method's embed, which Go finds here and panics if the pointer is nil.
						if v.promotedBindCanPanic(selectorExpr) {
							if box := v.pointerMethodFinalBox(selectorExpr, true); box != "" {
								return fmt.Sprintf("%s.%s", box, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}
						}

						// A pointer-typed IDENT base whose plain rendering is the deref'd ref-local
						// — the [GoRecv] receiver `s` itself (`s.register` inside another method of
						// *Setting) or a deref'd pointer param. The isPointer ident context renders
						// the pointer VALUE (the box `Ꮡs`), which the ж<T> overload group binds to.
						if ident, ok := selectorExpr.X.(*ast.Ident); ok {
							identContext := DefaultIdentContext()
							identContext.isPointer = true
							return fmt.Sprintf("%s.%s", v.convIdent(ident, identContext), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
						}
					}
				} else if !types.IsInterface(sig.Recv().Type()) {
					// A VALUE-receiver method value in a call-argument context — `Map(c.ToUpper, s)`
					// (bytes ToUpperSpecial; c is unicode.SpecialCase): the emitted method is an
					// EXTENSION on a value type, from which C# cannot create a delegate (CS1113).
					// Forward through the same param-carrying lambda the assignment context uses —
					// `(rune p1) => c.ToUpper(p1)` (invocation through the extension is legal; only
					// delegate creation is not). Interface receivers are excluded: an interface
					// instance method delegate-binds directly. Same documented caveat as the
					// assignment form: the receiver expression re-evaluates per call.
					paramDecls, paramUses := v.methodValueLambdaParams(sig)

					// The receiver expression is captured into the synthesized lambda, so render it in a
					// lambda conversion context: a deref-aliased pointer receiver/param inside it (`kdf`
					// in `kdf.hash.New`, crypto/internal/hpke) must go through its box `Ꮡkdf.Value`, not
					// the uncapturable `ref var kdf` alias (CS1628). The method was promoted direct-ж
					// (bodyCapturesReceiverInValueMethodValue) so the box exists. Only conversionInLambda
					// is toggled — currentLambdaVars is preserved so an ENCLOSING lambda's renames still
					// apply when this method value nests inside a func literal.
					//
					// The receiver is SNAPSHOT into a statement-level local first, because Go copies a
					// value receiver when the method value is EVALUATED, not when the resulting func is
					// called ("the method value x.M … the receiver is evaluated and saved"). Rendering
					// it live re-reads it per call, which goes wrong in two different ways depending on
					// how the enclosing slot rendered the variable — and both were measured against
					// `go run` before this was written:
					//
					//	`[]func() string{x.label, …}`  ->  `() => Ꮡx.Value.label()`  ->  Go `a b`, C# `b b`
					//	`[]any{x.label, …}`            ->  `() => x.label()`         ->  CS8175 (ref local)
					//
					// The assignment context reaches the same shape through visitAssignStmt's two
					// method-value sites, which snapshot only while nothing else has heap-boxed the
					// variable; once something has, the box render wins there too. One cause, three
					// presentations. The snapshot's initializer is rendered OUTSIDE lambda context (it
					// sits at statement level, where the plain local/alias is in scope) while the
					// wrapper body binds the snapshot name, so the box rewrite in convIdent — which
					// would otherwise turn the renamed ident into `Ꮡxʗ1.Value`, a box that does not
					// exist — is bypassed entirely rather than fought.
					//
					// Gated on a statement-level sink EXISTING: the declaration has to land somewhere,
					// and a rename with nowhere to declare is CS0103. Where there is no sink the
					// previous rendering stands — declare-or-do-not-rename. Restricted to a plain
					// IDENT receiver of non-pointer type, which is the shape the census found; a
					// POINTER receiver expression auto-deref'd to a value receiver takes the pointee
					// hoist immediately below instead, because what it has to snapshot is the DEREF.
					//
					// A defer or go ARGUMENT converts with no statement sink, so every arm below declined there and
					// the deferred call read its receiver when it ran (`defer use(n.Val)` printed a later write to
					// `*n`). The statement's own prelude takes the temp instead: visitDeferStmt and visitGoStmt
					// write it ahead of the defer or go, exactly where Go evaluates the argument.
					snapshotName := ""

					if v.hoistedDecls == nil && v.deferGoArgSink != nil {
						v.hoistedDecls = v.deferGoArgSink
						defer func() { v.hoistedDecls = nil }()
					}

					// A promoted method reached through a pointer copies the embed itself (pointerPromotedValuePath).
					promotedTemp := v.hoistPointerPromotedReceiver(selectorExpr)
					snapshotName = promotedTemp

					// A package-level initializer has no capture machinery: its receiver variable takes the spill.
					if _, isIdent := selectorExpr.X.(*ast.Ident); isIdent && snapshotName == "" && v.packageReceiverCopySink() {
						if _, isVar := v.info.ObjectOf(selectorExpr.X.(*ast.Ident)).(*types.Var); isVar && !v.receiverExprIsAutoDerefdPointee(selectorExpr) {
							snapshotName = v.hoistReceiverTemp(selectorExpr.X, false, selectorExpr)
						}
					}

					if recvIdent, isIdent := selectorExpr.X.(*ast.Ident); isIdent && snapshotName == "" && v.receiverCopySinkExists() && v.lambdaCapture != nil {
						if recvType := v.getType(selectorExpr.X, false); recvType != nil {
							if _, isPtr := types.Unalias(recvType).(*types.Pointer); !isPtr {
								// getCapturedVarName only advances its per-name counter once the
								// detection phase is over (prepareStmtCaptures clears the flag for the
								// same reason); minting while it is still set hands out one name twice.
								v.lambdaCapture.detectingCaptures = false
								snapshotName = v.getCapturedVarName(recvIdent.Name)

								snapshotInit := v.convExprAtHoistSite(selectorExpr.X)

								// Leading newline+indent per entry is the hoisted-decls convention; the
								// TRAILING pair is what generateCaptureDeclarations also writes, and is
								// what keeps the following text off this declaration's line — the flush
								// substitutes the buffer FOR the statement's own leading newline (see
								// visitAssignStmt's flush), so a buffer that only leads glues the next
								// statement on. Same reasoning convSyscallFunnelCall records for its
								// temps.
								v.declareReceiverCopy(snapshotName, snapshotInit, selectorExpr)
							}
						}
					}

					// The AUTO-DEREF'd pointee — the VALUE-context member of the shape the assignment
					// arm hoists through hoistReceiverEvaluation, and broken here in exactly the same
					// way: `call(h.p.label)` with `p *frame` renders the box into the wrapper and
					// offers a `ж<frame>` to an extension that wants a `frame` (**CS1929**), while Go
					// saved `(*h.p)`'s copy when the argument was evaluated. Same two narrowings as
					// the assignment arm (a deref-aliased ident is already the value; a promoted
					// method keeps its `.of(…)` hop emission), and the same sink rule — no sink, no
					// rename.
					if snapshotName == "" && v.receiverExprIsAutoDerefdPointee(selectorExpr) {
						if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
							snapshotName = v.hoistReceiverTemp(selectorExpr.X, !v.exprIsDerefAliasedPointer(selectorExpr.X), selectorExpr)
						}
					}

					// A receiver expression that is a CHAIN rooting at a REF-LOWERED ident — the
					// enclosing method's `[GoRecv] this ref T` receiver, or a deref-aliased pointer
					// parameter. NEITHER arm above sees it: it is not a bare ident, so the snapshot
					// arm declines, and it is VALUE-typed, so there is no auto-deref'd pointee to
					// hoist. Rendered live it puts the ref ALIAS inside the wrapper, and a ref local
					// cannot be captured by a lambda (**CS1628**) — crypto/tls's `hs.suite.hash.New`,
					// nine sites across handshake_{client,server}_tls13 (3 + 6, measured at the base).
					//
					// The remedy is the hoist that already exists — hoistReceiverEvaluation's
					// non-ident tail takes this same route on the ASSIGNMENT path — and it needs no
					// new machinery here: hoistReceiverTemp writes into hoistedDecls and names itself
					// through getCapturedVarName, both live at these sites (measured: neither is nil,
					// which is what the argument arm's earlier decline had been mistaken for). The
					// temp is also what Go's semantics ask for independently of the capture — a method
					// value saves its receiver when it is EVALUATED, not when the resulting func is
					// called — so the once-evaluation is the fix and the capture cure is a consequence.
					//
					// `deref` is FALSE: the chain is already value-typed, and the `~` hops inside its
					// rendering belong to the pointer FIELDS it crosses rather than to this receiver,
					// so a `~` on top would deref a non-pointer (CS0023).
					//
					// The same temp serves every other receiver that is not an identifier, for Go's reason alone,
					// whatever its root: a call, an index, a map read, an assertion, a receive or a field chain
					// rendered inside the wrapper ran at each call of the func value, not once at binding.
					// `twice(mk().Val)` called mk twice and `never(mk().Val)` never; `keep(s[0].Val); s[0].kind = 9`
					// read 9 where Go saved 7; and `twice((<-ch).Val)` received twice. This arm was first narrowed
					// to a ref-lowered root, the shape that did not compile; a chain rooted at a pointer local
					// (crypto/tls's `cipherSuite.hash.New`) compiled and read its receiver late. A PROMOTED method
					// (selection depth > 1) through value embeds only copies the outer value, which copies the embed too
					// (valuePromotedValuePath): `twice(mkv().Val)` called mkv at each call before. One whose path
					// crosses a pointer copies the embed itself (hoistPointerPromotedReceiver, above). A CONSTANT
					// receiver (`floatEncoder(32).encode`, encoding/json) or a composite literal of constants
					// (`T{}.Name`) builds the same value at every call, so it stays inline: a temp would add a line
					// and save nothing.
					if snapshotName == "" && !v.receiverIsSameAtEveryCall(selectorExpr.X) {
						if _, recvIsIdent := ast.Unparen(selectorExpr.X).(*ast.Ident); !recvIsIdent {
							if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && (len(sel.Index()) == 1 || valuePromotedValuePath(sel)) {
								snapshotName = v.hoistReceiverTemp(selectorExpr.X, false, selectorExpr)
							}
						}
					}

					recvRender := snapshotName

					if recvRender == "" {
						recvRender = v.convExprInLambdaContext(selectorExpr.X)
					}

					if promotedTemp == "" {
						recvRender = v.crossPackagePromotedReceiver(selectorExpr, recvRender)
					}

					return fmt.Sprintf("%s(%s) => %s.%s(%s)", v.methodValueWrapperMark(selectorExpr), paramDecls, recvRender,
						v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)), paramUses)
				}
			}
		}
	}

	// Check if the selector BASE itself is an explicit dereference (or a pointer conversion whose
	// result the special-cased branch below derefs). This must inspect only the base's own outermost
	// shape — unwrapping parens and looking through a conversion-call's operand — NOT the whole
	// subtree: a `*T` star buried in an ARGUMENT (`stringStructOf((*string)(e.data)).str`, where the
	// star belongs to the conversion inside the call's argument) does not dereference the call's
	// RESULT, and treating it as if it did skipped the auto-deref (`.str` on the returned `ж<T>` box,
	// CS1061 — runtime arena.go; same for an extra-paren conversion base, mheap.go's
	// `((*specialWeakHandle)(unsafe.Pointer(…))).handle`).
	containsExplicitDeref := func(expr ast.Expr) bool {
		for {
			switch e := expr.(type) {
			case *ast.ParenExpr:
				expr = e.X
				continue
			case *ast.StarExpr:
				return true
			case *ast.CallExpr:
				// A pointer-CONVERSION base `(*T)(p)` — the Fun is a parenthesized star — reaches the
				// dedicated conversion branch below (which appends `.Value` itself); a plain call result
				// is NOT a deref regardless of stars inside its arguments.
				if parenFun, ok := e.Fun.(*ast.ParenExpr); ok {
					if _, isStar := parenFun.X.(*ast.StarExpr); isStar {
						return true
					}
				}

				return false
			default:
				return false
			}
		}
	}

	// Get the original expression type and check if it's a pointer
	if exprType := v.info.TypeOf(selectorExpr.X); exprType != nil {
		// A STAR base that is still POINTER-typed after its own deref — `(*outer.ptr).Value`
		// where ptr is a DOUBLE pointer (`**Inner`): the star peels one level (`outer.ptr.Value`,
		// a ж<Inner>), and Go's selector auto-deref supplies the second. Skipping the
		// suppression lets the normal pointer-base field handling below add it; treating the
		// star as a full deref left `.Value` on the box (CS1061 — surfaced when the
		// one-star-one-deref fix removed the old double-`.Value` compensation in convStarExpr).
		// Gated to ACTUAL star bases: a pointer-CONVERSION base (`(*T)(p).field`) is also
		// pointer-typed but must keep its dedicated branch below.
		starBaseStillPointer := false
		{
			unwrapped := ast.Expr(selectorExpr.X)

			for {
				if paren, ok := unwrapped.(*ast.ParenExpr); ok {
					unwrapped = paren.X
					continue
				}

				break
			}

			if _, isStar := unwrapped.(*ast.StarExpr); isStar {
				_, starBaseStillPointer = exprType.Underlying().(*types.Pointer)
			}
		}

		// Check if the selector base is itself an explicit dereference (or a pointer conversion)
		if containsExplicitDeref(selectorExpr.X) && !starBaseStillPointer {
			// Unwrap enclosing parens so an extra-paren conversion base — mheap.go's
			// `((*specialWeakHandle)(unsafe.Pointer(…))).handle` — reaches the conversion branch
			// (the same extra-paren blind spot the reinterpret routing had).
			baseExpr := selectorExpr.X

			for {
				if paren, ok := baseExpr.(*ast.ParenExpr); ok {
					baseExpr = paren.X
					continue
				}

				break
			}

			// An EXPLICIT dereference of a pointer conversion, `(*(*T)(conv)).F`, selects the same
			// variable as the implicit `(*T)(conv).F`, so it takes the conversion branch below with the
			// conversion as its base. Rendered through the star instead, the base was `~cast`, a COPY:
			// a field store was CS0131 (sqlite-cs S17, 929 sites in modernc.org/sqlite/lib), and a
			// pointer-receiver method would have run on the copy.
			renderedBase := selectorExpr.X

			if call := v.derefdPointerConversion(baseExpr); call != nil {
				baseExpr, renderedBase = call, call
			}

			if callExpr, ok := baseExpr.(*ast.CallExpr); ok {
				// Check if the call expressions is a parenthesized expression
				if _, ok := callExpr.Fun.(*ast.ParenExpr); ok {
					// For a pointer-conversion-then-method like `(*atomic.Uint32)(c).Store(v)`, the
					// converted X is a heap box `ж<T>`. Appending `.Value` derefs it to a value, which
					// is only right for a VALUE-receiver method; a POINTER-receiver method (`func
					// (c *T) Store`) binds to the `ж<T>` overload, so the box itself is the receiver
					// and `.Value` must be omitted.
					if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.MethodVal {
						if sig, ok := sel.Obj().Type().(*types.Signature); ok && sig.Recv() != nil {
							if _, isPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtr {
								return fmt.Sprintf("(%s).%s", v.convExpr(renderedBase, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}
						}
					}

					// A FIELD of the converted pointer reads and writes as a named pointer's does, `p.f`: the field property
					// go2cs-gen emits (fieldPropertySelector), where one serves the selection. Through `.Value` the site read the
					// WHOLE struct first, and a view whose pointee holds a reference has no address for that read, so
					// `(*withIP)(unsafe.Pointer(&w)).b` refused where the same view named, `v := …; v.b`, reads w.b as Go
					// does (COORD 062114Z, the option A unnamed-view follow-up). A selection no property serves keeps `.Value`.
					if ptr, ok := types.Unalias(v.info.TypeOf(callExpr)).(*types.Pointer); ok && v.fieldPropertyServesSelection(selectorExpr, ptr.Elem()) {
						v.recordFieldAccessType(ptr.Elem())

						return fmt.Sprintf("(%s).%s", v.convExpr(renderedBase, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
					}

					// A slice's array read by a method with a value receiver renders as the array itself (sliceArrayRead.go).
					if packageSliceArrayReads[callExpr] != sliceArrayNotRead {
						return fmt.Sprintf("%s.%s", v.convExpr(renderedBase, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
					}

					return fmt.Sprintf("(%s).Value.%s", v.convExpr(renderedBase, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
				}
			}

			// A DIRECT-ж (box-receiver) method called through the explicit dereference, `(*p).Wrap(1)`: Go
			// takes `&(*p)`, which is `p`. The dereference renders the VALUE (`p.ValueSlot`, or a parameter's
			// alias), on which the `this ж<T>` extension cannot bind -- for a named func type no overload takes
			// the value at all (CS1929, P3's read of F2). The &-machinery renders `&*p` as the pointer itself.
			if _, isStar := baseExpr.(*ast.StarExpr); isStar && context.isCallExpr && v.selectorCallsDirectBoxMethod(selectorExpr) {
				ptrAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: baseExpr}, DefaultUnaryExprContext())
				return fmt.Sprintf("%s.%s", ptrAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
			}

			return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
		}

		if selection, ok := v.info.Selections[selectorExpr]; ok && selection.Kind() == types.FieldVal {
			if ptrType, isPtrType := types.Unalias(exprType).(*types.Pointer); isPtrType {
				// A local reinterpreted from unsafe.Pointer reads its fields through the generated field
				// properties, at the Go offset when it aliases native memory (see fieldAccess.go).
				if pointee := v.fieldAccessLocal(selectorExpr.X); pointee != nil {
					if result, ok := v.fieldAccessSelector(selectorExpr, pointee); ok {
						return result
					}
				}

				// Check if the expression is *directly* an intra-function identifier (the
				// receiver or a parameter) — a value-ref receiver/param accesses its fields
				// without a deref. Use a direct type assertion, NOT getIdentifier (which digs
				// to the root of a selector chain): for `e.list.root` the X is `e.list` (a
				// pointer field), which must be dereferenced even though the chain roots at `e`.
				if exprIdent, isIdent := selectorExpr.X.(*ast.Ident); v.inFunction && isIdent {
					if obj := v.info.ObjectOf(exprIdent); obj != nil {
						// Check if it's a receiver or parameter pointer variable
						if selVar, ok := obj.(*types.Var); ok {
							// If it's a receiver, skip dereferencing
							if v.currentFuncSignature.Recv() == selVar && !v.pointerParamIsLocal(selVar) {
								return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}

							// Check if it's a function parameter — asked of the enclosing DECLARATION's
							// parameter objects, never of currentFuncSignature.
							//
							// The exemption is only true of a parameter visitFuncDecl emitted, because
							// that is what gives a pointer parameter its deref ALIAS (`ж<T> Ꮡp` in the
							// signature plus `ref var p = ref Ꮡp.DerefOrNull()` at entry), leaving the
							// Go name already a value. A func LITERAL's pointer parameter has no such
							// alias — the name IS the raw box — so it must take the deref below.
							//
							// currentFuncSignature cannot tell the two apart: convFuncLit SEEDS it with
							// the literal's OWN signature when it is nil (needed for nil-safety at the
							// receiver test just above), and nil is exactly the state of a package-level
							// `var` initializer converted before any func declaration in its file. The
							// literal's own parameter then matched this loop and the deref was dropped:
							// net/http's `var hostPortHandler = HandlerFunc(func(w ResponseWriter, r
							// *Request){…})` emitted `r.Close` / `r.RemoteAddr` on a `ж<Request>` (CS1061
							// x2), while every sibling handler literal inside a function body — where the
							// signature is the ENCLOSING declaration's — emitted `(~r).RemoteAddr`
							// correctly. Method calls on the same parameter were never affected: their
							// branches below already ask identIsParameter, which is object-identity based
							// and populated only by visitFuncDecl. Ask the same question here.
							if v.identIsParameter(exprIdent) {
								return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}
						}
					}
				}

				if obj := v.info.ObjectOf(selectorExpr.Sel); obj != nil {
					// Check if the field belongs to the struct that the pointer points to, rather than
					// to the pointer itself, if so, the pointer has been automatically dereferenced
					if _, ok := obj.(*types.Var); ok {
						// Make sure the field is not receiver target. The field may be a DIRECT member or
						// PROMOTED through an embedded field — both auto-dereference the pointer in Go, so
						// the check must recurse into embeds (a direct-fields-only check missed promoted
						// fields → `x.PromotedField` on a `ж<T>` box without a deref → CS1061).
						if structType, ok := ptrType.Elem().Underlying().(*types.Struct); ok {
							if structFieldReachable(structType, selectorExpr.Sel.Name) {
								// Go's `p.f`, through the generated field property (fieldPropertySelector).
								if result, ok := v.fieldPropertySelector(selectorExpr, ptrType.Elem(), xContexts); ok {
									return result
								}

								// If the field belongs to the struct, automatically dereference the pointer
								if context.isAssignment || inlineArrayHeld(ptrType.Elem()) || (holdsDefinedArray(obj.Type(), 0) && v.isUsedInPlace(selectorExpr)) {
									// Left-hand side of assignment cannot use pointer dereference operator. Nor can a struct
									// that holds its arrays inline: the operator reads a copy, arrays and all, and a store
									// into one, `u.A[i][j] = x`, was made to that copy. Nor a field of a defined array type that is
									// sliced or changed: it has its elements from the first use on, so the slice `u.A[:]` of a copy was the copy's own.
									return fmt.Sprintf("%s.Value.%s", v.convExpr(selectorExpr.X, xContexts), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
								} else if foreignStructFieldCopies(ptrType.Elem(), obj.Type()) {
									return fmt.Sprintf("%s.GoValue().%s", v.convExpr(selectorExpr.X, xContexts), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
								} else {
									return fmt.Sprintf("(%s%s).%s", PointerDerefOp, v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
								}
							}
						}
					}
				}
			} else if wrapper, isNamed := types.Unalias(exprType).(*types.Named); isNamed {
				// A NAMED pointer type, `type PP *point`: Go's `p.f` is `(*p).f`, as through the unnamed pointer
				// (TS row C18). The wrapper forwards the generated field property (namedPointerFieldSelector);
				// any other field reads through the wrapper's ref Value, which a read and a write both bind.
				if ptrType, isPtrType := wrapper.Underlying().(*types.Pointer); isPtrType {
					if structType, ok := ptrType.Elem().Underlying().(*types.Struct); ok && structFieldReachable(structType, selectorExpr.Sel.Name) {
						if result, ok := v.namedPointerFieldSelector(selectorExpr, wrapper, ptrType.Elem(), xContexts); ok {
							return result
						}

						// A named pointer type itself named Value declares the member as NamedWrapperValue (pointerWrapperMember).
						return fmt.Sprintf("%s.%s.%s", v.convExpr(selectorExpr.X, xContexts), v.pointerWrapperMember(wrapper, "Value"), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
					}
				}
			}
		}
	}

	// A pointer-receiver method PROMOTED through a single embedded field — `t.modify(…)` where `t` is a
	// `*timeTimer` and `modify` is a `(*timer)` method reached through timeTimer's embedded `timer` field
	// (Go auto-takes `&t.timer` for the promoted receiver). The receiver box (`t` / `Ꮡt`, a
	// `ж<timeTimer>`) is not the `ж<timer>` the promoted method's ж/[GoRecv]-ref overload binds to
	// (CS1929). Descend into the embedded field's box via the &-machinery — `t.of(timeTimer.Ꮡtimer)` —
	// exactly as the *explicit* `t.timer.modify(…)` already renders (the `&receiver.field` branch in
	// convUnaryExpr handles the pointer-param-vs-local box distinction: `Ꮡt` for a deref'd param, `t`
	// for a pointer local). An ALL-VALUE promotion chain of any depth descends hop by hop —
	// `tt.Common()` on reflect's `sliceType` (embeds `abi.SliceType`, which embeds `abi.Type`, the
	// method's receiver) appends an `.of(abi.SliceType.ᏑType)` view per extra hop (CS1929 ×4). A
	// deeper chain with a POINTER embed past the first hop falls through unchanged. A non-promoted
	// call (Index len 1) and an explicit `x.field.method` (also len 1) never match here.
	// A method CALL with a VALUE receiver reached through a POINTER expression — Go auto-derefs
	// (`z := new(nat); z.make(n)` calls make on *z). A deref-aliased pointer PARAM or RECEIVER
	// already renders as its value alias, but a pointer LOCAL (or other pointer-valued expr)
	// renders as the box, which the value-receiver extension cannot bind (math/big's nat
	// CS1929 ×9). go2cs-gen gives each such method a `make(this ж<nat> Ꮡz, …)` twin that copies *z
	// after the arguments are evaluated, as Go does, so the call is written as Go writes it, `z.make(n)`
	// (valueMethodHasBoxTwin); a method the twin is not guaranteed for keeps the value deref,
	// `(~z).make(n)`. Direct (Index len 1) methods only — promoted chains keep their own `.of()` hop
	// machinery below. A method VALUE (`f := z.make`) is not a call and never reaches this branch.
	if context.isCallExpr {
		if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
			if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
				if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil {
					_, isPtrRecvMethod := types.Unalias(sig.Recv().Type()).(*types.Pointer)

					if !isPtrRecvMethod && !types.IsInterface(sig.Recv().Type()) {
						if _, exprIsPtr := types.Unalias(v.getExprType(selectorExpr.X)).(*types.Pointer); exprIsPtr {
							needsDeref := v.pointerExprRendersAsBox(selectorExpr.X)

							if needsDeref {
								// Not for the selector of a deferred or spawned call: Go copies *p at the defer or go
								// statement, and the lowering snapshots the receiver text there, so it must be the copy
								// (`(~p)`), not the box the twin would copy from when the call runs.
								if v.valueMethodHasBoxTwin(funcObj, sig) && selectorExpr != v.deferGoCallSelector {
									return fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
								}

								return fmt.Sprintf("(%s%s).%s", PointerDerefOp, v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}

							// A deref-aliased pointer PARAM, or the receiver of a direct-ж method, renders as its value
							// alias (`ref var p = ref Ꮡp.DerefOrNull()`), and a nil one is a null ref. `p.M()` on the alias
							// copies *p into M's `this T` while the arguments are still being built, before they run, and a
							// method that never reads its receiver lets the JIT drop that copy at full optimization, and the
							// nil-pointer fault with it. Through the box the twin copies *p after the arguments, as Go does,
							// and fails on nil through ж<T>'s own check: `Ꮡp.M()`. A pointer method that calls a value method
							// on its own receiver is emitted over the box for this reason (bodyCallsValueMethodOnReceiver),
							// so its receiver takes this branch too. Not for the selector of a
							// deferred or spawned call, whose receiver Go copies at the statement (deferGoCallSelector).
							if !needsDeref && v.exprHasReceiverBoxInScope(selectorExpr.X) && v.valueMethodHasBoxTwin(funcObj, sig) && selectorExpr != v.deferGoCallSelector {
								return fmt.Sprintf("%s.%s", v.identBoxExpr(selectorExpr.X.(*ast.Ident)), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
							}

						}
					}
				}
			}
		}
	}

	// A CALL of a method promoted from an interface whose own embedded field is hidden from here, reached past an
	// EXPORTED embed of another package that hides a field below it: `type Outer struct{ lib.Handle }` over lib's
	// `Handle{ holder }`, `holder{ decoderI }`. The walk stops at the struct above the first hidden field and calls the
	// member go2cs-gen gives it there, `o.Value.Handle.Decode()` (hiddenEmbedPromotion.go). The arm below takes the
	// path whose FIRST hop is hidden.
	if context.isCallExpr {
		if member, ok := v.hiddenInterfaceCutMember(selectorExpr); ok {
			return member
		}
	}

	// A method promoted through an embedded INTERFACE field — signalCtx embeds
	// context.Context, and `c.Done()` is the interface VALUE's method (no signalCtx
	// extension exists), so the bare call bound an unrelated same-package extension by
	// NAME (sync's Done, CS1929 x2 in os/signal). Hop through the field:
	// `(~c).Context.Done()` — deref a pointer local; a deref-aliased param/receiver
	// already renders as the value alias.
	if context.isCallExpr {
		if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) >= 2 {
			recvType := v.info.TypeOf(selectorExpr.X)

			if ptr, ok := recvType.Underlying().(*types.Pointer); ok {
				recvType = ptr.Elem()
			}

			if structType, ok := recvType.Underlying().(*types.Struct); ok {
				embedField := structType.Field(sel.Index()[0])

				if embedField.Embedded() {
					// A deeper path qualifies only when it starts at a hidden foreign embed and ends at an interface embed
					// hidden as well: `Handle{decHolder{decoderI}}`, where the call names Handle's own promoted member below.
					_, isIface := embedField.Type().Underlying().(*types.Interface)
					isIface = isIface && len(sel.Index()) == 2 || v.embedFieldHiddenFromHere(embedField) && v.selectionEndsInHiddenInterface(sel)

					if isIface {
						xExpr := v.convExpr(selectorExpr.X, nil)

						if _, exprIsPtr := types.Unalias(v.getExprType(selectorExpr.X)).(*types.Pointer); exprIsPtr {
							needsDeref := true

							if ident, isIdent := selectorExpr.X.(*ast.Ident); isIdent {
								if v.identIsParameter(ident) {
									needsDeref = false
								}

								// Object identity, not name: a pointer LOCAL shadowing the
								// receiver name renders as its box and still needs the deref
								// (identResolvesToReceiver).
								if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(ident, recvName) {
									needsDeref = false
								}
							}

							if needsDeref {
								xExpr = fmt.Sprintf("(%s%s)", PointerDerefOp, xExpr)
							}
						}

						// An unexported embedded field of another package does not bind from here: the call names the
						// struct's own promoted member instead (hiddenEmbedPromotion.go).
						if v.embedFieldHiddenFromHere(embedField) {
							return fmt.Sprintf("%s.%s", xExpr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
						}

						// The hop names the FIELD as DECLARED: an interface embedded in a struct of its own simple name
						// (`type Conn struct{ net.Conn }`) is declared `ΔConn` (CS0542), and the bare `.Conn` hop binds
						// nothing (CS1061; behavioral SameNameInterfaceEmbed).
						embedName := getCoreSanitizedIdentifier(embedField.Name())

						if fieldCollidesWithOwnerType(embedField.Name(), recvType) {
							embedName = removeLeadingSanitizationMarker(typeCollidingFieldName(getCoreSanitizedIdentifier(embedField.Name())))
						}

						return fmt.Sprintf("%s.%s.%s", xExpr, embedName, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)))
					}
				}
			}
		}
	}

	if context.isCallExpr && v.isPointerReceiverMethodCall(selectorExpr) {
		if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) >= 2 {
			recvType := v.info.TypeOf(selectorExpr.X)

			if ptr, ok := recvType.Underlying().(*types.Pointer); ok {
				recvType = ptr.Elem()
			}

			if structType, ok := recvType.Underlying().(*types.Struct); ok {
				embedField := structType.Field(sel.Index()[0])

				// Only a VALUE (struct) embedded field needs the box descent: the field itself is not a
				// box, so `&field` (`.of(Type.Ꮡfield)`) materializes the `ж<field>` the promoted method
				// binds to. A POINTER embed (`traceWriter` embeds `traceBufPtr` = `*traceBuf`) already
				// yields the box as the field VALUE (`w.traceBuf`), so it is left to the existing
				// field-access handling — taking its address would double-box to `ж<ж<T>>` (CS1929).
				if embedField.Embedded() {
					if ptr, isPtr := embedField.Type().Underlying().(*types.Pointer); isPtr {
						// A POINTER embed whose embedded type is CROSS-PACKAGE has no generated
						// method forwarder: method promotion is syntax-resolved, and a metadata
						// embed promotes FIELDS only (the StructTypeTemplate metadata fallback) —
						// `t.Uncommon()` on `Δrtype` (embeds `*abi.Type`, runtime type.go) is
						// CS1929. Emit the explicit hop through the embed field's box —
						// `t.Type.Uncommon(…)`, as Go's own `t.Type.Uncommon(…)` reads. A same-package
						// pointer embed keeps its generated forwarder (no churn).
						if named, ok := ptr.Elem().(*types.Named); ok {
							// An UNEXPORTED pointer embed of a FOREIGN package whose embedded type is declared
							// beside the outer struct: the hop below would name the field, which is `internal` to
							// that package's assembly (CS0122: `o.obj.Value.IncO()` on lib's `Outer{base; *obj}`
							// from main). The hop's premise, "no generated forwarder", is a property of the OUTER
							// struct's package, not the caller's: the outer type's own generator saw the embedded
							// type and emitted the public promoted forwarders (`IncO(this ref Outer)`,
							// `IncO(this ж<Outer>)`), so the call goes to the outer value or box, as the
							// value-embed foreignUnexportedHop arm below does.
							if len(sel.Index()) == 2 && !embedField.Exported() && embedField.Pkg() != nil && embedField.Pkg() != v.pkg {
								if outer, isNamed := types.Unalias(recvType).(*types.Named); isNamed && outer.Obj().Pkg() == named.Obj().Pkg() {
									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.hiddenPointerEmbedReceiver(selectorExpr.X),
										v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}
							}

							// The pointer-embed hop stays single-level (Index == [embed, method]);
							// a deeper chain THROUGH a pointer embed falls through unchanged.
							if len(sel.Index()) == 2 && named.Obj().Pkg() != nil && named.Obj().Pkg() != v.pkg {
								// The hop names the FIELD, which is struct-scoped: a field named
								// like a Δ-renamed package type (rtype's embedded `Type` vs the
								// reflectlite `Type` interface) is DECLARED unrenamed, so the hop
								// must not apply the package-level rename (`t.ΔType` is CS1061).
								// The method binds the embed field's box, a [GoRecv] ref method through
								// its generated ж twin: Go passes the embedded pointer as it is, so a nil
								// one reaches the method, which `.Value` would refuse.
								xExpr := v.convExpr(selectorExpr.X, nil)

								// X itself may be a POINTER rendering as a raw BOX (a ж local,
								// not a deref-aliased param/receiver) — hop through its Value
								// first (unique's `m.Load(value)` with m a ж<uniqueMap[T]>
								// local emitted `m.HashTrieMap…`, CS1061 ×4).
								if _, xIsPtr := v.info.TypeOf(selectorExpr.X).Underlying().(*types.Pointer); xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X) {
									xExpr += ".Value"
								}

								return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s.%s", xExpr,
									v.structFieldMemberName(&ast.Ident{Name: embedField.Name()}, selectorExpr.X), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
							}
						}

						// A POINTER embed of a type from a package the converter never emits (testing's
						// T, B and F are hand-owned) with the method deeper than the embed: Go's promotion
						// runs through fields the hand-written type does not declare (`T.common`), so the
						// all-value tail below named `testing.T.Ꮡcommon` (CS0117, gorilla/websocket's
						// `type h struct{ *testing.T }` calling `t.Logf`). The hand-owned type declares the
						// promoted surface itself (testing.cs's `Logf(this ж<T> t, …)`), so the call binds
						// on the embed field's box: `t.T.Logf("x")`.
						if handOwned, isNamed := types.Unalias(ptr.Elem()).(*types.Named); isNamed && len(sel.Index()) > 2 &&
							handOwned.Obj().Pkg() != nil && isNonConvertedStdLibPackage(handOwned.Obj().Pkg().Path()) {
							xExpr := v.convExpr(selectorExpr.X, nil)

							if _, xIsPtr := v.info.TypeOf(selectorExpr.X).Underlying().(*types.Pointer); xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X) {
								xExpr += ".Value"
							}

							return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s.%s", xExpr,
								v.structFieldMemberName(&ast.Ident{Name: embedField.Name()}, selectorExpr.X), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
						}

						// A POINTER embed followed by an all-VALUE tail. net/http's transport test is
						// the shape — `type breakableConn struct { net.Conn; *brokenState }` over
						// `type brokenState struct { sync.Mutex; broken bool }` — so `w.Lock()` inside
						// `(*breakableConn).Write` promotes TWO hops. Neither arm claimed it: the
						// cross-package pointer arm just above is single-level by construction, and the
						// all-value descent below refuses a chain that STARTS at a pointer embed. It
						// fell through to the bare `Ꮡw.Lock()`, which binds nothing on the box and lets
						// overload resolution reach an unrelated same-named extension — CS1929 naming
						// `http_package.fakeLocker` from a transport test, the same misleading shape a
						// missing hop always produces.
						//
						// The first hop needs no &-machinery precisely BECAUSE it is a pointer embed:
						// the field's VALUE already IS the `ж<brokenState>` box (the reason the arm
						// above leaves pointer embeds to ordinary field access). Every remaining hop is
						// a value embed, so it composes as the same `.of(<Owner>.Ꮡ<field>)` view the
						// all-value descent uses, landing on the ж<> box of the method's receiver type:
						// `w.brokenState.of(brokenState.ᏑMutex).Lock()`. A tail broken by a second
						// pointer embed or a non-struct hop falls through unchanged, as before.
						if len(sel.Index()) > 2 {
							tailStruct, tailOK := ptr.Elem().Underlying().(*types.Struct)
							tailFields := make([]*types.Var, 0, len(sel.Index())-2)
							allValueTail := true
							foreignUnexportedTail := false

							for _, idx := range sel.Index()[1 : len(sel.Index())-1] {
								if !tailOK {
									allValueTail = false
									break
								}

								hop := tailStruct.Field(idx)

								if !hop.Embedded() {
									allValueTail = false
									break
								}

								if _, isHopPtr := hop.Type().Underlying().(*types.Pointer); isHopPtr {
									allValueTail = false
									break
								}

								if !hop.Exported() && hop.Pkg() != nil && hop.Pkg() != v.pkg {
									foreignUnexportedTail = true
								}

								tailFields = append(tailFields, hop)
								tailStruct, tailOK = hop.Type().Underlying().(*types.Struct)
							}

							if allValueTail && len(tailFields) > 0 {
								// The pointer embed itself hidden from here, the single-level arm's case one hop deeper
								// (`DayBuilder{*builder}`, `builder{Base}` of another package, `days.Add(1)`): the hops
								// below would name the internal field (CS0122). The struct holding it has the promoted
								// forwarders of its own package's generator, so the call stops there.
								if outer, isNamed := types.Unalias(recvType).(*types.Named); isNamed && v.embedFieldHiddenFromHere(embedField) && outer.Obj().Pkg() == embedField.Pkg() {
									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.hiddenPointerEmbedReceiver(selectorExpr.X),
										v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}

								xExpr := v.convExpr(selectorExpr.X, nil)

								// X itself may render as a raw BOX (a ж local rather than a
								// deref-aliased param/receiver) — hop through its Value first, exactly
								// as the single-level pointer arm above does.
								if _, xIsPtr := v.info.TypeOf(selectorExpr.X).Underlying().(*types.Pointer); xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X) {
									xExpr += ".Value"
								}

								hopExpr := fmt.Sprintf("%s.%s", xExpr, v.structFieldMemberName(&ast.Ident{Name: embedField.Name()}, selectorExpr.X))

								// Through an UNEXPORTED value embed of a FOREIGN package the tail's `.of(<Owner>.Ꮡ<field>)` view
								// names that package's `internal` field reference, invisible from this assembly (CS0117:
								// client-go's typed/core/v1 `e.List(…)`, events embedding *gentype.ClientWithListAndApply
								// whose alsoLister holds List). The pointer embed's value already IS the box of its type, and
								// that type's package generates the public `M(this ж<Owner>)` descent shim at whatever depth
								// the method is declared (IsValueEmbedBoxRecv), so the call binds on the box itself, as the
								// all-value arm below and the hand-owned arm above do: `e.ClientWithListAndApply.List(…)`.
								if foreignUnexportedTail {
									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", hopExpr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}

								owner := ptr.Elem()

								for _, hop := range tailFields {
									ownerTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(owner, false))
									hopExpr = fmt.Sprintf("%s.of(%s.%s%s)", hopExpr, v.boxAccessorType(ownerTypeName, "", owner),
										AddressPrefix, removeLeadingSanitizationMarker(embedHopName(hop, owner)))
									owner = hop.Type()
								}

								return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", hopExpr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
							}
						}
					} else {
						// Resolve the FULL promotion chain: every hop (all Index entries but the
						// method's) must be an embedded VALUE struct field. A chain broken by a
						// pointer embed or a non-struct hop falls through unchanged.
						hopFields := []*types.Var{embedField}
						hopStruct, hopOK := embedField.Type().Underlying().(*types.Struct)
						allValueChain := true

						for _, idx := range sel.Index()[1 : len(sel.Index())-1] {
							if !hopOK {
								allValueChain = false
								break
							}

							hop := hopStruct.Field(idx)

							if !hop.Embedded() {
								allValueChain = false
								break
							}

							if _, isPtr := hop.Type().Underlying().(*types.Pointer); isPtr {
								allValueChain = false
								break
							}

							hopFields = append(hopFields, hop)
							hopStruct, hopOK = hop.Type().Underlying().(*types.Struct)
						}

						if allValueChain {
							// Whether some hop is an UNEXPORTED embed of a FOREIGN package: its accessor is
							// `internal` to that package's assembly, so no spelled hop path can pass it, and the
							// call goes to the outer value instead (see the arm below this one, board pp).
							foreignUnexportedHop := false

							for _, hop := range hopFields {
								if !hop.Exported() && hop.Pkg() != nil && hop.Pkg() != v.pkg {
									foreignUnexportedHop = true
									break
								}
							}

							// When the base is the current method's OWN receiver and that method is NOT
							// direct-ж, the receiver renders as `this ref T` with NO box — the descent's
							// `Ꮡrecv.of(…)` references a nonexistent `Ꮡrecv` (CS0103; runtime mgcscavenge
							// `sc.setEmpty()` inside `(*scavChunkData).alloc/free`). No box is needed
							// either: the embedded field(s) of a `ref` receiver are addressable, so the
							// promoted method's `[GoRecv] ref` overload binds on the explicit field call
							// `recv.embedField(…).method(…)`. (A direct-ж TARGET on the bare receiver would
							// have promoted the enclosing method via the capture-mode fixpoint, so this
							// arm's target always has the `ref` overload.) The receiver match is by
							// OBJECT identity (identResolvesToReceiver), so an inner binding that
							// shadows the receiver name keeps the descent path; the rendered==raw
							// check stays as the fallback defense for an unresolvable ident.
							if recvIdent, isIdent := selectorExpr.X.(*ast.Ident); isIdent {
								if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(recvIdent, recvName) &&
									v.getIdentName(recvIdent) == recvIdent.Name && !isDirectBoxReceiverMethod(v.currentFuncDecl, v.info) {
									// Through a FOREIGN UNEXPORTED hop the spelled path names that hop's internal
									// accessor (`w.Link.baseLink…Add(s)`, CS0122; review SHOULD 1, 7dc112e959): call the
									// promoted method on the `ref` receiver itself, which binds the outer type's
									// generated `ref` forwarder, as the arm below does for any other base.
									if foreignUnexportedHop {
										return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil),
											v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
									}

									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s",
										v.promotedHopChain(v.convExpr(selectorExpr.X, nil), v.info.TypeOf(selectorExpr.X), hopFields),
										v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}
							}

							// An ARRAY ELEMENT of a variable that has no box (`var arr [2]mid; arr[1].inc()`, a value parameter, a
							// value receiver's field `h.mids[0]`): the &-machinery spells the element's address through the root's
							// box (`Ꮡarr.at<mid>(1)`), which was never declared (CS0103). An array element is a C# ref, and every
							// hop accessor is an `[UnscopedRef] ref` property, so the member chain binds the promoted method's
							// `[GoRecv] ref` overload in place, as the copy-box fallback below does. A boxed root keeps its path.
							if !foreignUnexportedHop && !v.selectorTargetIsDirectBoxMethod(selectorExpr) && v.unboxedArrayElementReceiver(selectorExpr.X) {
								return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s",
									v.promotedHopChain(v.convExpr(selectorExpr.X, nil), v.info.TypeOf(selectorExpr.X), hopFields),
									v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
							}

							// First hop through the &-machinery (box-vs-param distinction), then one
							// `.of(<Owner>.Ꮡ<field>)` view per additional hop — the ж<T> field view
							// composes, landing on the ж<> box of the method's receiver type.
							embedSel := &ast.SelectorExpr{X: selectorExpr.X, Sel: &ast.Ident{Name: embedField.Name()}}
							outerHopNode := v.addressPointerHopNode
							v.addressPointerHopNode = nil
							fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: embedSel}, DefaultUnaryExprContext())
							embedTookHop := v.addressPointerHopNode == embedSel
							v.addressPointerHopNode = outerHopNode

							// The plain member chain is right for a copy box (receiverAddressIsCopyBox), and in a CALL for
							// the embed's own address taken through a pointer its base crosses: before that arm it was a copy
							// box like any other, and the chain writes through the pointer just as well, keeping the emission
							// it always had (the address-chain hunt's A1). Only the embed's own address counts, not a hop
							// rendered inside it (an index or argument, `arr[pick(&m["a"].f.S)].Inc()`). A method VALUE, a
							// defer or go callee keeps the hop box: the chain there is a method group over a value.
							callContext := context.isCallExpr && selectorExpr != v.deferGoCallSelector
							copyOrHop := func(addr string) bool {
								return receiverAddressIsCopyBox(addr, callContext) || (embedTookHop && callContext)
							}

							// A promoted box-receiver method reached through an UNEXPORTED embed of a
							// FOREIGN package cannot descend via `<box>.of(T.Ꮡ<embed>)`: the `Ꮡ<embed>` box
							// accessor is `internal` (matching the embed's unexportedness), invisible
							// cross-assembly (CS0117 — crypto/internal/cryptotest reaching testing.T.common's
							// promoted Errorf/Helper/Logf). Call the method DIRECTLY on the receiver box —
							// go2cs-gen emits a public `M(this ж<T>)` descent shim for exactly this case
							// (IsValueEmbedBoxRecv). Reuse the first-hop box the &-machinery just computed,
							// dropping the inaccessible trailing `.of(…)` view; the box is the text before the
							// last `.of(`.
							//
							// ANY hop of the chain, at any depth: since TS readiness C29 the generator gives
							// the outer type that shim (and the `ref` forwarder) at whatever depth the method is
							// declared, by the same rule one level down. This arm was single-hop until
							// 2026-11-20 ("a deeper foreign value chain has no shim", true before C29), and a
							// deeper chain fell through to the `.of(…)` descent, whose unexported hop accessor
							// is CS0117/CS0122 from the other assembly: goldmark v1.7.13's
							// `l.of(ast.Link.ᏑbaseLink).of(ast.baseLink.ᏑBaseInline)…AppendChild(…)` (board
							// pp; guarded by PromotedUnexportedEmbedChain). An EXPORTED hop before the
							// unexported one (`Image{Inline{inner{BaseNode}}}`) has the same answer.
							if foreignUnexportedHop {
								// A VALUE base (`v`, `s[0]`, `a[0]`, `h.link`): Go calls a pointer method only on an
								// ADDRESSABLE value, whose rendering is a C# variable or ref (a local, a slice or array
								// element, a field), so the method is called on the value itself and binds the outer
								// type's generated `ref` forwarder, writing in place. The &-machinery's box is not used
								// for it: for a local nothing else boxes it is a COPY (`Ꮡ(v)`, writes dropped), and for
								// an array element it names the array's box (`Ꮡa.at<T>(0)`), which a local array the
								// source never takes the address of does not have (CS0103; PromotedUnexportedEmbedChain's
								// a[0] arm, run 44748721390). A direct-ж target has no `ref` forwarder and keeps the box.
								if _, xIsPtr := v.info.TypeOf(selectorExpr.X).Underlying().(*types.Pointer); !xIsPtr && !v.selectorTargetIsDirectBoxMethod(selectorExpr) {
									value := v.convExpr(selectorExpr.X, nil)

									// A field of a pointer to an UNNAMED struct is no ref: `(~o).F` reads a copy (CS1510).
									// The field's own box binds the outer type's box forwarder: `o.of(main_o.ᏑF).Close()`.
									if strings.HasPrefix(value, "("+PointerDerefOp) && v.fieldThroughUnnamedStructPointer(selectorExpr.X) {
										value = v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
									}

									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", value, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}

								if ofIndex := strings.LastIndex(fieldAddr, ".of("); ofIndex != -1 && strings.HasSuffix(fieldAddr, ")") {
									box := fieldAddr[:ofIndex]

									// A COPY box (`Ꮡ(v)`, an addressable value with no box of its own) would take
									// the promoted pointer method's writes into the copy and drop them. The value
									// itself is the receiver: the generated `ref` forwarder binds it in place. A
									// direct-ж target has no `ref` forwarder and keeps the box. The copy box is
									// recognized by its SPELLING, `Ꮡ(<expr>)`, which convUnaryExprCore's last-resort
									// address arms produce; a change there must keep this test in step.
									if copyOrHop(box) && !v.selectorTargetIsDirectBoxMethod(selectorExpr) {
										box = v.convExpr(selectorExpr.X, nil)
									}

									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", box, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}

								// A POINTER receiver EXPRESSION that renders as the raw box — a
								// type-assert/call chain, `pkg.Scope().Lookup(name)._<ж<types.TypeName>>()
								// .Type()` (go/internal/gcimporter iimport.go) — has no `.of(…)` view to
								// strip: the &-machinery boxed a COPY (`Ꮡ(x.@object)`), whose spelled
								// embed hop is `internal` cross-assembly (CS1061). The box itself IS the
								// receiver — call the promoted member straight on it; the generated
								// forwarder pair on the enclosing struct includes a public
								// `M(this ж<T>)` overload that derefs and descends in its own assembly.
								// A pointer IDENT (raw-box local or deref-aliased param) renders its
								// address as `<box>.of(…)` and stays with the strip above.
								if _, xIsPtr := v.info.TypeOf(selectorExpr.X).Underlying().(*types.Pointer); xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X) {
									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}

								// An addressable VALUE with no box (`var v ast.Link; v.AppendChild(…)`): the
								// &-machinery's copy box `Ꮡ(…)` would send the member chain below through the
								// unexported hop's accessor (CS0122). The value itself is the receiver: the
								// generated `ref` forwarder on its type binds it in place, as the box shim does
								// for a pointer. A direct-ж target has no `ref` forwarder and keeps the path below.
								if copyOrHop(fieldAddr) && !v.selectorTargetIsDirectBoxMethod(selectorExpr) {
									return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, nil), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
								}
							}

							// The &-machinery's LAST-RESORT arm renders `Ꮡ(<value>)` — a box over a
							// COPY, because a C# struct VALUE has no address to alias. Descending that
							// box reaches the copy, so every write a promoted POINTER-RECEIVER method
							// makes is discarded. It went unnoticed while an embed was held in a shared
							// ж<T> box, which made the copy's embed the SOURCE's embed and repaired the
							// write by accident; with the embed an inline field (its correct Go shape)
							// the loss is real, and it surfaced as three behavioral tests going quiet —
							// `PromotedEmbedZeroValueField`'s count stuck at 0, `LocalShadowsEmbedHopType`
							// summing into nothing, `CrossPkgUser`'s two-level `rg.Calibrate(3)`.
							//
							// No box is needed here for the same reason the receiver arm above needs
							// none: every hop accessor is an `[UnscopedRef] ref` property, so the plain
							// member chain `<base>.<hop>….<method>` is a genuine ref into the base's own
							// storage and binds the promoted method's `[GoRecv] ref` overload with
							// faithful write-through. Gated to a copy box (a real box descends
							// correctly and keeps its path byte for byte) and to a target that HAS the
							// ref overload — a direct-ж method takes `ж<T>` and would not bind (CS1929),
							// and for it the copy box remains the only available spelling.
							if copyOrHop(fieldAddr) && !v.selectorTargetIsDirectBoxMethod(selectorExpr) {
								return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s",
									v.promotedHopChain(v.convExpr(selectorExpr.X, nil), v.info.TypeOf(selectorExpr.X), hopFields),
									v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
							}

							// One view, not one per level (TS perf item 1b): the outer type's accessor for the promoted embed that
							// declares the method reaches its storage in one step, so the call binds on `x.of(A.ᏑD).M()`, not on
							// `x.of(A.ᏑB).of(B.ᏑC).of(C.ᏑD).M()`. See promotedOneHopView.
							if oneHop, ok := v.promotedOneHopView(selectorExpr, fieldAddr, hopFields); ok {
								return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", oneHop, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
							}

							for k := 1; k < len(hopFields); k++ {
								ownerTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(hopFields[k-1].Type(), false))
								fieldAddr = fmt.Sprintf("%s.of(%s.%s%s)", fieldAddr, v.boxAccessorType(ownerTypeName, "", hopFields[k-1].Type()),
									AddressPrefix, removeLeadingSanitizationMarker(embedHopName(hopFields[k], hopFields[k-1].Type())))
							}

							return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
						}
					}
				}
			}
		}
	}

	// A capture-mode method called on a value field of the current direct-ж receiver —
	// `b.u.Load()` where the struct embeds an atomic-like type as a value field `u`. The callee's
	// ж overload needs a `ж<FieldType>` aliasing the real field; emit it as `(&b.u).Load()`, which
	// the `&recv.field` machinery in convUnaryExpr renders as `Ꮡb.of(Bool.Ꮡu)`. The enclosing
	// method was marked direct-ж (so `Ꮡb` is in scope) by bodyCallsCaptureModeMethodOnReceiverField.
	// I3 — the CONSUMER half of the cross-package lowering contract (refVerdictPublication.go).
	// A method an IMPORTED package published a `ref` primary for, called on a value FIELD of a base
	// the caller ALREADY holds as a ref, binds the plain member chain instead of minting a
	// field-address box for the receiver: `fd.l.Lock()`, not `Ꮡfd.of(FD.Ꮡl).Lock()`.
	//
	// This is the same mechanism the promoted-embed arm above already uses, and for the same reason:
	// every hop accessor is an `[UnscopedRef] ref` property, so the member chain is a genuine ref
	// into the base's own storage and binds the `[GoRecv] ref` overload with faithful write-through.
	// What the published record adds is the EXISTENCE PROOF that the overload is there to bind —
	// without it the box must stay, because an unpublished primary may simply not exist in the other
	// assembly and the call would be CS1929.
	//
	// Only a base that renders as a ref LVALUE qualifies: the current method's deref-aliased receiver, or
	// a deref-aliased pointer parameter, and for sync/atomic every base of atomicFieldInPlace. Anything else
	// falls through to the box arms below unchanged.
	if context.isCallExpr && v.calleePublishesRefPrimary(selectorExpr) {
		field, inPlace := "", false

		if v.calleeIsSyncAtomic(selectorExpr) {
			field, inPlace = v.atomicFieldInPlace(selectorExpr.X)
		} else if v.fieldOfRefAlias(selectorExpr.X) {
			field, inPlace = v.convExpr(selectorExpr.X, nil), true
		}

		if inPlace {
			return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", field, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
		}
	}

	if context.isCallExpr && v.isCaptureModeMethod(selectorExpr) && v.exprIsCaptureModeFieldBase(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// Route a capture-mode method called on a heap-boxed value receiver through the ж
	// (pointer) overload, which sets up the receiver box the method needs for
	// `&recv.field` — e.g. `var i atomic.Int32; i.Store(10)` → `Ꮡi.Store(10)`. The
	// receiver may be a heap-boxed value var (escape analysis), the current method's own direct-ж
	// receiver (its box `Ꮡrecv` is the parameter) — e.g. `func (r *Ring) Next() { return r.init() }`
	// — or a deref'd pointer parameter (its box `Ꮡp` is the parameter), e.g.
	// `func (r *Ring) Link(s *Ring) { s.Prev() }`. In each case route through the box.
	// A receiver whose GO TYPE is already a POINTER and whose RENDERING yields the box directly
	// (`itabTable.find(…)` where `var itabTable *itabTableType` is an addressed global: the
	// PROPERTY value is the ж<itabTableType> receiver) must not route through `Ꮡ` — that passes
	// the global's SLOT box (ж<ж<itabTableType>>), one layer too high (CS1929, runtime iface.go).
	// A DEREF-ALIASED pointer param/receiver is the opposite: its rendering is the value alias
	// (`ref var s = ref Ꮡs.Value`), so it still needs the box route.
	_, receiverIsPointerValue := types.Unalias(v.info.TypeOf(selectorExpr.X)).(*types.Pointer)
	receiverYieldsBox := receiverIsPointerValue && !v.exprIsDerefAliasedPointer(selectorExpr.X)

	if context.isCallExpr && !receiverYieldsBox && v.isCaptureModeMethod(selectorExpr) && !v.exprIsAlreadyBoxedPointerFieldOrElement(selectorExpr.X) && (v.isHeapBoxedExpr(selectorExpr.X) || v.exprIsCurrentDirectBoxReceiver(selectorExpr.X) || v.exprIsDerefdPointerParam(selectorExpr.X) || v.exprIsPointerLocalField(selectorExpr.X)) {
		// When the receiver base is itself a FIELD selector or an INDEX into a heap-boxed value —
		// e.g. a boxed global's atomic field `ctrl.total.Add()`, or `trace.stackTab[i].dump()` where
		// `trace` is an address-taken global — the box address must go through the &-machinery, which
		// emits `Ꮡctrl.of(controller.Ꮡtotal)` / `Ꮡtrace.of(…ᏑstackTab).at<T>(i)`. Naively prefixing
		// `Ꮡ` to `ctrl.total` / `trace.stackTab[i]` would instead bind to the box variable `Ꮡctrl` /
		// `Ꮡtrace` (whose value type has no such member) → CS1061.
		// Parentheses around the base do not change the storage it names (see unparenAddressChain).
		switch v.unparenAddressChain(selectorExpr.X).(type) {
		case *ast.SelectorExpr, *ast.IndexExpr:
			fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
			return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
		}

		// The receiver box is `Ꮡ`+the DECLARING-scope box-base name — which differs between a
		// deref-aliased pointer param and an escaping value LOCAL. A deref-aliased pointer is declared
		// `ref var <shadow-name> = ref Ꮡ<raw>.Value` (its box keeps the RAW name; visitFuncDecl / heap
		// decls never shadow-rename the `Ꮡ` companion), so for a collision-renamed param `p`→`Δp` the
		// box is `Ꮡp`. A heap-boxed value LOCAL is the OPPOSITE — it is declared `ref var <shadow-name>
		// = ref heap(new T(), out var Ꮡ<shadow-name>)`, so a shadow-renamed `b`→`bΔ1` keeps its box
		// under the RENDERED name `ᏑbΔ1` (crypto/x509 marshalCertificate's inner `var b
		// cryptobyte.Builder`, renamed to dodge the outer method's own `b`). Using the raw name for the
		// local emitted `Ꮡb`, colliding with the outer `b`'s box declared later (CS0841/CS0103).
		// boxBaseName resolves the correct box base for each — but it must read the var's DECLARING
		// name, not the current lambda's capture remap: a heap-boxed local captured by a closure keeps
		// its box under the declaring name (`Ꮡonce`, the box is captured directly), NOT the value-
		// snapshot capture name `onceʗ1` (there is no `Ꮡonceʗ1` box — CS0103, sync OnceFunc). Disable
		// conversionInLambda across the boxBaseName call so getIdentName falls to the shadowing name
		// (`bΔ1`) or raw name (`once`), never the capture form.
		var recvBox string

		if ident, ok := selectorExpr.X.(*ast.Ident); ok {
			recvBox = v.identBoxExpr(ident)
		} else {
			recvBox = AddressPrefix + v.convExpr(selectorExpr.X, nil)
		}

		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", recvBox, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A (non-capture) pointer-receiver method called on a FIELD of a pointer LOCAL — `c.gp.set(v)`
	// where `c` is a `*coro` local and `set` has a pointer receiver. The `[GoRecv]` method needs an
	// addressable receiver, but the value `~` deref of the field is an rvalue (CS1510 on the
	// generated `ref`). Take the field's box address via the &-machinery so the call binds the `ж`
	// overload: `c.of(coro.Ꮡgp).set(v)`.
	if context.isCallExpr && v.isPointerReceiverMethodCall(selectorExpr) && v.exprIsPointerLocalField(selectorExpr.X) && !v.exprIsAlreadyBoxedPointerFieldOrElement(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A ж-only (pointer-receiver) method called on a value field rooted at a package value global —
	// `prof.signalLock.Store(…)`, `trace.seqlock.Load()`, `Δscavenge.gcPercentGoal.Store(…)` (the
	// atomic-field-of-a-global pattern). The field's value `~`/`.` access is not a box, so the
	// ж overload cannot bind (CS1929). Route the receiver through the &-machinery, which renders the
	// real field box `Ꮡglobal.of(T.Ꮡfield)`; the global is heap-boxed by collectAddressedGlobals'
	// matching pointer-receiver-method-on-global-field handling.
	if context.isCallExpr && v.isPointerReceiverMethodCall(selectorExpr) && v.exprFieldRootsAtAddressedGlobal(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A ж-only (pointer-receiver) method called on a VALUE field reached through a POINTER
	// expression — `(~(~gp).m).mLockProfile.waitTime.Add(…)`, `sgp.g.selectDone.CompareAndSwap(…)`
	// — where the base (`gp.m`, `sgp.g`) is a pointer field/chain and the field is a value (atomic)
	// field. The `~`/`.` value access is an rvalue, so the [GoRecv] ref / ж overload cannot bind
	// (CS1510 / CS1929). Route the receiver through the &-machinery, which field-refs the REAL
	// storage as `gp.m.of(mType.ᏑmLockProfile).of(…ᏑwaitTime)` — never a `Ꮡ(value)` copy, which
	// would silently lose the atomic write. (A pointer-LOCAL field is handled by the
	// exprIsPointerLocalField branch above; this covers a pointer field/chain or pointer param.)
	if context.isCallExpr && v.isPointerReceiverMethodCall(selectorExpr) && v.exprIsValueFieldOfPointer(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A ж-only / pointer-receiver method called on a VALUE field rooted at a pointer-to-struct RVALUE —
	// `(~getg()).schedlink.set(…)`, `(~batch[i]).schedlink.set(…)`, `(~Δp.chunkOf(ci)).scavenged.setRange(…)`,
	// `(~getg().m.p.ptr()).wbBuf.get2()` — where the base is a pointer-returning CALL or a pointer ELEMENT
	// index (an rvalue, not an addressable ident/field). The `~`-deref field access is an rvalue, so the
	// [GoRecv] ref overload cannot bind (CS1510). The root call/index value IS a `ж<T>` box, so route the
	// receiver through the &-machinery, which renders the real field storage `root.of(T.Ꮡfield)` — never a
	// `Ꮡ(value)` copy (which would silently lose the write). The complement of the param/receiver/field
	// roots handled above (exprIsValueFieldOfPointerRvalue is disjoint from those predicates).
	if context.isCallExpr && v.isPointerReceiverMethodCall(selectorExpr) && v.exprIsValueFieldOfPointerRvalue(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A DIRECT-ж (box-receiver) method called on a VALUE field-chain rooted at a deref-aliased pointer
	// PARAMETER/RECEIVER — `Δp.scav.index.find()`, `mp.trace.seqlock.Load()`, `h.userArena.readyList.remove(s)`.
	// The value field-chain is not a box, so the ж overload cannot bind (CS1929). The param/receiver root
	// has a box (`Ꮡp`/`Ꮡrecv`), so route the receiver through the &-machinery, which renders the real
	// nested storage `Ꮡp.of(T.Ꮡf1).of(…Ꮡf2)` — never a `Ꮡ(value)` copy (which would silently lose an
	// atomic write). GATED to direct-ж: a `[GoRecv] ref` method binds directly on the addressable value
	// field-chain (the deref-alias root is a `ref`), so it is left untouched — rerouting it would churn
	// working output (this is why exprIsValueFieldOfDerefdPointerRoot is the param/receiver complement of
	// exprIsValueFieldOfPointer, which serves the broader isPointerReceiverMethodCall branch above).
	if context.isCallExpr && v.selectorCallsDirectBoxMethod(selectorExpr) && v.exprIsValueFieldOfDerefdPointerRoot(selectorExpr.X) && !v.exprIsAlreadyBoxedPointerFieldOrElement(selectorExpr.X) {
		fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A ж-only / pointer-receiver method called on a VALUE element of an addressable array/slice —
	// `bh.Value[i].Load()` (an array of atomic `UnsafePointer`). The element value is not a box, so the
	// `[GoRecv] ref` / `ж` overload cannot bind (CS1510 / CS1929). Route the receiver through the
	// element's box via the &-machinery, which renders the real element address (`Ꮡ(slice, i)` /
	// `…at<T>(i)`) — never a `Ꮡ(value)` copy, which would lose an atomic write.
	if context.isCallExpr && v.selectorCallsDirectBoxMethod(selectorExpr) && v.exprIsIndexedValueElement(selectorExpr.X) && !v.exprIsAlreadyBoxedPointerFieldOrElement(selectorExpr.X) {
		elemAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
		return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", elemAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
	}

	// A DIRECT-ж (box-receiver) method called on a remaining VALUE field-chain — a field of a
	// plain VALUE param (`ip.addr.halves()`, netip's uint128: Go auto-addresses &ip.addr,
	// CS1929 ×2). The pointer-rooted chains took the arms above; this one routes the value
	// chain through the &-machinery, which boxes a COPY for an unaddressable value-param
	// field — faithful here, because the enclosing receiver is itself a copy (Go value-param
	// semantics: writes through the halves would only ever reach the local copy in Go too).
	if context.isCallExpr && v.selectorCallsDirectBoxMethod(selectorExpr) && !v.exprIsAlreadyBoxedPointerFieldOrElement(selectorExpr.X) {
		if _, isFieldChain := selectorExpr.X.(*ast.SelectorExpr); isFieldChain {
			if exprType := v.getType(selectorExpr.X, false); exprType != nil {
				if _, isPtr := exprType.Underlying().(*types.Pointer); !isPtr {
					fieldAddr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
					return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", fieldAddr, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
				}
			}
		}
	}

	// A generic function referenced as a VALUE — a method-group argument like `slices.SortFunc(all,
	// slices.Compare)` — must spell its type arguments explicitly: C# cannot infer a generic method
	// group's type parameters when converting it to a delegate (CS0411). go/types recorded the inferred
	// instantiation in info.Instances keyed by the selector's Sel. The call-CALLEE path (isCallExpr) is
	// excluded — convCallExpr's own type-arg mechanism (the 66be4f914 site) handles a generic call.
	if !context.isCallExpr && !context.suppressGenericTypeArgs {
		if _, isFunc := v.info.Uses[selectorExpr.Sel].(*types.Func); isFunc {
			// A type argument taking the non-self constraint proxy renders the value as a lambda making the proxied call
			// (nonSelfConstraintProxyFuncValue.go).
			if _, _, _, proxied := v.constrainedFuncValue(selectorExpr.Sel); proxied {
				callee := v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", v.convExpr(selectorExpr.X, xContexts), v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))

				if wrapper, ok := v.constrainedFuncValueWrapper(selectorExpr, selectorExpr.Sel, callee); ok {
					return wrapper
				}
			}

			if inst, ok := v.info.Instances[selectorExpr.Sel]; ok && inst.TypeArgs != nil && inst.TypeArgs.Len() > 0 {
				// Erased (pointer-core) callee positions leave the emitted list (see
				// renderedTypeArgs); a list that erases to empty falls through to the bare form.
				if typeArgs := v.renderedTypeArgs(selectorExpr.Sel, inst.TypeArgs); len(typeArgs) > 0 {
					return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s<%s>", v.convExpr(selectorExpr.X, xContexts),
						v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr)), strings.Join(typeArgs, ", ")))
				}
			}
		}
	}

	receiver := v.convExpr(selectorExpr.X, xContexts)

	if context.isCallExpr {
		receiver = v.capturedPointerReceiver(selectorExpr, receiver)
	}

	return v.aliasResolvedSelector(selectorExpr, fmt.Sprintf("%s.%s", receiver, v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))))
}

// capturedPointerReceiver returns the receiver of a call of a pointer method on a pointer parameter, or on the current
// method's own receiver, that a func literal reads through its box: the box itself, not the value it points at. Go does
// not dereference a pointer to call a pointer method on it, so `t.row(next())` with a nil `t` runs next, then the
// method, which panics only where it reads through `t`. `Ꮡt.Value.row(next())` panicked before either ran. The overload
// that takes the box defers the nil check as the alias in the function's own body does (NilDeferringDerefAccessor).
// A promoted method keeps `.Value`: its receiver is a field, whose address Go takes through the pointer.
func (v *Visitor) capturedPointerReceiver(selectorExpr *ast.SelectorExpr, rendered string) string {
	ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident)

	if !isIdent || !v.exprIsDerefAliasedPointer(ident) || !v.isPointerReceiverMethodCall(selectorExpr) || len(v.info.Selections[selectorExpr].Index()) != 1 {
		return rendered
	}

	if box := AddressPrefix + v.boxBaseName(ident); strings.Trim(rendered, "()") == box+".Value" {
		return box
	}

	return rendered
}

func (v *Visitor) getSelIdentContext(selectorExpr *ast.SelectorExpr) IdentContext {
	context := DefaultIdentContext()
	context.isMethod = true

	// Flag a field selector whose name collides with its enclosing struct's type name so the
	// access is renamed to match the renamed field declaration (CS0542).
	if sel, ok := v.info.Selections[selectorExpr]; ok && sel.Kind() == types.FieldVal {
		context.isField = true
		context.fieldCollidesWithType = v.fieldCollidesWithType(selectorExpr.Sel, selectorExpr.X)
	}

	return context
}

// hoistReceiverEvaluation renders a method value's receiver EXACTLY ONCE, into a statement-level
// temp, and returns the name the wrapper lambda should bind instead of the expression.
//
// Go's rule (spec, Method values): the receiver expression is evaluated and SAVED when the method
// value is created. Every wrapper-lambda emission in this file defers it to each invocation
// instead, which is wrong in two independent ways that were measured separately:
//
//   - a receiver expression that CALLS something re-executes it per invocation -- a side-effect
//     defect, not a timing nicety, and it is KIND-INDEPENDENT (measured on both a value receiver,
//     `makeFrame().label`, and a pointer receiver, `makePtr().bump`: Go counts 1, C# counted 2);
//   - a receiver expression that READS through a reference-semantics base -- a pointer, a map --
//     re-reads live state, because the capture machinery's root-ident snapshot copies the
//     REFERENCE and keeps aliasing the same object (`p15.f.label`, `m13["k"].label`).
//
// The temp is kind-correct BY CONSTRUCTION rather than by a per-kind rule: `rendered` is whatever
// the arm above already produced, which is exactly what Go saves -- a value COPY for a value
// receiver, the bound ADDRESS (`Ꮡ…`) for a pointer receiver, the interface VALUE for an interface
// receiver. Deriving the temp's content from the KIND here instead would invite the shape-first
// error of snapshotting a value and binding ITS address, which silently redirects every write
// through the method value into the copy.
//
// A bare LOCAL ident receiver is returned untouched, and that is not an exception to the once-rule:
// a local read has no side effect and nothing to alias, and the ident paths have already produced a
// once-evaluated temp of their own (the capture machinery's snapshot, or the box-ref arm above).
// Hoisting it again would emit a second copy of a single evaluation, not a second evaluation. A
// PACKAGE-LEVEL var is never a capture, so no snapshot exists for it: left bare, `peek := g.peek`
// emitted `() => g.peek()` and `fp := gp.inc` (gp a pointer var) `() => gp.inc()`, each reading the
// static field at CALL time, so a write to g, or repointing gp, after the method value was taken
// reached the call (Go 0 and 1, the conversion 7 and 0). It takes the temp like any other receiver.
//
// Where there is no statement-level sink, the previous rendering stands and the site is left as it
// was -- never apply a rename you cannot also declare.
func (v *Visitor) hoistReceiverEvaluation(selectorExpr *ast.SelectorExpr, rendered string) string {
	if rendered == "" || !v.receiverCopySinkExists() || v.lambdaCapture == nil {
		return rendered
	}

	// A constant or a literal of constants is the same at every call (receiverIsSameAtEveryCall): `fk := N(5).Get`.
	if v.receiverIsSameAtEveryCall(selectorExpr.X) {
		return rendered
	}

	// A POINTER-typed receiver expression under a VALUE receiver is Go's implicit deref: `h.p.label`
	// with `p *frame` and a value-receiver `label` IS `(*h.p).label`, so what Go saves is the
	// POINTEE'S COPY, not the pointer. Hoisting the expression as the enclosing context renders it
	// — the box — binds a `ж<T>` where the emitted extension wants a `T`, which does not compile
	// (**CS1929**), and would be semantically wrong even where it did: the deref would then happen at
	// CALL time and observe later writes to the pointee, and a repointed pointer would be followed.
	//
	// So the temp holds the DEREF, which is what makes this shape a hoist rather than a decline: the
	// pointee copy IS the once-evaluated receiver, and `operator ~` returns `T` by value, so the
	// copy semantics of a value receiver come from the deref itself rather than from a rule about
	// it. This checks BEFORE the bare-ident early return below, because there the ident's own
	// once-evaluated rendering is the BOX — a different value from the pointee, so hoisting it is
	// not the second copy of one evaluation that return exists to prevent.
	//
	// Two narrowings, each matching a rule the CALL path already proved (the `(~z).make(n)` arm):
	// a receiver expression that is already deref-ALIASED (a pointer parameter, or the enclosing
	// method's pointer receiver) renders as the VALUE, so a second `~` would deref a non-pointer
	// (CS0023); and a PROMOTED method (selection index depth > 1) reaches its receiver through the
	// `.of(…)` hop machinery, so it keeps its existing emission rather than being handed a deref
	// this helper cannot place — do not hoist what you cannot render correctly.
	if v.receiverExprIsAutoDerefdPointee(selectorExpr) {
		if sel := v.info.Selections[selectorExpr]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
			if tempName := v.hoistReceiverTemp(selectorExpr.X, !v.exprIsDerefAliasedPointer(selectorExpr.X), selectorExpr); tempName != "" {
				return tempName
			}
		}

		return rendered
	}

	// A basic-typed local that does not escape is not one of those: the capture analysis leaves it to C#'s own capture
	// (shouldCapture), so the wrapper would read the variable when called. `n := N(1); f := n.Get; n = 2` printed 2.
	// A box-ref local is not either, but the box-ref arm above has already copied it. A LOCAL whose value Go copies by
	// a clone (an array, or a struct holding one) takes the temp whatever its capture: the capture's snapshot is a C#
	// struct copy that shares the arrays, so a later write to the local reached the call (methodValueReceiverCopy).
	// A parameter, receiver or named result the function re-points is read by the wrapper when called as well
	// (liveReceiverRootChanges): `f := p.Get; p = other` called Get on other. It takes the temp.
	if ident, isIdent := selectorExpr.X.(*ast.Ident); isIdent && v.methodValueReceiverCopyType(selectorExpr) == nil && !v.liveReceiverRootChanges(ident) {
		if varObj, ok := v.info.ObjectOf(ident).(*types.Var); !ok || !v.identReadLiveInLambda(ident) || v.isLambdaBoxRefVar(varObj) {
			return rendered
		}
	}

	// A re-pointed POINTER variable that renders as its pointee (a pointer parameter's deref alias) is bound by its box,
	// as Go binds the pointer: the pointee's copy would take the method's writes.
	if ident, isIdent := selectorExpr.X.(*ast.Ident); isIdent && v.exprIsDerefAliasedPointer(ident) && v.liveReceiverRootChanges(ident) {
		v.lambdaCapture.detectingCaptures = false
		tempName := v.getCapturedVarName(receiverTempPrefix)
		v.declareReceiverCopy(tempName, v.pointerIdentBox(ident), nil)

		return tempName
	}

	if tempName := v.hoistReceiverTemp(selectorExpr.X, false, selectorExpr); tempName != "" {
		return tempName
	}

	return rendered
}

// pointerIdentBox renders a pointer variable as its box (`Ꮡp`), not as the deref alias a pointer parameter reads as.
func (v *Visitor) pointerIdentBox(ident *ast.Ident) string {
	ptrContext := DefaultIdentContext()
	ptrContext.isPointer = true

	return v.convIdent(ident, ptrContext)
}

// receiverExprIsAutoDerefdPointee reports whether a method value's receiver EXPRESSION is
// POINTER-typed while the method's declared receiver is a VALUE — Go's implicit dereference,
// `h.p.label` ≡ `(*h.p).label`. The pointer is NOT what the method value saves; the pointee's copy
// is. Interface receivers are excluded: they are a genuine C# instance method over the interface
// value and never take this path.
func (v *Visitor) receiverExprIsAutoDerefdPointee(selectorExpr *ast.SelectorExpr) bool {
	recvType := v.getType(selectorExpr.X, false)

	if recvType == nil {
		return false
	}

	if _, exprIsPointer := recvType.Underlying().(*types.Pointer); !exprIsPointer {
		return false
	}

	funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	if !ok {
		return false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Recv() == nil || types.IsInterface(sig.Recv().Type()) {
		return false
	}

	_, recvIsPointer := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	return !recvIsPointer
}

// hoistReceiverTemp evaluates a method value's receiver expression into a statement-level temp and
// returns the temp's name, or "" when it cannot be declared. `deref` renders the temp's initializer
// as the pointee (`~expr`) rather than the expression itself, which is what an auto-deref'd
// pointer receiver expression saves.
//
// The initializer is RE-RENDERED outside lambda context rather than reusing the caller's string,
// and that is load-bearing, not tidiness. The caller's rendering is produced in-lambda, so a
// captured base reads as the capture machinery's snapshot name (`h6ʗ1.f`) — and that snapshot is
// declared into this SAME hoist buffer, AFTER this temp, because the capture declarations are
// generated later in the emission order. Hoisting the in-lambda string therefore emits
// `var recvʗ1 = h6ʗ1.f;` above `var h6ʗ1 = h6;` — use-before-declaration, CS0841, on every
// captured base. Rendering the ORIGINAL expression in the enclosing context yields `h6.f`, which is
// in scope at the statement position where this declaration lands. Same discipline the ident arms
// already use, and for the same reason.
func (v *Visitor) hoistReceiverTemp(recvExpr ast.Expr, deref bool, selectorExpr *ast.SelectorExpr) string {
	if !v.receiverCopySinkExists() {
		return ""
	}

	if v.packageReceiverCopySink() {
		initExpr := v.convExpr(recvExpr, nil)
		recvType := v.getExprType(recvExpr)

		if initExpr == "" || recvType == nil {
			return ""
		}

		if deref {
			initExpr = derefReceiver(recvExpr, initExpr)

			if ptr, ok := types.Unalias(recvType).Underlying().(*types.Pointer); ok {
				recvType = ptr.Elem()
			}
		}

		// Go's copy of a value receiver that holds an array is a clone (methodValueReceiverCopy): `var pf = gs[0].Val`.
		if selectorExpr != nil {
			initExpr = v.methodValueReceiverCopy(selectorExpr, initExpr)
		}

		return v.declarePackageReceiverCopy(recvType, initExpr)
	}

	var tempName, initExpr string

	switch {
	case v.lambdaCapture != nil:
		// Shares getCapturedVarName's per-prefix counter so a receiver temp can never collide with a
		// capture name; the flag it clears is the same one prepareStmtCaptures clears, and for the same
		// reason (the counter does not advance while the detection phase is still set, which would hand
		// out one name twice).
		v.lambdaCapture.detectingCaptures = false
		tempName = v.getCapturedVarName(receiverTempPrefix)
		initExpr = v.convExprAtHoistSite(recvExpr)
	case v.shortCircuitPrefix != nil && !v.inFunction:
		// A package-level initializer has no capture machinery and no lambda to leave: the copy is named
		// the way the operand's other pattern variables are, in the package's static scope.
		tempName = v.shortCircuitTempName(receiverTempPrefix)
		initExpr = v.convExpr(recvExpr, nil)
	default:
		return ""
	}

	if initExpr == "" {
		return ""
	}

	if deref {
		initExpr = derefReceiver(recvExpr, initExpr)
	}

	v.declareReceiverCopy(tempName, initExpr, selectorExpr)

	return tempName
}

// receiverIsSameAtEveryCall reports whether a method value's receiver expression builds the same value however many
// times it is evaluated, with nothing to observe in between: a constant, or a composite literal whose keys and elements
// are all constants or such literals, of struct or array type. Saving it once and rebuilding it at each call cannot be told apart.
func (v *Visitor) receiverIsSameAtEveryCall(expr ast.Expr) bool {
	expr = ast.Unparen(expr)

	if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
		return true
	}

	lit, ok := expr.(*ast.CompositeLit)

	if !ok {
		return false
	}

	// Only VALUE literals. A slice or map literal builds a new backing store each time, so a method that writes
	// through it would see its own write on the next call in Go and not here.
	litType := v.info.TypeOf(lit)

	if litType == nil {
		return false
	}

	switch types.Unalias(litType).Underlying().(type) {
	case *types.Struct, *types.Array:
	default:
		return false
	}

	for _, elt := range lit.Elts {
		if kv, isKV := elt.(*ast.KeyValueExpr); isKV {
			// A struct literal's key is a field name, not an expression that runs.
			if _, isFieldName := kv.Key.(*ast.Ident); !isFieldName || !isStructLit(v.info.TypeOf(lit)) {
				if !v.receiverIsSameAtEveryCall(kv.Key) {
					return false
				}
			}

			elt = kv.Value
		}

		if !v.receiverIsSameAtEveryCall(elt) {
			return false
		}
	}

	return true
}

// isStructLit reports whether a composite literal's type is a struct, whose keys are field names.
func isStructLit(t types.Type) bool {
	if t == nil {
		return false
	}

	_, ok := types.Unalias(t).Underlying().(*types.Struct)

	return ok
}

// pointerPromotedValuePath returns the embedded fields a method value walks when it selects a VALUE-receiver method
// promoted through a path that crosses a pointer: the receiver expression is a pointer, or one of the embeds is. Nil for
// any other selection. Go saves a copy of the embedded value the method is declared on, found through those pointers at
// binding; the capture machinery's copy of the outer receiver still points at the same embed, so a write to it after
// the binding reached the call (`w := W{&C{1}}; f := w.Get; w.n = 9` printed 9, as did `pv := &V{C{1}}; f := pv.Get`).
// A path of value embeds only is not here: a copy of the outer value already copies the embed.
func pointerPromotedValuePath(sel *types.Selection) []*types.Var {
	sig := methodValueSignature(sel)

	if sig == nil || types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
		return nil
	}

	return promotedPathCrossingPointer(sel)
}

// pointerPromotedBoxPath returns the embedded fields a POINTER-receiver method promoted through an embedded pointer walks,
// when the last of them is that pointer, the receiver the method is called on: `o.Move` over `type outer struct{ *point }`
// with `Move` on `*point`. Go evaluates that pointer where the method value, or the deferred or spawned call, is bound.
// Nil for any other selection: a method on a value embed reached through a pointer takes that embed's address instead.
func pointerPromotedBoxPath(sel *types.Selection) []*types.Var {
	sig := methodValueSignature(sel)

	if sig == nil || types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	recvPtr, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	if !isPtrRecv {
		return nil
	}

	path := promotedPathCrossingPointer(sel)

	if len(path) == 0 {
		return nil
	}

	lastPtr, isPtr := types.Unalias(path[len(path)-1].Type()).(*types.Pointer)

	if !isPtr || !types.Identical(lastPtr.Elem(), recvPtr.Elem()) {
		return nil
	}

	return path
}

// pointerMethodBelowPointerEmbed reports a POINTER-receiver method promoted onto a VALUE embed that lies below an embed
// of pointer type: `op.Show` over `type ptrThenValue struct{ *midv }`, `type midv struct{ point }`, with `Show` on
// `*point`. Go takes the value's address through that pointer where the method value, or the deferred or spawned call,
// is bound, so a later write of the pointer embed does not move it. A path whose only pointer is the receiver
// expression itself is not here: the capture copy of the expression already holds that pointer.
func pointerMethodBelowPointerEmbed(sel *types.Selection) bool {
	sig := methodValueSignature(sel)

	if sig == nil || types.IsInterface(sig.Recv().Type()) {
		return false
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv {
		return false
	}

	path := promotedPathCrossingPointer(sel)

	if len(path) < 2 {
		return false
	}

	if _, lastIsPtr := types.Unalias(path[len(path)-1].Type()).(*types.Pointer); lastIsPtr {
		return false
	}

	for _, field := range path[:len(path)-1] {
		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			return true
		}
	}

	return false
}

// valuePromotedValuePath reports a value method promoted through value embeds only (selection depth 2 or more, no
// pointer on the path or in the receiver expression). A copy of the outer receiver copies the embed the method is
// declared on, so the receiver temp that serves a direct method serves this one unchanged.
func valuePromotedValuePath(sel *types.Selection) bool {
	sig := methodValueSignature(sel)

	if sig == nil || types.IsInterface(sig.Recv().Type()) {
		return false
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtrRecv {
		return false
	}

	if _, recvIsPtr := types.Unalias(sel.Recv()).Underlying().(*types.Pointer); recvIsPtr {
		return false
	}

	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		structType, ok := types.Unalias(owner).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return false
		}

		field := structType.Field(idx)

		if !field.Embedded() {
			return false
		}

		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			return false
		}

		owner = field.Type()
	}

	return true
}

// promotedInterfacePath returns the embedded fields a method value walks to the method of an embedded INTERFACE, nil for any
// other selection. Go evaluates `si.Get` with `SI struct{ I }` as `si.I.Get`, through a pointer as `(*psi).I.Get`: it saves the
// interface value, and panics there and then where that is nil. A method group over the struct's own promoted member, or over
// the box, read the field when the func value ran: a nil interface panicked at the call (issue 207), and a later
// `psi.I = C{2}` reached it. Some structs have the method as an extension, which makes no method group either (CS1113).
func promotedInterfacePath(sel *types.Selection) []*types.Var {
	sig := methodValueSignature(sel)

	if sig == nil || !types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	path, _ := promotedPath(sel)

	return path
}

// promotedInterfaceReceiver renders what the method group of a method value of an embedded interface binds over; "" for any
// other method value, and where only a lambda will do (definedTypeEntryValue).
func (v *Visitor) promotedInterfaceReceiver(selectorExpr *ast.SelectorExpr) string {
	path := promotedInterfacePath(v.info.Selections[selectorExpr])

	if path == nil {
		return ""
	}

	// The walk stops short of the first unexported embedded field of another package, and the method group binds the
	// promoted member of the struct it stops at, over that struct's value (hiddenEmbedPromotion.go).
	cut := v.pathBeforeHiddenEmbed(path)
	stop := v.info.TypeOf(selectorExpr.X)

	if len(cut) > 0 {
		stop = cut[len(cut)-1].Type()
	}

	// A type of this package that is defined over the other's struct has the method as an extension, and one of a value type
	// makes no method group (CS1113): the walk goes on from the struct it is defined over.
	var definedOver []*types.Named

	if named := promotionNamed(stop); len(cut) < len(path) && named != nil && named.Obj().Pkg() == v.pkg {
		if definedOver = v.foreignDefinedOver(named); definedOver == nil {
			return ""
		}
	} else if len(cut) < len(path) && v.definedTypeHasPromotedEntry(named, v.info.Selections[selectorExpr].Obj().(*types.Func)) {
		// So has a type that the other package defines over a struct of its own (`type LH Handle`), and what it is defined over
		// is not known here.
		return ""
	}

	base := v.convExpr(selectorExpr.X, nil)

	if base == "" {
		return ""
	}

	receiver := v.pointerPromotedWalk(selectorExpr, base, cut)

	if len(cut) == len(path) {
		return receiver
	}

	if definedOver != nil {
		// C# converts one definition at a time.
		for _, base := range definedOver {
			receiver = fmt.Sprintf("(%s)(%s)", convertToCSTypeName(v.getAliasQualifiedTypeName(base, false)), receiver)
		}
	}

	// Nothing here can name the interface below, so golib reads it: Go panics for a nil one where the value is taken. Below a
	// pointer it is copied too, since Go keeps the interface value of that moment.
	hidden := path[len(cut):]

	if pathHasPointerEmbed(hidden) {
		receiver = boundHiddenEmbed(receiver, hidden, v.info.TypeOf(selectorExpr.X), path)
	} else {
		receiver = fmt.Sprintf("builtin.nonnilEmbed(%s, %s)", receiver, hiddenEmbedNames(hidden, v.info.TypeOf(selectorExpr.X), path))
	}

	// An interface that the struct's own package cannot name, or a method of the struct's name, leaves the struct an extension
	// (unwrittenPromotions), which makes no method group over a value type (CS1113) and one over its box.
	named := promotionNamed(stop)

	if len(definedOver) > 0 {
		named = definedOver[len(definedOver)-1]
	}

	if named != nil && promotesByForwarder(named, path[len(path)-1], selectorExpr.Sel.Name) {
		return fmt.Sprintf("%s(%s)", AddressPrefix, receiver)
	}

	return receiver
}

// foreignDefinedOver answers the types that named, a type of this package, is defined over, down to another package's struct
// type (`type E D`, `type D lib.S`: D and lib.S); nil for any other type, and for a generic one.
func (v *Visitor) foreignDefinedOver(named *types.Named) (bases []*types.Named) {
	for range 32 { // a chain of definitions, which has no cycle
		if named.TypeParams().Len() > 0 || invalidTypeCurrentPackage == nil || named.Obj().Parent() != v.pkg.Scope() {
			return nil
		}

		base, isNamed := types.Unalias(v.info.TypeOf(definedTypeSpecRHS(invalidTypeCurrentPackage, named.Obj().Name()))).(*types.Named)

		if !isNamed || base.Obj().Pkg() == nil {
			return nil
		}

		bases = append(bases, base)

		if base.Obj().Pkg() != v.pkg {
			return bases
		}

		named = base
	}

	return nil
}

// methodValueSignature returns the signature of a promoted method value's method (selection depth 2 or more), or nil.
func methodValueSignature(sel *types.Selection) *types.Signature {
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) < 2 {
		return nil
	}

	fn, ok := sel.Obj().(*types.Func)

	if !ok {
		return nil
	}

	sig, ok := fn.Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return nil
	}

	return sig
}

// isUsedInPlace reports whether the field selectorExpr, or a field or an element of it, is sliced, stored into, addressed or given
// to a method by its pointer, rather than read: `p.A[:]`, `p.In.Rows[i][j] = x`, `&p.A[i]`. True also where the place is not known.
func (v *Visitor) isUsedInPlace(selectorExpr *ast.SelectorExpr) bool {
	parents := v.currentFuncParents()
	var used ast.Expr = selectorExpr

	for {
		switch parent := parents[used].(type) {
		case nil:
			return true
		case *ast.ParenExpr:
			used = parent
		case *ast.SelectorExpr:
			if selection := v.info.Selections[parent]; selection != nil && selection.Kind() == types.MethodVal {
				method, ok := selection.Obj().(*types.Func)
				return ok && method.Signature().Recv() != nil && isPointer(method.Signature().Recv().Type())
			}

			used = parent
		case *ast.IndexExpr:
			if parent.X != used {
				return false
			}

			used = parent
		case *ast.SliceExpr:
			return parent.X == used
		case *ast.UnaryExpr:
			return parent.Op == token.AND
		case *ast.AssignStmt:
			return slices.Contains(parent.Lhs, used)
		case *ast.IncDecStmt:
			return true
		case *ast.RangeStmt:
			return parent.X != used
		default:
			return false
		}
	}
}

// holdsDefinedArray reports whether a value of type t is, or holds in a struct, a defined array, `type key [16]byte`. Its C# struct
// makes the elements at the first use, where the one of an unnamed array has them from the start.
func holdsDefinedArray(t types.Type, depth int) bool {
	switch u := t.Underlying().(type) {
	case *types.Array:
		_, isNamed := types.Unalias(t).(*types.Named)
		return isNamed
	case *types.Struct:
		for i := 0; i < u.NumFields() && depth < 10; i++ {
			if holdsDefinedArray(u.Field(i).Type(), depth+1) {
				return true
			}
		}
	}

	return false
}

// fieldThroughUnnamedStructPointer reports whether expr is a field, or a field of a field, of what a pointer to an
// unnamed struct points to: `o.F` with `o := &struct{ F low.Conn }{}`. A named struct has generated accessors on its box,
// which give the field by reference; an unnamed one is read through the box's value.
func (v *Visitor) fieldThroughUnnamedStructPointer(expr ast.Expr) bool {
	for {
		field, ok := ast.Unparen(expr).(*ast.SelectorExpr)

		if !ok {
			return false
		}

		if ptr, isPtr := types.Unalias(v.info.TypeOf(field.X)).(*types.Pointer); isPtr {
			_, isStruct := types.Unalias(ptr.Elem()).(*types.Struct)
			return isStruct
		}

		expr = field.X
	}
}

// promotedPathCrossingPointer returns the embedded fields a promoted selection walks, when the receiver expression is a
// pointer or one of the embeds is; nil when every step is a value embed, since a copy of the outer value then copies
// the embed too.
func promotedPathCrossingPointer(sel *types.Selection) []*types.Var {
	if path, crossesPointer := promotedPath(sel); crossesPointer {
		return path
	}

	return nil
}

// promotedPath returns the embedded fields a promoted selection walks, and whether the receiver expression or one of
// them is a pointer. The path is nil when a step is not an embed of a named type.
func promotedPath(sel *types.Selection) (path []*types.Var, crossesPointer bool) {
	_, crossesPointer = types.Unalias(sel.Recv()).Underlying().(*types.Pointer)

	owner := sel.Recv()

	for _, idx := range sel.Index()[:len(sel.Index())-1] {
		structType, ok := types.Unalias(promotionDeref(owner)).Underlying().(*types.Struct)

		if !ok || idx >= structType.NumFields() {
			return nil, false
		}

		field := structType.Field(idx)

		if !field.Embedded() || promotionNamed(field.Type()) == nil {
			return nil, false
		}

		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			crossesPointer = true
		}

		path = append(path, field)
		owner = field.Type()
	}

	return path, crossesPointer
}

// hoistPointerPromotedReceiver declares the embedded value a pointerPromotedValuePath method value is bound to, walked
// explicitly from the receiver expression (`var recvʗ1 = w.C.Value;`), and returns the temp's name, which the wrapper
// calls the method on directly. "" when the selection is not one, or the copy has nowhere to be declared.
func (v *Visitor) hoistPointerPromotedReceiver(selectorExpr *ast.SelectorExpr) string {
	path := pointerPromotedValuePath(v.info.Selections[selectorExpr])

	if path == nil {
		return v.hoistPointerMethodFinalBox(selectorExpr)
	}

	if !v.receiverCopySinkExists() {
		return ""
	}

	if v.packageReceiverCopySink() {
		base := v.convExpr(selectorExpr.X, nil)

		if base == "" {
			return ""
		}

		return v.declarePackageReceiverCopy(v.promotedReceiverCopyType(selectorExpr, path), v.promotedReceiverCopy(selectorExpr, path, v.pointerPromotedWalk(selectorExpr, base, path)))
	}

	var tempName, base string

	switch {
	case v.lambdaCapture != nil:
		v.lambdaCapture.detectingCaptures = false
		tempName = v.getCapturedVarName(receiverTempPrefix)
		base = v.convExprAtHoistSite(selectorExpr.X)
	case v.shortCircuitPrefix != nil && !v.inFunction:
		tempName = v.shortCircuitTempName(receiverTempPrefix)
		base = v.convExpr(selectorExpr.X, nil)
	default:
		return ""
	}

	if base == "" {
		return ""
	}

	v.declareReceiverCopy(tempName, v.promotedReceiverCopy(selectorExpr, path, v.pointerPromotedWalk(selectorExpr, base, path)), nil)

	return tempName
}

// hoistPointerMethodFinalBox declares the box a POINTER method value promoted through a pointer is bound to, its final
// receiver walked from the receiver expression (pointerMethodFinalBox): `var recvʗ1 = op.point;` for `f := op.Get` over
// `type outer struct{ *point }`, which the wrapper calls the method on, so a later `op.point = other` does not reach the
// func value, as in Go. Returns the temp's name; "" when the selection is not one, or the box has nowhere to be declared.
func (v *Visitor) hoistPointerMethodFinalBox(selectorExpr *ast.SelectorExpr) string {
	sel := v.info.Selections[selectorExpr]
	sig := methodValueSignature(sel)

	if sig == nil || !v.receiverCopySinkExists() || v.pointerMethodFinalBox(selectorExpr, true) == "" {
		return ""
	}

	// A path whose only pointer is the receiver expression itself binds the same box while that expression does: only a
	// receiver variable a later write can re-point needs it read here (`f := t.Errorf` on a parameter t that is never
	// written keeps its wrapper).
	if promotedPointerEmbedCount(promotedPathCrossingPointer(sel)) == 0 && !v.promotedBindCanPanic(selectorExpr) {
		if ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident); !isIdent || !v.liveReceiverRootChanges(ident) {
			return ""
		}
	}

	if v.packageReceiverCopySink() {
		return v.declarePackageReceiverCopy(v.pointerMethodFinalBoxType(selectorExpr), v.nilCheckedFinalBox(selectorExpr, v.pointerMethodFinalBox(selectorExpr, true)))
	}

	var tempName, base string

	switch {
	case v.lambdaCapture != nil:
		v.lambdaCapture.detectingCaptures = false
		tempName = v.getCapturedVarName(receiverTempPrefix)
		base = v.convExprAtHoistSite(selectorExpr.X)
	case v.shortCircuitPrefix != nil && !v.inFunction:
		tempName = v.shortCircuitTempName(receiverTempPrefix)
		base = v.convExpr(selectorExpr.X, nil)
	default:
		return ""
	}

	box := v.pointerMethodFinalBoxFrom(selectorExpr, base, true)

	if box == "" {
		return ""
	}

	v.declareReceiverCopy(tempName, v.nilCheckedFinalBox(selectorExpr, box), nil)

	return tempName
}

// promotedReceiverCopy appends Go's receiver copy to the walk to a promoted method's embedded value. The copy is the
// embed the method is declared on, not the outer value methodValueReceiverCopy reads, so the clone is decided by the
// method's own value receiver type: `f := w.Get` through `W{*C}`, where C holds an array, copies C's array. A walk that
// nameablePromotionPath ended early copies the struct it ended at, so the clone is that struct's.
func (v *Visitor) promotedReceiverCopy(selectorExpr *ast.SelectorExpr, path []*types.Var, walk string) string {
	if walked := v.nameablePromotionPath(v.info.TypeOf(selectorExpr.X), path); len(walked) == 0 || walked[len(walked)-1] != path[len(path)-1] {
		return appendValueClone(walk, v.promotedReceiverCopyType(selectorExpr, path))
	}

	if sel := v.info.Selections[selectorExpr]; sel != nil {
		if method, ok := sel.Obj().(*types.Func); ok {
			if recv := method.Type().(*types.Signature).Recv(); recv != nil && typeNeedsValueClone(recv.Type()) {
				return appendValueClone(walk, recv.Type())
			}
		}
	}

	return walk
}

// pointerPromotedWalk renders the walk from a rendered receiver expression to the embedded value a
// pointerPromotedValuePath method is declared on: each embed by name, each pointer dereferenced (`w.C.Value`).
func (v *Visitor) pointerPromotedWalk(selectorExpr *ast.SelectorExpr, base string, path []*types.Var) string {
	xType := v.info.TypeOf(selectorExpr.X)
	_, xIsPtr := types.Unalias(xType).Underlying().(*types.Pointer)

	walk := crossPackagePromotionHop(base, xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X), xType, v.nameablePromotionPath(xType, path))

	return boundHiddenEmbed(walk, v.hiddenPointerPath(xType, path), xType, path)
}

// hiddenPointerPath is what nameablePromotionPath leaves off path: the embeds from the first that this package cannot name, where
// one of them is a pointer; nil otherwise.
func (v *Visitor) hiddenPointerPath(xType types.Type, path []*types.Var) []*types.Var {
	walked := v.nameablePromotionPath(xType, path)

	if len(walked) == 0 {
		if firstForeignUnexportedHop(v.pkg, path) != 0 {
			return nil
		}
	} else if last := slices.Index(path, walked[len(walked)-1]); last >= 0 {
		path = path[last+1:]
	}

	if !pathHasPointerEmbed(path) {
		return nil
	}

	return path
}

// boundHiddenEmbed wraps receiver, the struct that a walk down path stops at, in golib's copy of what lies below it
// (builtin.boundEmbed), where a pointer does: a copy of the struct alone would share what that points at.
func boundHiddenEmbed(receiver string, hidden []*types.Var, xType types.Type, path []*types.Var) string {
	if !pathHasPointerEmbed(hidden) {
		return receiver
	}

	return fmt.Sprintf("builtin.boundEmbed(%s, %s)", receiver, hiddenEmbedNames(hidden, xType, path))
}

// hiddenEmbedNames is the names of hidden, the end of path from a value of xType, as golib finds the fields.
func hiddenEmbedNames(hidden []*types.Var, xType types.Type, path []*types.Var) string {
	names := make([]string, 0, len(hidden))
	owner := xType

	if first := slices.Index(path, hidden[0]); first > 0 {
		owner = path[first-1].Type()
	}

	for _, field := range hidden {
		names = append(names, fmt.Sprintf("\"%s\"", removeLeadingSanitizationMarker(embedHopName(field, promotionDeref(owner)))))
		owner = field.Type()
	}

	return strings.Join(names, ", ")
}

// nameablePromotionPath ends a promotion walk before its first hop this package cannot name: an UNEXPORTED embed of
// another package, which C# keeps `internal` (CS0122 on `var recvʗ1 = p.Plain.Value.counter;` for `read := p.Read` over
// `type h struct{ *lib.Plain }`, `type Plain struct{ counter }`). The struct holding that field is declared in the field's
// own package, which forwards the method on it, so the walk stops there and the method is called on that struct. A copy of
// that struct copies the embed the method is declared on, as Go's binding does, where every hop from there on is a VALUE
// embed; through a pointer it would share it, and golib copies what lies below as well (boundHiddenEmbed).
//
// A hop past the unexported one that is itself EXPORTED is a field Go promotes onto that struct, and go2cs-gen forwards
// it there, so the walk names it from the struct and skips the hop it cannot name: `ch.Chain.Value.Tally.Value` for
// `total := ch.Total` over `type Chain struct{ link }`, `type link struct{ *Tally }`. Only where Go's own lookup of the
// name on that struct finds the same field through that hop, so a field the struct declares itself is never named in
// its place, and only on a struct that is not generic.
func (v *Visitor) nameablePromotionPath(xType types.Type, path []*types.Var) []*types.Var {
	return nameablePromotionPath(v.pkg, xType, path)
}

// nameablePromotionPath is the Visitor method's answer for the package from, the package the walk is written in.
func nameablePromotionPath(from *types.Package, xType types.Type, path []*types.Var) []*types.Var {
	var walked []*types.Var
	owner := xType

	for i := 0; i < len(path); i++ {
		field := path[i]

		if field.Exported() || field.Pkg() == nil || field.Pkg() == from {
			walked = append(walked, field)
			owner = field.Type()
			continue
		}

		if i+1 < len(path) && promotedThroughHop(owner, field, path[i+1]) {
			walked = append(walked, path[i+1])
			owner = path[i+1].Type()
			i++
			continue
		}

		return walked
	}

	return walked
}

// promotedThroughHop reports whether next, the exported field one hop past the embed hop, is the field Go promotes
// onto owner, the non-generic named struct declaring hop, under next's own name.
func promotedThroughHop(owner types.Type, hop, next *types.Var) bool {
	named := promotionNamed(owner)

	if named == nil || named.TypeArgs().Len() > 0 || !next.Exported() || !hop.Embedded() {
		return false
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	hopIndex := -1

	for i := 0; i < structType.NumFields(); i++ {
		if structType.Field(i) == hop {
			hopIndex = i
			break
		}
	}

	if hopIndex < 0 {
		return false
	}

	obj, index, _ := types.LookupFieldOrMethod(named, false, named.Obj().Pkg(), next.Name())

	return obj == next && len(index) == 2 && index[0] == hopIndex
}

// promotedReceiverCopyType is the Go type of the value a pointerPromotedValuePath method value copies: the embed the
// method is declared on, or the struct nameablePromotionPath ended the walk at.
func (v *Visitor) promotedReceiverCopyType(selectorExpr *ast.SelectorExpr, path []*types.Var) types.Type {
	walked := v.nameablePromotionPath(v.info.TypeOf(selectorExpr.X), path)

	if len(walked) == 0 {
		return promotionDeref(v.info.TypeOf(selectorExpr.X))
	}

	return promotionDeref(walked[len(walked)-1].Type())
}

// deferGoPointerPromotedReceiver renders, at the go or defer statement, the embedded value a deferred or spawned call
// of a pointerPromotedValuePath method is made on, with the receiver's clone (promotedReceiverCopy): the `ᴛ0` snapshot
// copies it there, as Go does. The receiver text the
// call renders is the outer value, whose copy reads the embed through the same pointer when the call runs. For a
// pointerPromotedBoxPath method it renders the embedded pointer itself (pointerPromotedBox): `defer op.Get()` is
// `defer(ᴛ0 => ᴛ0.Get(), Ꮡop.Value.point, …)`, where `() => Ꮡop.Value.Get()` read the embed when the call ran, and a nil
// `op` faults at the statement, as in Go. "" for any other call.
func (v *Visitor) deferGoPointerPromotedReceiver(call *ast.CallExpr) string {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok {
		return ""
	}

	path := pointerPromotedValuePath(v.info.Selections[selectorExpr])

	if path == nil {
		// A pointer method promoted through a pointer is called on its final receiver, the box at the end of the path
		// (pointerMethodFinalBox), walked from the receiver variable itself when a later write can re-point it.
		ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident)
		liveRoot := isIdent && v.liveReceiverRootChanges(ident)

		if box := v.pointerMethodFinalBox(selectorExpr, liveRoot); box != "" || !liveRoot {
			return v.nilCheckedFinalBox(selectorExpr, box)
		}

		// A pointer method called directly on a re-pointed pointer variable snapshots the pointer, its box: the call's
		// own receiver text is the pointee a pointer parameter's deref alias reads as (`Ꮡp.Value`), whose copy would
		// take the method's writes.
		if sel := v.info.Selections[selectorExpr]; sel != nil && len(sel.Index()) == 1 && v.exprIsDerefAliasedPointer(ident) {
			if sig, isSig := sel.Obj().Type().(*types.Signature); isSig && sig.Recv() != nil && recvIsPointerOrInterface(sig, v.info.TypeOf(ident)) && !types.IsInterface(sig.Recv().Type()) {
				return v.pointerIdentBox(ident)
			}
		}

		return ""
	}

	base := v.convExpr(selectorExpr.X, nil)

	if base == "" {
		return ""
	}

	return v.promotedReceiverCopy(selectorExpr, path, v.pointerPromotedWalk(selectorExpr, base, path))
}

// receiverCopySinkExists reports whether a method value's receiver copy has somewhere to be declared: the right operand
// of an && or || the method value sits in, or the statement's prelude (declareReceiverCopy).
func (v *Visitor) receiverCopySinkExists() bool {
	return v.shortCircuitPrefix != nil || v.hoistedDecls != nil || v.packageReceiverCopySink()
}

// packageReceiverCopySink reports whether a method value's receiver copy belongs to a package-level var's initializer
// spill (globalDeclHoist), outside any && or || operand: `var pf = gs[0].Val` read gs[0] at each call of pf, where Go
// saved it when the var was initialized. A lazily built var has no spill to take it (its initializer is built on its
// first read), so it keeps the rendering it had.
func (v *Visitor) packageReceiverCopySink() bool {
	return !v.inFunction && v.shortCircuitPrefix == nil && v.hoistedDecls == nil && v.globalDeclHoist != nil && !v.inLazyInitializer
}

// declarePackageReceiverCopy declares a package-level initializer's receiver copy the way its other spills are declared:
// a hidden static field written ahead of the var (`internal static node recvᴛ1ʗ = gs[0];`), since static field
// initializers run in textual order, or a statement of a relocated var's init method. Returns the copy's name.
func (v *Visitor) declarePackageReceiverCopy(recvType types.Type, initExpr string) string {
	if v.globalDeclHoistStatements {
		name := getGlobalTempVarName(receiverTempPrefix)

		// One leading newline per prelude, as hoistOperand writes the init method's other spills.
		if pending := v.globalDeclHoist.String(); pending == "" || !strings.HasSuffix(pending, v.newline) {
			v.globalDeclHoist.WriteString(v.newline)
		}

		v.globalDeclHoist.WriteString(fmt.Sprintf("%svar %s = %s;", v.indent(v.packageSpillIndentLevel()), name, initExpr))

		return name
	}

	name := getGlobalTempVarName(receiverTempPrefix) + CapturedVarMarker
	v.globalDeclHoist.WriteString(fmt.Sprintf("internal static %s %s = %s;%s", v.getCSharpTypeName(recvType), name, initExpr, v.newline))

	return name
}

// declareReceiverCopy declares a method value's receiver copy where Go evaluates it. In the right operand of an && or ||
// that is inside the operand, after its left operand, as a pattern that always matches: `p != nil && (p is var recvʗ1
// && apply(() => recvʗ1.Val()))`. Ahead of the statement it would run whatever the left operand said, so a nil guard
// would not guard the copy's deref, and a left operand that writes the receiver would not reach it. Anywhere else the
// statement's prelude takes it, and a loop condition's prelude then runs before every pass (receiverCopyCount).
//
// selectorExpr is the method value the copy is for, or nil. Go copies a value receiver when the method value is
// evaluated, so a receiver that holds an array (an array, a named array, a struct carrying one) is copied here, not
// shared with the variable it was read from (methodValueReceiverCopy).
func (v *Visitor) declareReceiverCopy(name, initExpr string, selectorExpr *ast.SelectorExpr) {
	if selectorExpr != nil {
		initExpr = v.methodValueReceiverCopy(selectorExpr, initExpr)
	}

	if v.shortCircuitPrefix != nil {
		// Unparenthesized: initExpr is a receiver expression (an ident, a selector, an index, a call, or `~` over one),
		// each of which binds tighter than `is`.
		v.shortCircuitPrefix.WriteString(fmt.Sprintf("%s is var %s && ", initExpr, name))
		return
	}

	// A second copy in the same statement follows the first directly, without a blank line between them
	// (`ff, fb := fl.Get, bo.Get`).
	lead := v.newline

	if strings.HasSuffix(v.hoistedDecls.String(), v.newline) {
		lead = ""
	}

	v.hoistedDecls.WriteString(fmt.Sprintf("%s%svar %s = %s;%s", lead, v.indent(v.indentLevel), name, initExpr, v.newline))
	v.receiverCopyCount++
}

// convExprAtHoistSite renders expr as the statement a hoisted declaration lands in reads it. A method value's
// receiver temp is declared into the statement's hoist buffer, ahead of the statement, so its initializer belongs to
// the statement's scope and not to the wrapper lambda being converted when it is minted: the wrapper's own capture
// snapshots are declared into the same buffer AFTER the temp (CS0841 if the initializer named them).
//
// That scope is the innermost function LITERAL being converted, or the function itself. Inside a literal the
// initializer is still inside a lambda, so a pointer parameter or receiver must read through its box (`Ꮡh.Value`)
// rather than the `ref var h` entry alias, which a lambda cannot capture (CS8175), and a captured local reads the
// literal's own snapshot name. The wrapper's frame (an assignment's method value) and a go/defer pass-through frame
// declare nothing there, so they are skipped. At function level this is exactly the old rendering: not in a lambda.
func (v *Visitor) convExprAtHoistSite(expr ast.Expr) string {
	lc := v.lambdaCapture
	saved := lambdaConversionState{lc.conversionInLambda, lc.currentConversion, lc.currentLambdaVars, lc.currentLambdaVarObjs}
	site := saved
	site.conversionInLambda = false

	if _, inLiteral := saved.currentConversion.(*ast.FuncLit); inLiteral {
		site = saved
		site.conversionInLambda = true
	} else {
		for i := len(lc.conversionStack) - 1; i >= 0; i-- {
			if _, inLiteral := lc.conversionStack[i].currentConversion.(*ast.FuncLit); inLiteral {
				site = lc.conversionStack[i]
				site.conversionInLambda = true
				break
			}
		}
	}

	lc.conversionInLambda, lc.currentConversion = site.conversionInLambda, site.currentConversion
	lc.currentLambdaVars, lc.currentLambdaVarObjs = site.currentLambdaVars, site.currentLambdaVarObjs
	result := v.convExpr(expr, nil)
	lc.conversionInLambda, lc.currentConversion = saved.conversionInLambda, saved.currentConversion
	lc.currentLambdaVars, lc.currentLambdaVarObjs = saved.currentLambdaVars, saved.currentLambdaVarObjs

	return result
}

// methodExpressionWrapperReceiver spells how a `(*T).M` value-method wrapper reads its receiver, so a nil
// *T faults the way Go's autogenerated wrapper does, raised as the wrapper's OWN panic (the marker
// runtime.Callers keys the wrapper frame on). Go emits panicwrap only when the selection is DIRECT and the
// method is declared on the pointer's element type (cmd/compile: rcvr.Elem() == methodrcvr), with the
// message "value method <pkg>.<T>.<M> called using nil *<T> pointer"; a PROMOTED method's wrapper faults
// in its own dereference instead (sigpanic), which builtin.wrapperRecv raises.
func (v *Visitor) methodExpressionWrapperReceiver(sel *types.Selection) string {
	if len(sel.Index()) == 1 {
		if ptr, ok := types.Unalias(sel.Recv()).(*types.Pointer); ok {
			if named, ok := types.Unalias(ptr.Elem()).(*types.Named); ok && named.Obj() != nil && named.Obj().Pkg() != nil {
				typeName := named.Obj().Name()

				if named.TypeArgs().Len() > 0 {
					typeName += "[...]"
				}

				pkgPath := named.Obj().Pkg().Path()

				if named.Obj().Pkg().Name() == "main" {
					pkgPath = "main"
				}

				message := fmt.Sprintf("value method %s.%s.%s called using nil *%s pointer", pkgPath, typeName, sel.Obj().Name(), typeName)

				return fmt.Sprintf("builtin.panicwrapRecv(p0, %q)", message)
			}
		}
	}

	return "builtin.wrapperRecv(p0)"
}

// methodExpressionWrapperMark spells the [GoWrapper] attribute for a method expression the converter
// renders as a lambda: the two shapes for which Go's compiler emits an autogenerated WRAPPER, named
// after the expression (`I.M` on an interface; `(*T).M` for a value-receiver method taken off the
// pointer type). The runtime names the lambda's frame and its reflect PC from it (runtime's
// TestCallersFromWrapper) and elides the frame from a live walk, as Go does. Go places the wrapper in
// the package that declares the receiver type, so a foreign type's path rides along. A receiver with
// no declared name (an interface literal) has no name to spell, and the lambda keeps its own.
func (v *Visitor) methodExpressionWrapperMark(sel *types.Selection, pointer bool) string {
	// In a generic function, one that depends on the type parameters is a closure of that function (funcLitGoNames.go).
	if goName := closureValueGoName(sel); goName != "" {
		return fmt.Sprintf("[GoWrapper(%q)] ", goName)
	}

	recv := types.Unalias(sel.Recv())

	if ptr, ok := recv.(*types.Pointer); ok {
		recv = types.Unalias(ptr.Elem())
	}

	// Go hands out the method of the type argument, which has no wrapper; its name is not known here. The name of the generic
	// function in front, `show[...].T.String`, keeps the number of each instance its own (golib's WrapperKey).
	if typeParam, ok := recv.(*types.TypeParam); ok {
		if v.currentFuncDecl == nil {
			return ""
		}

		if function := funcDeclGoName(v.info, v.currentFuncDecl); strings.Contains(function, "[...]") {
			return fmt.Sprintf("[GoWrapper(%q)] ", function+"."+typeParam.Obj().Name()+"."+sel.Obj().Name())
		}

		return ""
	}

	named, ok := recv.(*types.Named)

	if !ok || named.Obj() == nil {
		return ""
	}

	typeName := named.Obj().Name()

	if named.TypeArgs().Len() > 0 {
		typeName += "[...]"
	}

	if pointer {
		typeName = "(*" + typeName + ")"
	}

	goName := typeName + "." + sel.Obj().Name()

	if pkg := named.Obj().Pkg(); pkg != nil && pkg != v.pkg && !v.whiteboxProductionObject(named.Obj()) {
		return fmt.Sprintf("[GoWrapper(%q, %q)] ", goName, pkg.Path())
	}

	return fmt.Sprintf("[GoWrapper(%q)] ", goName)
}

// methodValueWrapperMark spells the [GoWrapper] attribute for a METHOD VALUE that the converter renders as a lambda: over a
// copy of a value receiver, `[GoWrapper("T.M-fm")] () => tʗ1.M()`, or over the pointer that a pointer receiver binds, where
// the value is stored, `var f = [GoWrapper("(*T).M-fm")] () => tʗ1.M()`. Go runs every method value of T.M
// through one autogenerated wrapper of that name, so reflect answers one number for all of them, and the name is what they
// have in common here (golib's ManagedPointerTokens.WrapperKey). It is made from the receiver the method is DECLARED
// on: a promoted `e.M` is T's. The name of a generic receiver, `G[...]`, does not say which instantiation, so its type
// arguments go with it, as Go's text (goTypeListIdentity) and not as a C# type: C# has one type for G[[3]int] and
// G[[4]int], and the receiver can be another package's unexported type. Where they depend on a type parameter, Go makes
// the value a closure of the function it stands in, `[GoWrapper("g[...].func2")] () => bʗ1.M()` (funcLitGoNames.go), whose
// frame it leaves out too. A method group binds the method itself and has no mark.
func (v *Visitor) methodValueWrapperMark(selectorExpr *ast.SelectorExpr) string {
	return v.methodSelectionWrapperMark(v.info.Selections[selectorExpr])
}

func (v *Visitor) methodSelectionWrapperMark(selection *types.Selection) string {
	if selection == nil || selection.Kind() != types.MethodVal {
		return ""
	}

	if goName := closureValueGoName(selection); goName != "" {
		return fmt.Sprintf("[GoWrapper(%q)] ", goName)
	}

	recv := selection.Obj().Type().(*types.Signature).Recv()

	if recv == nil {
		return ""
	}

	// The lambda of a pointer receiver went without the mark, so it was a frame of its own: a log line that counts frames
	// (zap's NewStdLog keeps `f := logger.Info`) named a function of log instead of the caller, its name was the enclosing
	// function's and two values of one method were two functions.
	pointer, isPointer := types.Unalias(recv.Type()).(*types.Pointer)
	receiver := recv.Type()

	if isPointer {
		receiver = pointer.Elem()
	}

	named, ok := types.Unalias(receiver).(*types.Named)

	if !ok {
		return ""
	}

	goName, typeArguments := named.Obj().Name(), ""

	if named.TypeArgs().Len() > 0 {
		goName += "[...]"

		// Without the type arguments the lambda keeps a number of its own.
		if identity, ok := v.goTypeListIdentity(named.TypeArgs()); ok {
			typeArguments = fmt.Sprintf(", TypeArguments = %q", identity)
		}
	}

	if isPointer {
		goName = "(*" + goName + ")"
	}

	goName += "." + selection.Obj().Name() + "-fm"

	if pkg := named.Obj().Pkg(); pkg != nil && pkg != v.pkg && !v.whiteboxProductionObject(named.Obj()) {
		return fmt.Sprintf("[GoWrapper(%q, %q%s)] ", goName, pkg.Path(), typeArguments)
	}

	return fmt.Sprintf("[GoWrapper(%q%s)] ", goName, typeArguments)
}

// isElementAliasBox reports whether an address the &-machinery rendered is the two-argument ELEMENT box `Ꮡ(x, i)` (a
// real alias of a slice or array element), as opposed to the one-argument COPY box `Ꮡ(value)`. Both begin `Ꮡ(`; the
// element box has a comma at the top level of that first group. A `<` opens a group only as a generic argument list
// (`at<row>`: directly after a name, not followed by a space, `<` or `=`), and a `>` closes one only when the innermost
// open group is such a list, so the shift and comparison operators the converter spaces (`i >> 1`, `a < b`) and a
// lambda's `=>` are not read as brackets: `Ꮡ(pss[(i >> 1)], 0)` is an element box. String and character literals
// are skipped whole, so a key's text is never read as a bracket or a comma: `Ꮡ(mss["a)b"], 1)`.
func isElementAliasBox(addr string) bool {
	if !strings.HasPrefix(addr, AddressPrefix+"(") {
		return false
	}

	runes := []rune(addr[len(AddressPrefix):])
	var open []rune

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		switch r {
		case '"', '\'':
			i = skipCSharpLiteral(runes, i)

			continue
		}

		switch r {
		case '(', '[', '{':
			open = append(open, r)
		case '<':
			if i > 0 && i+1 < len(runes) && isGenericNameRune(runes[i-1]) && !strings.ContainsRune(" <=", runes[i+1]) {
				open = append(open, r)
			}
		case '>':
			if len(open) == 0 || open[len(open)-1] != '<' {
				continue
			}

			open = open[:len(open)-1]
		case ')', ']', '}':
			if len(open) > 0 {
				open = open[:len(open)-1]
			}

			if len(open) == 0 {
				return false
			}
		case ',':
			if len(open) == 1 {
				return true
			}
		}
	}

	return false
}

// skipCSharpLiteral returns the index of the closing quote of the string or character literal that opens at
// runes[start], or len(runes) when it does not close. It is csharpLiteralEnd (visitAssignStmt.go), the one reading of
// the C# literal forms, over runes.
func skipCSharpLiteral(runes []rune, start int) int {
	text := string(runes)
	end := csharpLiteralEnd(text, len(string(runes[:start])))

	if end >= len(text) {
		return len(runes)
	}

	return utf8.RuneCountInString(text[:end])
}

// isGenericNameRune reports whether r can end the name a generic argument list follows (`at<`, `array<`, `ж<`).
func isGenericNameRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// receiverAddressIsCopyBox reports whether a promoted-method receiver address should take the plain member chain
// (`<base>.<hop>.<method>`) in place of its box, which is right for a COPY box. In a CALL the chain is right for an
// element box too (the `ref` overload binds the element in place); in a method VALUE (a bound method, or a defer or go
// callee, which the statement passes as a method group: deferGoCallSelector) the chain is a method group over a
// value, which C# refuses (CS1113): there an element box is kept,
// `Ꮡ(ps, 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc`.
func receiverAddressIsCopyBox(addr string, isCallExpr bool) bool {
	if !strings.HasPrefix(addr, AddressPrefix+"(") {
		return false
	}

	return isCallExpr || !isElementAliasBox(addr)
}

// methodValueReceiverAddress is the receiver a pointer-method VALUE binds (`f := x.M` is `(&x).M`). A method reached
// through an EMBEDDED POINTER (the selection is indirect) binds the pointer the receiver holds, so when the receiver is
// an element of an array that has no box of its own (`r[0].Bump`, `r` a local `[2]Elp`, Elp embedding `*Ep`) a box
// of the element's copy carries the same pointer: `Ꮡ(r[0]).Bump`. The element's own address named a box the array
// does not have (`Ꮡr.at<Elp>(0).Bump`, CS0103). The receiver may be a value field of that element, any number of
// fields down (`r[0].in.Bump`, `in` an Elp): the copy of the field holds the same pointer, `Ꮡ(r[0].@in).Bump`.
func (v *Visitor) methodValueReceiverAddress(selectorExpr *ast.SelectorExpr) string {
	if selection := v.info.Selections[selectorExpr]; selection != nil && selection.Indirect() {
		if indexExpr, ok := v.valueFieldsDownToIndex(selectorExpr.X); ok && !v.arrayOperandRoutesThroughBox(indexExpr) {
			if baseType := v.info.TypeOf(indexExpr.X); baseType != nil {
				if _, isArray := baseType.Underlying().(*types.Array); isArray {
					return fmt.Sprintf("%s(%s)", AddressPrefix, v.convExpr(selectorExpr.X, nil))
				}
			}
		}
	}

	return v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())
}

// valueFieldsDownToIndex walks expr through direct value-field selections (no pointer on the way) to the index
// expression it is a field of, if it is one: `r[0].in.w` reaches `r[0]`.
func (v *Visitor) valueFieldsDownToIndex(expr ast.Expr) (*ast.IndexExpr, bool) {
	for {
		switch x := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			return x, true
		case *ast.SelectorExpr:
			selection := v.info.Selections[x]

			if selection == nil || selection.Kind() != types.FieldVal || selection.Indirect() {
				return nil, false
			}

			expr = x.X
		default:
			return nil, false
		}
	}
}

// methodValueLambdaParams renders a forwarding lambda's parameters for a method value of signature sig: the explicitly
// typed declarations (fresh pN names) and the arguments that pass them on.
func (v *Visitor) methodValueLambdaParams(sig *types.Signature) (string, string) {
	var paramDecls, paramUses strings.Builder

	for i := 0; i < sig.Params().Len(); i++ {
		if i > 0 {
			paramDecls.WriteString(", ")
			paramUses.WriteString(", ")
		}

		name := fmt.Sprintf("p%d", i+1)

		// A VARIADIC method's tail carries the `params ꓸꓸꓸT` convention through the
		// forwarding lambda, exactly as a declared function's does. Rendering it as the
		// plain `slice<T>` the signature stores froze the value at fixed arity: `errorf
		// := t.Errorf` emitted `(@string p1, slice<any> p2) => …`, so Go's loose-argument
		// calls through the value were CS1593 ("does not take 3 arguments") and CS1503
		// (a bare `n` against `slice<any>`) — slices' TestGrow/TestConcat, and the same
		// arity-mismatch family the explicit parameters themselves were introduced for.
		// The receiving `params ꓸꓸꓸany` parameter binds the forwarded Span directly, so
		// the call inside the lambda is unchanged.
		if sig.Variadic() && i == sig.Params().Len()-1 {
			if sliceType, isSlice := sig.Params().At(i).Type().Underlying().(*types.Slice); isSlice {
				paramDecls.WriteString(fmt.Sprintf("params %s %s", v.variadicParamType(sliceType.Elem()), name))
				paramUses.WriteString(name)
				continue
			}
		}

		paramDecls.WriteString(fmt.Sprintf("%s %s", convertToCSTypeName(v.getAliasQualifiedTypeName(sig.Params().At(i).Type(), false)), name))
		paramUses.WriteString(name)
	}

	return paramDecls.String(), paramUses.String()
}
