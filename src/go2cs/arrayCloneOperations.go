// arrayCloneOperations.go - Gbtc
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

// typeIsArrayValue reports whether t's underlying type is a fixed-size Go array — a direct
// `[N]E`, an alias to one, or a NAMED array type (`type T [N]E`). Both renderings expose a
// strongly-typed `Clone()` (golib's `array<T>` and the generated named-array wrapper), so a
// Go by-value array copy can append `.Clone()` uniformly. A constrained type parameter never
// matches (its underlying is the constraint interface), keeping erased generics untouched.
func typeIsArrayValue(t types.Type) bool {
	if t == nil {
		return false
	}

	_, isArray := t.Underlying().(*types.Array)

	return isArray
}

// typeIsZeroLengthArray reports whether t is an array of length zero, `[0]E` or a type over one. Such an array
// holds no element, so a struct copy that shares its empty backing store with the source is indistinguishable from
// a copy that does not: there is nothing to write through either. A FIELD of that type is therefore no reason to
// clone a struct, and no member of its `[GoValueClone(…)]` list -- syscall's `InotifyEvent.Name [0]uint8` (the
// flexible-array member idiom) and go-json-experiment's embedded `nonComparable [0]func()` (the uncomparable
// marker) both cost a clone at every copy and bought nothing. A bare `[0]E` VALUE still takes its own `.Clone()`
// where Go copies it; only the field walks below skip it.
func typeIsZeroLengthArray(t types.Type) bool {
	if t == nil {
		return false
	}

	array, isArray := t.Underlying().(*types.Array)

	return isArray && array.Len() == 0
}

// typeNeedsValueClone reports whether a Go BY-VALUE copy of t needs an explicit `.Clone()` in the
// emitted C# — t is a fixed-size array (typeIsArrayValue above), or a STRUCT that carries one in a
// field, directly or through another such struct.
//
// Go copies an array inline at every value transfer, but both array renderings (golib's `array<T>`
// and the generated named-array wrapper) are structs over a shared backing store, so a plain C#
// struct copy leaves the arrays ALIASED — the copy's writes reach back into the source. That is
// true one level up as well: `digest{h [8]uint32; x [64]byte}` copied by value shares BOTH backings,
// which is exactly what broke crypto/sha256's `Sum` (`d0 := *d`, finalize the copy, keep writing the
// original — the finalization destroyed the caller's running state). Such a struct is stamped
// `[GoValueClone(…)]`, go2cs-gen generates its field-precise `Clone()`, and every copy site here
// appends it.
//
// An EMBEDDED (promoted) struct is walked like any other field. go2cs-gen holds an embed as an INLINE
// field, so the plain C# struct copy copies the embed itself, exactly as Go does (until 2026-08-14 an
// embed was a shared `ж<T>` box, which gave it reference semantics a value copy then aliased -- the
// defect behind go/types' type-parameter identity wall; see ConversionStrategies-Reference, *An
// embedded struct is an INLINE field, so a value copy copies it*). An ARRAY the embed carries is
// another matter: its backing store is shared by that copy, so a struct that carries an array only
// through an embed is stamped with the embed's member, and the generated `copy.<member> =
// <member>.ΔClone()` lands in the copy's own inline storage. An embedded POINTER is a pointer, shared
// in Go too, and needs nothing.
func typeNeedsValueClone(t types.Type) bool {
	return typeNeedsValueCloneSeen(t, map[types.Type]bool{})
}

func typeNeedsValueCloneSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}

	// A struct whose arrays are held inline (inlineArrayEmission.go) is copied whole by a plain C# struct copy.
	if inlineArrayHeld(t) {
		return false
	}

	if typeIsArrayValue(t) {
		return true
	}

	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct {
		return false
	}

	// Go forbids a struct containing itself by value, so the walk is finite; the guard covers a
	// pathological/erroneous type graph rather than a legal one.
	if seen[t] {
		return false
	}

	seen[t] = true

	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == "_" || typeIsZeroLengthArray(field.Type()) {
			continue
		}

		if typeNeedsValueCloneSeen(field.Type(), seen) {
			return true
		}
	}

	return false
}

// structValueCloneFields lists the C# member names of t's fields that a by-value copy must
// re-clone — the `[GoValueClone(…)]` argument list. Nil when t is not a struct or needs nothing.
//
// The names MUST be spelled exactly as visitStructType DECLARES them, because go2cs-gen resolves
// each one against the emitted struct's members: a stamp naming something the type does not declare
// is CS1061 at the generated `Clone()`. That spelling is getCoreSanitizedIdentifier plus the
// enclosing-type disambiguation below — NOT getSanitizedIdentifier, whose collision branch
// Δ-prefixes a name found in nameCollisions. That branch exists for a package-level TYPE colliding
// with a METHOD; a struct field is MEMBER scope and is never renamed for it. Using it here stamped
// runtime's `trace` fields as `Δtrace` while the declaration emitted a bare `trace`
// (CS1061 ×2, 1.24 `runtime2.cs`) — latent for as long as that file was a frozen, unstamped
// hand-own, and reached the moment a re-derive stamped it.
func structValueCloneFields(t types.Type, structTypeName string) []string {
	if t == nil {
		return nil
	}

	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || inlineArrayHeld(t) {
		return nil
	}

	// An anonymous struct's lift is one C# type for every function that writes its text, and it is declared over type
	// parameters without a constraint. So its stamp does not read the constraint of the function that happens to be
	// converted first: `struct{ V T }` under `[T ~int]` needs no copy there, and under `[T any]` it does.
	_, anonymous := types.Unalias(t).(*types.Struct)

	var fields []string

	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == "_" || typeIsZeroLengthArray(field.Type()) {
			continue
		}

		if typeMayNeedValueCloneSeen(field.Type(), map[types.Type]bool{}, anonymous) {
			fieldName := getCoreSanitizedIdentifier(field.Name())

			// Transcribed from visitStructType's declaration branch rather than paraphrased, and
			// compared RAW on both sides for the same reason it is there: a field whose name equals
			// its enclosing type is renamed (CS0542), so a stamp spelling it bare would name a
			// member that does not exist. Untriggered in today's corpus — the mirror of the defect
			// above, and left unfixed it would be the same booby trap facing the other way.
			// A field named like one of the struct's own type parameters takes the same rename (fieldCollidesWithTypeParam).
			if strings.TrimPrefix(fieldName, "@") == strings.TrimPrefix(strings.TrimPrefix(structTypeName, ShadowVarMarker), "@") ||
				fieldCollidesWithTypeParam(field.Name(), t) {
				fieldName = typeCollidingFieldName(fieldName)
			}

			fields = append(fields, fieldName)
		}
	}

	return fields
}

// valueCloneSuffix is the member call that deep-copies a clone-needing value of type t. An ARRAY
// (direct, aliased, or named) uses golib's own `array<T>.Clone()` / the named wrapper's; a STRUCT
// uses the generated `ΔClone()` (ValueCloneMethod), which is deliberately NOT named `Clone` — a Go
// type may declare its own `Clone` method, which converts to an EXTENSION method on the package
// class, and an instance member of the same name silently shadows it (vendored x/crypto/sha3's
// `state.Clone() ShakeHash`, whose recv-overload forwarder then bound to the wrong return type).
// Empty when t needs no clone, so a caller can use it as its own gate.
//
// A named ARRAY that declares a Go method named `Clone` takes ValueCloneMethod too: its wrapper's
// `Clone()` would be an INSTANCE member, which C# binds before the extension method Go's own Clone
// becomes, so the wrapper drops it for such a type (IArrayTypeTemplate) and the copy must not name it
// -- Go 1.26 hash/fnv's sum128/sum128a, whose `Clone() (hash.Cloner, error)` forwarder bound the array
// copy (CS0029).
func valueCloneSuffix(t types.Type) string {
	if typeIsArrayValue(t) {
		if declaresGoMethod(t, "Clone") {
			return fmt.Sprintf(".%s()", ValueCloneMethod)
		}

		return ".Clone()"
	}

	if typeNeedsValueClone(t) {
		return fmt.Sprintf(".%s()", ValueCloneMethod)
	}

	// Inside a generic body: a type parameter's value is copied by golib's ΔCopy, which clones exactly the type
	// arguments that own array storage, and a generic struct holding one in a type-parameter field by the ΔClone its
	// stamp gives it (structValueCloneFields).
	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		if constraintAdmitsCloneNeeding(typeParam.Constraint(), map[types.Type]bool{}) {
			return fmt.Sprintf(".%s()", ValueCopyMethod)
		}

		return ""
	}

	if typeMayNeedValueClone(t) {
		return fmt.Sprintf(".%s()", ValueCloneMethod)
	}

	return ""
}

// valueAssignInPlace reports whether lhs, one left operand of assignStmt, takes the IN-PLACE copy: it is an EXISTING
// location (not `_`) whose type owns array storage (valueAssignMethod). In Go an array variable IS its storage, so
// `a = b` copies b's elements INTO a, and a slice, an element pointer or a's address taken beforehand still names a
// afterwards; a struct holding an array is the same one level up. The emitted `array<T>` (the named-array wrapper, a
// [GoValueClone] struct) is a struct over a shared backing, so the swap `a = b.Clone()` gave a new storage and left
// everything taken from a on the old one (docs/phase4/DESIGN-array-reassign-in-place.md). `a.Assign(b)` copies into
// a's own storage instead. A declaration, an argument, a return, a map value and a send are new storage in Go too,
// and keep the clone (cloneValueCopy).
//
// The predicate is "existing location", decided PER OPERAND (P5's C5): every operand of an `=`, and an operand of a
// `:=` that REDECLARES a variable already in scope (`a, err := f()` with `a` declared: go/types records no new object
// for it, so it assigns the existing `a`). The caller decides the emission shape (a single assignment, a tuple's
// temporaries, a range or select binding).
func (v *Visitor) valueAssignInPlace(assignStmt *ast.AssignStmt, lhs ast.Expr) bool {
	// An array literal stored into an inline array is the go.arrays member's constructor, assigned whole
	// (inlineArrayLiteralStore): the member is a value type, so a plain C# assignment is the in-place copy.
	if v.inlineArrayLiteralStore(assignStmt, lhs) {
		return false
	}

	// So is any other array value stored there (inlineArrayStoreSpelled): the member copies it in as it converts.
	if v.inlineArrayStoreSpelled(assignStmt, lhs) {
		return false
	}

	ident, isIdent := ast.Unparen(lhs).(*ast.Ident)

	if isIdent && ident.Name == "_" {
		return false
	}

	// A map element is a VALUE, not a location: `m[k] = b` stores a new value, which is new storage in Go too, and a C#
	// map indexer is not ref-returning (`m[k].Assign(b)` is CS0206). It keeps the clone, as the design's rule says. The
	// map's type may be a type parameter's (`M ~map[K]V`).
	if v.selectMapElementTarget(lhs) {
		return false
	}

	switch assignStmt.Tok {
	case token.ASSIGN:
	case token.DEFINE:
		if !isIdent || v.info.Defs[ident] != nil {
			return false
		}
	default:
		return false
	}

	return v.valueAssignMethodAt(lhs) != ""
}

// valueAssignMethodAt is valueAssignMethod for the store into one location. In a generic body it answers, besides, for a
// value that owns array storage only through its type argument (`*p = v`, `s[i] = v`, `b.V = v` with an unconstrained T,
// `*b = c` with a generic struct over one), where the store can write storage that code outside the body reaches
// (storeReachesOutside). That code may hold a slice of the array, or a pointer to an element, taken before the call, and
// in Go it sees the new values. A store into the body's own unaddressed local keeps the replacement: nothing names the
// inside of such a local, since no code can slice or index a T. genericWindowNodeWrites asks this function too, so the
// copies a generic body leaves out never count on a replacement that is now a write.
func (v *Visitor) valueAssignMethodAt(lhs ast.Expr) string {
	t := v.info.TypeOf(lhs)

	if method := valueAssignMethod(t); method != "" || t == nil || v.selectMapElementTarget(lhs) || !v.storeReachesOutside(lhs) {
		return method
	}

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		if constraintAdmitsCloneNeeding(typeParam.Constraint(), map[types.Type]bool{}) {
			return typeParamValueAssign
		}

		return ""
	}

	if _, isStruct := t.Underlying().(*types.Struct); isStruct && typeMayNeedValueClone(t) {
		if declaresGoMethod(t, "AssignFrom") {
			return "ΔAssignFrom"
		}

		return "AssignFrom"
	}

	return ""
}

// storeReachesOutside reports whether a store into target can write storage that code outside the current function
// reaches: anything storeRootedInOwnLocal does not find in the function's own locals, and a local whose address is taken.
func (v *Visitor) storeReachesOutside(target ast.Expr) bool {
	if !v.storeRootedInOwnLocal(target) {
		return true
	}

	for {
		switch t := ast.Unparen(target).(type) {
		case *ast.Ident:
			return t.Name != "_" && v.isHeapBoxedExpr(t)
		case *ast.IndexExpr:
			target = t.X
		case *ast.SelectorExpr:
			target = t.X
		default:
			return true
		}
	}
}

// valueAssignMethod is the in-place copy's member on t, or "" when t owns no array storage. An array (direct, aliased
// or named) takes Assign: golib's ArrayExtensions.Assign for array<T>, the generated member for a named array. A
// struct holding one ([GoValueClone], typeMayNeedValueClone) takes go2cs-gen's AssignFrom. A Go type that declares its
// OWN method of that name gets the Δ-prefixed member instead, which the generator names the same way so it cannot
// shadow Go's method (the ValueCloneMethod precedent). A struct whose arrays are held inline is copied whole by a
// plain C# assignment already, and is not one of these.
func valueAssignMethod(t types.Type) string {
	if t == nil {
		return ""
	}

	// A type parameter whose core type is an array is a location known only as a type argument: golib's CopyInto copies
	// into it in place, through the array's own IGoValueAssign, as a concrete array's Assign does (typeParamValueAssign).
	if isTypeParamArray(t) {
		return typeParamValueAssign
	}

	if typeIsArrayValue(t) {
		if declaresGoMethod(t, "Assign") {
			return "ΔAssign"
		}

		return "Assign"
	}

	// typeNeedsValueClone does not see a type parameter, so a generic struct with a field whose type parameter is an array
	// (`holder[B]` with `B ~[3]int`, in a generic body) is asked for too: its body can hold a slice of that field, or an
	// element's address, and the generated AssignFrom copies the field in place through CopyInto. A struct over any other
	// type parameter is replaced by a copy (cloneValueCopy), as a value of the parameter itself is, also where its type
	// argument is an array: no code of the body has a view into one, and the copies it leaves out (genericParamOnlyRead,
	// genericBindUnobservable) count on an assignment that does not write into the value it replaces.
	if _, isStruct := t.Underlying().(*types.Struct); isStruct && (typeNeedsValueClone(t) || holdsTypeParamArray(t, map[types.Type]bool{})) {
		if declaresGoMethod(t, "AssignFrom") {
			return "ΔAssignFrom"
		}

		return "AssignFrom"
	}

	return ""
}

// holdsTypeParamArray reports whether t is a struct with a field, at any depth, whose type is a type parameter with an array
// for its core type (isTypeParamArray).
func holdsTypeParamArray(t types.Type, seen map[types.Type]bool) bool {
	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || inlineArrayHeld(t) || seen[t] {
		return false
	}

	seen[t] = true

	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == "_" || typeIsZeroLengthArray(field.Type()) {
			continue
		}

		if isTypeParamArray(field.Type()) || holdsTypeParamArray(field.Type(), seen) {
			return true
		}
	}

	return false
}

// typeParamValueAssign is golib's in-place copy for a location known only as a type argument, the member
// valueAssignMethod answers for a type parameter whose core type is an array. A type argument declares no member to call
// on the location, so the copy is a call that takes the location by ref, `assign(ref a[1], z)`, where a concrete
// array takes `a[1].Assign(z)`. The swap it replaces, `a[1] = z.ΔCopy();`, gave the row a new storage and left a pointer
// or a slice taken from it beforehand on the old one.
const typeParamValueAssign = "assign"

// typeParamValueSwap is golib's swap of two locations known only as a type argument: the C# swap for a type argument that
// owns no array storage, and an exchange of the elements for one that does, so that each array stays where it is.
const typeParamValueSwap = "swap"

// typeParamSwap renders a statement that swaps two locations which both take the in-place copy of a type parameter's value
// (`s[i], s[j] = s[j], s[i]`, `*p, *q = *q, *p`) as one call: `swap(ref s[i], ref s[j]);`. The tuple form
// needs two `ref` locals, two temporaries and two copies for it. Any other shape, a clause of a for statement included,
// keeps the tuple form.
func (v *Visitor) typeParamSwap(assignStmt *ast.AssignStmt, format FormattingContext) (string, bool) {
	if !v.assignIsPermutation || len(assignStmt.Lhs) != 2 || !format.useNewLine || !format.includeSemiColon || v.hoistedDecls == nil ||
		types.ExprString(assignStmt.Lhs[0]) != types.ExprString(assignStmt.Rhs[1]) {
		return "", false
	}

	targets := make([]string, 2)

	for i, lhs := range assignStmt.Lhs {
		if !v.valueAssignInPlace(assignStmt, lhs) || v.valueAssignMethodAt(lhs) != typeParamValueAssign {
			return "", false
		}

		starContext := DefaultStarExprContext()
		starContext.inLhsAssign = true
		indexContext := DefaultIndexExprContext()
		indexContext.isAssignmentTarget = true

		targets[i] = v.valueAssignTarget(lhs, v.info.TypeOf(lhs), v.convExpr(lhs, []ExprContext{indexContext, starContext}))
	}

	first, isFirst := v.headerStoreBox(assignStmt.Lhs[0])
	second, isSecond := v.headerStoreBox(assignStmt.Lhs[1])

	// Two pointers, `*p, *q = *q, *p`, that may be views of variables of another type (mayBeViewedTypeParam).
	if isFirst && isSecond {
		return fmt.Sprintf("%s(%s, %s);", v.golibCall(typeParamValueSwap), first, second), true
	}

	return fmt.Sprintf("%s(ref %s, ref %s);", v.golibCall(typeParamValueSwap), targets[0], targets[1]), true
}

// valueAssignOpen renders an in-place copy into target up to its source operand: `target.Assign(`, or
// `assign(ref target, ` for a type parameter's value, a function of golib's builtin (golibCall qualifies it beside a Go name). The caller writes the source and the `)`.
func (v *Visitor) valueAssignOpen(method, target string) string {
	if method == typeParamValueAssign {
		return v.golibCall(method) + "(ref " + target + ", "
	}

	return target + "." + method + "("
}

// valueAssignCall renders the whole in-place copy of source into target (valueAssignOpen).
func (v *Visitor) valueAssignCall(method, target, source string) string {
	return v.valueAssignOpen(method, target) + source + ")"
}

// valueAssignTarget is the rendered location an in-place copy is called on. `*p = R` for a pointer to an UNNAMED array
// calls golib's ж<array<T>> extension, `p.Assign(R)`, so a box over NATIVE memory stores through its element door
// (P5's C6: NativeArrayBox has no array<T> to hand out, and `p.Value` throws there by design); the rendering's
// `.Value` deref is dropped for it. Every other location keeps its rendering, and so does a pointer of a DEFINED type or
// of a type parameter that goes through ICorePointer: the extension is the box's, which neither is (`p.Value.Assign(R)`).
func (v *Visitor) valueAssignTarget(lhs ast.Expr, t types.Type, rendered string) string {
	star, isStar := ast.Unparen(lhs).(*ast.StarExpr)

	if !isStar || t == nil {
		return rendered
	}

	pointerType := v.info.TypeOf(star.X)

	if _, defined := types.Unalias(pointerType).(*types.Named); defined {
		return rendered
	}

	if _, core := v.unerasedCorePointerType(pointerType); core {
		return rendered
	}

	if _, unnamed := types.Unalias(t).(*types.Array); !unnamed {
		return rendered
	}

	if trimmed, ok := strings.CutSuffix(rendered, ".Value"); ok {
		return trimmed
	}

	return rendered
}

// valueAssignTempRoot names a temporary for an in-place operand after the variable its location is rooted at
// (`arrs[i]` -> arrs), so a tuple's temporaries read as the operands they stand for; `ᴛ` follows from getTempVarName.
func valueAssignTempRoot(lhs ast.Expr) string {
	for {
		switch e := lhs.(type) {
		case *ast.ParenExpr:
			lhs = e.X
		case *ast.IndexExpr:
			lhs = e.X
		case *ast.SelectorExpr:
			lhs = e.X
		case *ast.StarExpr:
			lhs = e.X
		case *ast.Ident:
			if e.Name != "_" {
				return strings.TrimPrefix(getSanitizedIdentifier(e.Name), "@")
			}

			return "val"
		default:
			return "val"
		}
	}
}

// declaresGoMethod reports whether t is (an alias of) a NAMED type declaring a method called name,
// with either receiver form.
func declaresGoMethod(t types.Type, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return false
	}

	for i := 0; i < named.NumMethods(); i++ {
		if named.Method(i).Name() == name {
			return true
		}
	}

	return false
}

// wrapperValueCloneAttr returns the `[GoValueClone("Value")] ` stamp for a DEFINED type over another
// named type whose underlying is a clone-needing STRUCT (`type IpMaskString IpAddressString`, whose
// underlying carries a `[16]byte`). Such a type is emitted as go2cs-gen's INHERITED wrapper — one
// `Value` member holding the underlying — so its whole deep copy is that member's, and the generator
// forwards `Clone()` to it. Empty for every other kind: a named ARRAY (or a wrapper over one) already
// carries a strongly-typed `Clone()` from the array templates, and nothing else needs one.
func wrapperValueCloneAttr(t types.Type) string {
	if t == nil {
		return ""
	}

	if _, isStruct := t.Underlying().(*types.Struct); !isStruct {
		return ""
	}

	// `type Over[T any] A[T]`: T can be an array, and A is stamped for it (structValueCloneFields asks the same).
	if !typeMayNeedValueClone(t) {
		return ""
	}

	return "[GoValueClone(\"Value\")] "
}

// exprReadsValueNeedingClone reports whether expr reads a CLONE-NEEDING value out of EXISTING
// storage — an ident, selector, index, or pointer-deref (after unwrapping parens) whose type is a
// fixed-size array or a struct carrying one (typeNeedsValueClone). Go copies such a value in full
// at every value transfer (range element, composite-literal element, return, channel send, append
// element), but the emitted `array<T>` / named-array wrapper is a struct over a shared T[] backing
// store, so a plain C# struct copy ALIASES — such a transfer must append the strongly-typed
// `.Clone()`. Only existing storage needs it: a composite literal, call result, or make/new
// expression is freshly constructed and reachable by no other name. (The ASSIGNMENT/var-decl forms
// of the same defect are handled by cloneValueCopy in visitAssignStmt.go.)
func (v *Visitor) exprReadsValueNeedingClone(expr ast.Expr) bool {
	for {
		paren, ok := expr.(*ast.ParenExpr)

		if !ok {
			break
		}

		expr = paren.X
	}

	switch e := expr.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
	case *ast.CallExpr:
		// A CONVERSION between clone-needing types (`[4]int(named)`, `N(arr)`, a struct to a struct of the same
		// layout) is the operand's value under another type: the converted `(array<nint>)n` hands n's backing over
		// through the wrapper's operator, so it reads existing storage exactly when its operand does
		// (DESIGN-array-reassign-in-place.md §8 N1). appendValueClone parenthesizes the cast it then clones.
		// So does one between generic structs, `other[E](x)`, whose type argument can own an array.
		if len(e.Args) != 1 || !v.callExprIsTypeConversion(e) || !typeMayNeedValueClone(v.getExprType(expr)) {
			return false
		}

		// A conversion with a type parameter over a struct copies by itself (structTypeParamConversion).
		if structTypeParamConverts(v.getExprType(expr), v.getExprType(e.Args[0])) {
			return false
		}

		// An inherited wrapper's operator with its base copies by itself: the value is copied once
		// (structConversionCopy.go).
		if conversionCopiedByWrapperOperator(v.getExprType(expr), v.getExprType(e.Args[0])) {
			return false
		}

		return v.exprReadsValueNeedingClone(e.Args[0])
	default:
		return false
	}

	// `*new(T)` reads a value no other name can reach: the zero value new just allocated.
	if star, isStar := expr.(*ast.StarExpr); isStar {
		if call, isCall := ast.Unparen(star.X).(*ast.CallExpr); isCall {
			if fun, isIdent := ast.Unparen(call.Fun).(*ast.Ident); isIdent {
				if builtin, isBuiltin := v.info.Uses[fun].(*types.Builtin); isBuiltin && builtin.Name() == "new" {
					return false
				}
			}
		}
	}

	// An inline array read as a value is a new array<T>, copied out of the struct (inlineArrayValueRead.go).
	if v.inlineArrayReadIsOwnCopy(expr) {
		return false
	}

	// The array load door answers a new array, copied from the memory (arrayPointerElementDoor.go).
	if v.arrayPointerLoadIsOwnCopy(expr) || v.nativeFieldArrayViewLoadIsOwnCopy(expr) || sliceArrayReadIsOwnCopy(expr) {
		return false
	}

	// A type parameter's value (or a generic struct holding one) is copied too, when its type argument can own array
	// storage: a generic body is compiled once for every type argument (valueCloneSuffix).
	return typeMayNeedValueClone(v.getExprType(expr))
}

// appendValueClone appends the strongly-typed `.Clone()` to an already-rendered value
// expression, WRAPPING it first when the rendering is prefixed by the unary deref operator.
// C# postfix binds tighter than unary, so a naked suffix on a `~`-prefixed rendering re-binds
// onto the operand instead of the dereferenced array — reflect InterfaceData's
// `return *(*[2]uintptr)(v.ptr)` emitted `~(ж<array<uintptr>>)(uintptr)(v.ptr).Clone()`, whose
// `.Clone()` reads the inner @unsafe.Pointer (CS1061), blocking the whole corpus through
// fmt→reflect. Mirrors the same precedence guard convStarExpr applies when IT appends the
// postfix `.Value` to a cast/deref rendering. Every other shape exprReadsValueNeedingClone
// admits (ident, selector, index, and the postfix `.Value` deref form) is already a C# primary
// expression, so this is byte-neutral everywhere the suffix was correct.
func appendValueClone(rendered string, valueType types.Type) string {
	suffix := valueCloneSuffix(valueType)

	if suffix == "" {
		return rendered
	}

	if strings.HasPrefix(rendered, PointerDerefOp) || renderedIsCast(rendered) {
		return fmt.Sprintf("(%s)%s", rendered, suffix)
	}

	return rendered + suffix
}

// interfaceOperandCopy gives an operand that an explicit conversion puts into an interface the copy Go makes of it, for
// the arms of convCallExpr that answer before its general path: a target written as an interface literal
// (`interface{}(x)`) and a source whose type is a type parameter (`Shower(x)`). Without it the interface shares the
// array of x. rendered is the operand alone, before the boxing or the adapter is put around it.
func (v *Visitor) interfaceOperandCopy(operand ast.Expr, rendered string) string {
	if !v.exprReadsValueNeedingClone(operand) || v.genericLocalMovesValue(operand) {
		return rendered
	}

	return appendValueClone(rendered, v.getExprType(operand))
}

// renderedIsCast reports whether rendered is a C# cast, `(T)x` or `(T)(x)`: its leading parenthesis closes before the
// end and an operand follows it. A postfix suffix binds tighter than a cast, so `(array<nint>)n.Clone()` would clone
// n under its own type; the conversion arm of exprReadsValueNeedingClone is the clone site that renders one. A
// parenthesized primary (`(x).Value`, `(a + b)`) is not a cast and is left alone.
func renderedIsCast(rendered string) bool {
	if !strings.HasPrefix(rendered, "(") {
		return false
	}

	depth := 0

	for i, r := range rendered {
		switch r {
		case '(':
			depth++
		case ')':
			depth--

			if depth == 0 {
				rest := rendered[i+1:]

				if rest == "" {
					return false
				}

				next := rest[0]

				return next == '(' || next == '@' || next == '_' || (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || next >= 0x80
			}
		}
	}

	return false
}

// appendRangeSnapshot appends the array RANGE-EXPRESSION copy (RangeSnapshotMethod) to an
// already-rendered array-valued expression, under the same precedence guard appendValueClone
// applies — C# postfix binds tighter than the unary deref operator, so a naked suffix on a
// `~`-prefixed rendering would re-bind onto the operand instead of the dereferenced array.
//
// This is deliberately NOT valueCloneSuffix's `.Clone()`, though the copy is the same one Go takes.
// A range snapshot cannot outlive its loop, which is what makes it Go's INLINE, stack-resident copy
// — zero mallocs, zero TotalAlloc — while `Clone()` mints a counted managed array because every
// OTHER array copy site (assignment, return, field, channel send) produces a value that does
// outlive the statement. golib's counter is the structural mirror of runtime.MemStats.Mallocs, so
// charging the range copy there would make it disagree with Go by construction; golib answers
// RangeSnapshotMethod out of a pooled buffer released when the loop ends.
func appendRangeSnapshot(rendered string) string {
	suffix := fmt.Sprintf(".%s()", RangeSnapshotMethod)

	if strings.HasPrefix(rendered, PointerDerefOp) {
		return fmt.Sprintf("(%s)%s", rendered, suffix)
	}

	return rendered + suffix
}

// appendValueCopy is appendRangeSnapshot for a type parameter's value: golib's ΔCopy.
func appendValueCopy(rendered string) string {
	suffix := fmt.Sprintf(".%s()", ValueCopyMethod)

	if strings.HasPrefix(rendered, PointerDerefOp) {
		return fmt.Sprintf("(%s)%s", rendered, suffix)
	}

	return rendered + suffix
}

// genericRangeUnobservable reports whether a range over a type parameter's value can iterate the value as it is: the
// operand is a local or parameter the body owns (genericLocalOwns), and every use of it inside the loop only reads it.
// Nothing else can write it there: an owned local is reachable by no other name, and a parameter or binding that kept
// the caller's storage did so only because nothing could write that storage while it was in use, the loop included
// (genericParamUnobservable, genericBindUnobservable).
func (v *Visitor) genericRangeUnobservable(rangeStmt *ast.RangeStmt) bool {
	ident, isIdent := ast.Unparen(rangeStmt.X).(*ast.Ident)

	if !isIdent || !v.genericLocalOwns(ident) {
		return false
	}

	obj := v.info.ObjectOf(ident)
	var stack []ast.Node
	observable := false

	ast.Inspect(rangeStmt.Body, func(n ast.Node) bool {
		if observable {
			return false
		}

		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if node, isIdent := n.(*ast.Ident); isIdent && v.info.Uses[node] == obj && !v.genericUseReads(node, stack) {
			observable = true
		}

		stack = append(stack, n)

		return !observable
	})

	return !observable
}

// withValueCloneArgs flags every POSITIONAL composite-literal element that reads a CLONE-NEEDING
// value out of existing storage for the `.Clone()` suffix (CallExprContext.cloneArrayArg — Go
// copies the value into the composite's slot, and the emitted struct copy would alias its
// backing). Allocates the context when nil and a flag is needed, matching the nil-context
// defaults convExprList assumes (u8 string literals stay allowed). Keyed elements clone in
// convKeyValueExpr instead.
//
// lit, when given, is the composite the elements belong to: a generic body's own local boxed into an interface element
// takes no copy (genericLocalOwnsValue).
func (v *Visitor) withValueCloneArgs(elts []ast.Expr, context *CallExprContext, lit ...*ast.CompositeLit) *CallExprContext {
	for i, elt := range elts {
		if _, isKeyed := elt.(*ast.KeyValueExpr); isKeyed {
			continue
		}

		if !v.exprReadsValueNeedingClone(elt) {
			continue
		}

		if len(lit) == 1 && v.genericLocalMovesValue(elt) {
			if target := compositeElementType(v.info.TypeOf(lit[0]), lit[0], elt, nil); target != nil {
				if isIface, _ := isInterface(target); isIface && !typeIsTypeParam(target) {
					continue
				}
			}
		}

		if context == nil {
			context = DefaultCallExprContext()

			for j := range elts {
				context.u8StringArgOK[j] = true
			}
		}

		if context.cloneArrayArg == nil {
			context.cloneArrayArg = make(map[int]bool)
		}

		context.cloneArrayArg[i] = true
	}

	return context
}

// methodValueReceiverCopyType is the type of the receiver a VALUE method value saves when that value is
// clone-needing (an array, or a struct carrying one): Go copies the receiver when the method value is
// evaluated, and the emitted saved receiver is a C# struct copy that shares the arrays, so a later write
// to the source reached the call (`f := a.First; a.Arr[0] = 10; f()` read 10 where Go reads the saved 1).
// It is the receiver EXPRESSION's value type, the pointee for Go's implicit deref (`pa.First` saves
// `*pa`), and the embedding struct for a promoted method, whose copy carries the embedded one. Nil for a
// pointer or interface receiver, which save an address or an interface value, and for every type a
// struct copy copies completely.
func (v *Visitor) methodValueReceiverCopyType(selectorExpr *ast.SelectorExpr) types.Type {
	if selectorExpr == nil {
		return nil
	}

	sel := v.info.Selections[selectorExpr]

	if sel == nil || sel.Kind() != types.MethodVal {
		return nil
	}

	if copyType := v.typeParamReceiverCopyType(selectorExpr); copyType != nil {
		return copyType
	}

	method, ok := sel.Obj().(*types.Func)

	if !ok {
		return nil
	}

	recv := method.Type().(*types.Signature).Recv()

	if recv == nil || types.IsInterface(recv.Type()) {
		return nil
	}

	if _, isPtr := types.Unalias(recv.Type()).(*types.Pointer); isPtr {
		return nil
	}

	valueType := v.getExprType(selectorExpr.X)

	if valueType == nil {
		return nil
	}

	if ptr, isPtr := types.Unalias(valueType).Underlying().(*types.Pointer); isPtr {
		valueType = ptr.Elem()
	}

	if !typeMayNeedValueClone(valueType) {
		return nil
	}

	return valueType
}

// methodValueReceiverCopy appends Go's receiver copy to a method value's saved-receiver initializer when
// the receiver is clone-needing (methodValueReceiverCopyType); every other initializer is returned as is.
//
// Through a witnessed type parameter the receiver takes ValueReceiverMethod: the copy, for a type argument that holds an
// array, and Go's nil check, for one that is an interface. A pointer-method parameter (`PT` erased to its box) is
// neither.
func (v *Visitor) methodValueReceiverCopy(selectorExpr *ast.SelectorExpr, saved string) string {
	if v.shapeWitnessReceiverCall(selectorExpr.X) != "" {
		if typeParam, ok := types.Unalias(v.getExprType(selectorExpr.X)).(*types.TypeParam); ok {
			if _, erased := pointerMethodCore(typeParam); erased {
				return saved
			}
		}

		if strings.HasPrefix(saved, PointerDerefOp) || renderedIsCast(saved) {
			saved = "(" + saved + ")"
		}

		return fmt.Sprintf("%s.%s()", saved, ValueReceiverMethod)
	}

	if copyType := v.methodValueReceiverCopyType(selectorExpr); copyType != nil {
		return appendValueClone(saved, copyType)
	}

	return saved
}

// deferGoReceiverCopy appends Go's receiver copy to the receiver a defer or go statement saves for a value
// method (`defer s.Show()`, its `ᴛ0` eager argument) when that receiver is clone-needing: the saved C#
// struct copy shared the arrays, so `s.Arr[0] = 9` after the defer reached the deferred call.
//
// A method promoted through a pointer (`defer pv.show()`, pv a *AV embedding AC) renders over the box, which has the
// promoted method but no ΔClone, so the copy is taken of the dereferenced struct: `(~pvʗ1).ΔClone()`.
//
// A method promoted from another package's struct is called on that struct (crossPackagePromotedReceiver), so the receiver
// saved is `rʗ1.Time` and the copy is one of its type. The outer struct's clone was put on it, which `time.Time` has not
// (CS1061 for `defer r.Year()` over `struct{ id [2]int; time.Time }`).
func (v *Visitor) deferGoReceiverCopy(call *ast.CallExpr, recvArg string) string {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	// The callee's own rendering has a type parameter's copy already (convSelectorExpr, deferGoCallSelector).
	if !ok || v.methodValueReceiverCopyType(selectorExpr) == nil || strings.HasSuffix(recvArg, "."+ValueCopyMethod+"()") {
		return recvArg
	}

	if path := v.crossPackagePromotedPath(selectorExpr); len(path) > 0 {
		return appendValueClone(recvArg, promotionDeref(path[len(path)-1].Type()))
	}

	if selection := v.info.Selections[selectorExpr]; selection != nil && len(selection.Index()) > 1 {
		if _, isPtr := types.Unalias(v.getExprType(selectorExpr.X)).Underlying().(*types.Pointer); isPtr && v.pointerExprRendersAsBox(selectorExpr.X) {
			recvArg = fmt.Sprintf("(%s%s)", PointerDerefOp, recvArg)
		}
	}

	return v.methodValueReceiverCopy(selectorExpr, recvArg)
}

// deferGoReceiverNeedsCopy reports whether a deferred or spawned call's receiver is a value Go copies at the statement
// and C# must clone (methodValueReceiverCopyType): its capture copy (`var sʗ1 = s;`) shares the arrays, so the
// receiver takes the `ᴛ0` snapshot, which carries the clone.
func (v *Visitor) deferGoReceiverNeedsCopy(call *ast.CallExpr) bool {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	return ok && v.methodValueReceiverCopyType(selectorExpr) != nil
}

// typeParamReceiverCopyType is the type of the value a constraint's method is selected on, `x.show` with x of a type
// parameter T, where that value can hold an array: C# boxes it for the method group, and the box shares the array with x.
// Nil for every other selector, and for a type parameter that is erased to a pointer.
func (v *Visitor) typeParamReceiverCopyType(selectorExpr *ast.SelectorExpr) types.Type {
	if selection := v.info.Selections[selectorExpr]; selection == nil || selection.Kind() != types.MethodVal {
		return nil
	}

	typeParam, isTypeParam := types.Unalias(v.getExprType(selectorExpr.X)).(*types.TypeParam)

	if !isTypeParam || !typeMayNeedValueClone(typeParam) || !v.exprReadsValueNeedingClone(selectorExpr.X) {
		return nil
	}

	if _, erased := pointerMethodCore(typeParam); erased {
		return nil
	}

	return typeParam
}

// deferGoTypeParamThunkReceiver reports whether a deferred or spawned call selects a constraint's method on a type
// parameter's value that can hold an array (typeParamReceiverCopyType), and is written as a thunk: the thunk would read the
// value when it runs, through a capture copy that shares the array, so the receiver takes the `ᴛ0` snapshot.
func (v *Visitor) deferGoTypeParamThunkReceiver(call *ast.CallExpr, thunk bool) bool {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	return ok && thunk && v.typeParamReceiverCopyType(selectorExpr) != nil
}

// pointerExprRendersAsBox reports whether a pointer-typed expression renders as its ж box, so a value method or a
// value copy needs the dereference: every pointer expression except a deref-aliased pointer parameter or pointer
// receiver, which renders as its value alias. Object identity, not name: a pointer local shadowing the receiver name
// renders as its box (identResolvesToReceiver).
func (v *Visitor) pointerExprRendersAsBox(x ast.Expr) bool {
	ident, isIdent := x.(*ast.Ident)

	if !isIdent {
		return true
	}

	if v.identIsParameter(ident) {
		return false
	}

	if isPtrRecv, recvName := v.isPointerReceiver(); isPtrRecv && v.identResolvesToReceiver(ident, recvName) {
		return false
	}

	return true
}

// typeSwitchBindingCopy appends Go's value copy to a single-type type-switch binding's rendered name when
// the clause's implicit variable is clone-needing (a type parameter's value included: `case T:` takes `v.ΔCopy()`)
// and the clause body reads it; every other binding is returned as is.
func (v *Visitor) typeSwitchBindingCopy(caseClause *ast.CaseClause, bound string) string {
	implicitVar, ok := v.info.Implicits[caseClause].(*types.Var)

	if !ok || valueCloneSuffix(implicitVar.Type()) == "" {
		return bound
	}

	used := false

	for _, stmt := range caseClause.Body {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if ident, ok := n.(*ast.Ident); ok && v.info.Uses[ident] == implicitVar {
				used = true
			}

			return !used
		})
	}

	if !used {
		return bound
	}

	return appendValueClone(bound, implicitVar.Type())
}

// typeMayNeedValueClone is typeNeedsValueClone for a GENERIC declaration's field, whose type can be a type parameter:
// such a field holds an array, or a struct holding one, whenever its type argument does (`type Box[T any] struct{ V T }`
// as Box[[2]int]), so the generic struct carries a Clone() for every instantiation and copies the field through golib's
// GoValueAssign.Copy, which clones exactly the type arguments that need it. A type parameter whose constraint admits no
// array and no struct (`~int | ~string`) needs nothing, and a struct is walked for such a field as for an array.
func typeMayNeedValueClone(t types.Type) bool {
	return typeMayNeedValueCloneSeen(t, map[types.Type]bool{}, false)
}

// anyArgument reads every type parameter as an unconstrained one, but for one that is erased to a pointer.
func typeMayNeedValueCloneSeen(t types.Type, seen map[types.Type]bool, anyArgument bool) bool {
	if t == nil {
		return false
	}

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		if anyArgument {
			_, erased := pointerCoreConstraint(typeParam)
			return !erased
		}

		return constraintAdmitsCloneNeeding(typeParam.Constraint(), map[types.Type]bool{})
	}

	if typeNeedsValueClone(t) {
		return true
	}

	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || inlineArrayHeld(t) || seen[t] {
		return false
	}

	seen[t] = true

	for i := range structType.NumFields() {
		field := structType.Field(i)

		if field.Name() == "_" || typeIsZeroLengthArray(field.Type()) {
			continue
		}

		if typeMayNeedValueCloneSeen(field.Type(), seen, anyArgument) {
			return true
		}
	}

	return false
}

// constraintAdmitsCloneNeeding reports whether a type parameter's constraint lets its type argument be an array or a
// struct: any constraint without type terms does (a method set constrains no shape), and one with terms does when a term
// is such a type, or another type parameter or interface whose own terms admit one.
func constraintAdmitsCloneNeeding(constraint types.Type, seen map[types.Type]bool) bool {
	if constraint == nil || seen[constraint] {
		return false
	}

	seen[constraint] = true

	// The set ends a cycle and holds no answers: a constraint can reach one interface twice, itself and through another it
	// embeds, and the second time has the answer of the first.
	defer delete(seen, constraint)

	iface, isIface := constraint.Underlying().(*types.Interface)

	if !isIface {
		return termAdmitsCloneNeeding(constraint, seen)
	}

	if iface.NumEmbeddeds() == 0 {
		return true
	}

	restricted := false

	for i := range iface.NumEmbeddeds() {
		embedded := iface.EmbeddedType(i)

		switch e := embedded.(type) {
		case *types.Union:
			restricted = true

			for j := range e.Len() {
				if termAdmitsCloneNeeding(e.Term(j).Type(), seen) {
					return true
				}
			}
		default:
			if _, embeddedIface := embedded.Underlying().(*types.Interface); embeddedIface {
				if !constraintAdmitsCloneNeeding(embedded, seen) {
					restricted = true
				}

				continue
			}

			restricted = true

			if termAdmitsCloneNeeding(embedded, seen) {
				return true
			}
		}
	}

	return !restricted
}

func termAdmitsCloneNeeding(term types.Type, seen map[types.Type]bool) bool {
	switch term.Underlying().(type) {
	case *types.Array, *types.Struct:
		return true
	case *types.Interface:
		return constraintAdmitsCloneNeeding(term, seen)
	}

	if typeParam, isTypeParam := types.Unalias(term).(*types.TypeParam); isTypeParam {
		return constraintAdmitsCloneNeeding(typeParam.Constraint(), seen)
	}

	return false
}

// paramNeedsEntryCopy reports whether a value parameter (or value receiver) of type t copies its argument on entry, as
// Go's call does: an array, or a struct holding one (typeNeedsValueClone), and inside a generic declaration a type
// parameter whose type argument can be one, or a generic struct holding such a type parameter (typeMayNeedValueClone).
// A generic body is compiled once for every type argument, so the call cannot know to clone; the callee's entry copy
// is golib's ΔCopy, which clones exactly the type arguments that own array storage and is the plain value otherwise.
func paramNeedsEntryCopy(t types.Type) bool {
	return typeMayNeedValueClone(t)
}

// tupleIsPermutation reports whether a tuple assignment only rearranges its own operands (`a, b = b, a`,
// `s[i], s[j] = s[j], s[i]`): every right operand is one of the left operands, spelled the same, each used once, and
// none calls anything. After it each value is held in exactly one place, as before, so no copy is needed for the
// values to stay unshared.
func tupleIsPermutation(lhsExprs, rhsExprs []ast.Expr) bool {
	if len(lhsExprs) < 2 || len(lhsExprs) != len(rhsExprs) {
		return false
	}

	remaining := make(map[string]int, len(lhsExprs))

	for _, lhs := range lhsExprs {
		if exprCallsAnything(lhs) {
			return false
		}

		remaining[types.ExprString(lhs)]++
	}

	for _, rhs := range rhsExprs {
		key := types.ExprString(rhs)

		if remaining[key] == 0 || exprCallsAnything(rhs) {
			return false
		}

		remaining[key]--
	}

	return true
}

func exprCallsAnything(expr ast.Expr) bool {
	calls := false

	ast.Inspect(expr, func(n ast.Node) bool {
		if _, isCall := n.(*ast.CallExpr); isCall {
			calls = true
		}

		return !calls
	})

	return calls
}

// genericLocalOwnsValue reports whether expr is a generic body's own local variable or parameter of a type-parameter
// type (or a generic struct holding one) that nothing else can reach: its address is never taken (no heap box) and no
// function literal captures it. Every binding of such a variable is a copy (a parameter's entry copy, a bind's ΔCopy),
// so it holds storage of its own. A return hands that storage to the caller and needs no copy.
func (v *Visitor) genericLocalOwnsValue(expr ast.Expr) bool {
	return v.genericLocalOwns(expr)
}

// anyExprReadsLocal reports whether one of exprs reads the variable that local, an identifier, names.
func (v *Visitor) anyExprReadsLocal(exprs []ast.Expr, local ast.Expr) bool {
	ident, isIdent := ast.Unparen(local).(*ast.Ident)

	if !isIdent {
		return false
	}

	obj := v.info.ObjectOf(ident)
	reads := false

	for _, expr := range exprs {
		ast.Inspect(expr, func(n ast.Node) bool {
			if other, isOther := n.(*ast.Ident); isOther && obj != nil && v.info.Uses[other] == obj {
				reads = true
			}

			return !reads
		})
	}

	return reads
}

// genericLocalMovesValue reports whether expr is such a local (genericLocalOwnsValue) read for the last time: nothing
// after it in the function reads the local again, and no loop or goto can bring control back to it. Its storage then
// moves to the new name (another owned local, or an interface) and needs no copy. A local still read afterwards keeps
// the copy: both names would share one array, and either can reach code that writes it (`b := a; b[0] = 9` under
// `T ~[2]int`, or `sink = x; return x` to a caller that writes the result). So does one that the same assignment
// writes in place (assignWritesInPlace), and a named result, which a bare return or a recovered panic hands to the caller.
func (v *Visitor) genericLocalMovesValue(expr ast.Expr) bool {
	if !v.genericLocalOwns(expr) {
		return false
	}

	ident := ast.Unparen(expr).(*ast.Ident)
	obj := v.info.ObjectOf(ident)

	if local, isVar := obj.(*types.Var); isVar && local.Kind() == types.ResultVar {
		return false
	}

	last := true

	ast.Inspect(v.currentFuncDecl.Body, func(n ast.Node) bool {
		if !last || n == nil {
			return false
		}

		switch node := n.(type) {
		case *ast.Ident:
			if node != ident && node.Pos() > ident.Pos() && v.info.Uses[node] == obj {
				last = false
			}
		case *ast.AssignStmt:
			if v.assignWritesInPlace(node, ident, obj) {
				last = false
			}
		case *ast.BranchStmt:
			if node.Tok == token.GOTO {
				last = false
			}
		case *ast.ForStmt:
			// A loop around the read that does not declare the local in its body runs the read again. A for-clause
			// variable lives across iterations, and the post statement writes it after the read (`prev = b` under
			// `for b := start; b[0] < 3; b[0]++`).
			if node.Pos() <= ident.Pos() && ident.End() <= node.End() && !(node.Body.Pos() <= obj.Pos() && obj.Pos() < node.Body.End()) {
				last = false
			}
		case *ast.RangeStmt:
			// A loop around the read that does not also hold the declaration runs the read again; a range variable is
			// bound anew each iteration.
			if node.Pos() <= ident.Pos() && ident.End() <= node.End() && !(node.Pos() <= obj.Pos() && obj.Pos() < node.End()) {
				last = false
			}
		}

		return last
	})

	return last
}

// assignWritesInPlace reports whether assign reads obj at read, on its right, and writes the storage obj has on its left:
// an element or a field of it (`o[0], q = 9, o`), or the whole of it when its type is assigned in place
// (valueAssignMethod: `o, q = q, o`, with `P ~[3]int`). The stores run one after the other when every value has been
// read, so a value that still shares that storage would be read after it is written. `o = o` alone changes nothing.
func (v *Visitor) assignWritesInPlace(assign *ast.AssignStmt, read *ast.Ident, obj types.Object) bool {
	if len(assign.Rhs) == 0 || read.Pos() < assign.Rhs[0].Pos() || read.End() > assign.Rhs[len(assign.Rhs)-1].End() {
		return false
	}

	if len(assign.Lhs) == 1 && ast.Unparen(assign.Rhs[0]) == read {
		if whole, isIdent := ast.Unparen(assign.Lhs[0]).(*ast.Ident); isIdent && v.info.Uses[whole] == obj {
			return false
		}
	}

	for _, target := range assign.Lhs {
		whole := true
		root := ast.Unparen(target)

		for root != nil {
			if index, isIndex := root.(*ast.IndexExpr); isIndex {
				root, whole = ast.Unparen(index.X), false
			} else if selector, isSelector := root.(*ast.SelectorExpr); isSelector {
				root, whole = ast.Unparen(selector.X), false
			} else {
				break
			}
		}

		if ident, isIdent := root.(*ast.Ident); isIdent && v.info.Uses[ident] == obj && (!whole || valueAssignMethod(obj.Type()) != "") {
			return true
		}
	}

	return false
}

func (v *Visitor) genericLocalOwns(expr ast.Expr) bool {
	ident, isIdent := ast.Unparen(expr).(*ast.Ident)

	if !isIdent || ident.Name == "_" {
		return false
	}

	obj, isVar := v.info.ObjectOf(ident).(*types.Var)

	if !isVar || obj.IsField() || obj.Pkg() == nil || obj.Parent() == obj.Pkg().Scope() {
		return false
	}

	if typeNeedsValueClone(obj.Type()) || !typeMayNeedValueClone(obj.Type()) {
		return false
	}

	if v.isHeapBoxedExpr(ident) || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return false
	}

	if v.genericLocalBoundShared(obj, v.currentFuncDecl.Body) {
		return false
	}

	// A slice of the local (`s := t[:]`, under `T ~[2]int`) names its storage with no box to show for it.
	if v.variableKept(obj) {
		return false
	}

	captured := false

	ast.Inspect(v.currentFuncDecl.Body, func(n ast.Node) bool {
		if captured {
			return false
		}

		lit, isLit := n.(*ast.FuncLit)

		if !isLit || (obj.Pos() >= lit.Pos() && obj.Pos() < lit.End()) {
			return true
		}

		ast.Inspect(lit.Body, func(inner ast.Node) bool {
			if use, isUse := inner.(*ast.Ident); isUse && v.info.Uses[use] == obj {
				captured = true
			}

			return !captured
		})

		return !captured
	})

	return !captured
}

// genericLocalBoundShared reports whether a binding of obj takes no copy of its own and leaves it sharing the
// source's array: a type assertion (`v := a.(T)`, `v, ok := a.(T)`). Concrete code clones such a value where it is
// handed on (`return v.Clone()`). A type switch clause variable is copied where the clause binds it
// (typeSwitchBindingCopy), as concrete code copies it, so it is owned, and so is a comma-ok map read (commaOkValueCopy).
func (v *Visitor) genericLocalBoundShared(obj *types.Var, body *ast.BlockStmt) bool {
	shared := false

	sharesSource := func(rhs ast.Expr) bool {
		_, isAssert := ast.Unparen(rhs).(*ast.TypeAssertExpr)
		return isAssert
	}

	binds := func(lhs []ast.Expr, rhs []ast.Expr) {
		for k, target := range lhs {
			ident, isIdent := ast.Unparen(target).(*ast.Ident)

			if !isIdent || v.info.ObjectOf(ident) != obj {
				continue
			}

			if len(rhs) == 1 && len(lhs) == 2 && sharesSource(rhs[0]) {
				shared = true
			} else if len(rhs) == len(lhs) && sharesSource(rhs[k]) {
				shared = true
			}
		}
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if shared {
			return false
		}

		switch node := n.(type) {
		case *ast.AssignStmt:
			binds(node.Lhs, node.Rhs)
		case *ast.ValueSpec:
			lhs := make([]ast.Expr, len(node.Names))

			for k, name := range node.Names {
				lhs[k] = name
			}

			binds(lhs, node.Values)
		}

		return !shared
	})

	return shared
}

// commaOkValueCopy gives a comma-ok map read, rendered as `m[k, ꟷ]`, a value of its own where the element type is an array,
// a struct holding one, or a type parameter that may be either: `var (v, ok) = m[k, ꟷ].ΔCopy();`. The read is declared by a
// C# deconstruction, which has no place for the `.Clone()` that `v := m[k]` takes on its right side, so v was the map's
// own array, and a write to v changed the map. No copy where nothing receives the value (`_, ok := m[k]`), where the
// statement copies it into existing storage itself (`v, ok = m[k]`), or where a generic body cannot observe it.
func (v *Visitor) commaOkValueCopy(elem types.Type, context IndexExprContext, read string) string {
	if context.commaOkInPlace || !typeMayNeedValueClone(elem) {
		return read
	}

	if target := context.commaOkTarget; target != nil {
		if ident, isIdent := ast.Unparen(target).(*ast.Ident); isIdent && ident.Name == "_" || v.genericBindUnobservable(target, token.NoPos) {
			return read
		}
	}

	return read + "." + ValueCopyMethod + "()"
}

func typeIsTypeParam(t types.Type) bool {
	_, is := types.Unalias(t).(*types.TypeParam)
	return is
}

// Copies nothing can observe (COORD 2026-11-30T23:03:27Z, condition 2). Inside a generic body the only code that can
// write into a type parameter's array is code outside it: a call (a callback, or any function the storage is reachable
// from), another goroutine (synchronized through a channel operation), or an element write through an array core type.
// A rebinding (`x = y`, `s[i] = y`) replaces a value and never writes into the one it replaced. So a value that is only
// read, compared or passed on, and that nothing can write while it is in use, is the same value with or without the
// copy, and keeps Go's line.

// genericParamOnlyRead reports whether a value parameter of a type-parameter type is only read or compared in body: it
// is never written, its address is never taken, no function literal captures it, and every use reads it (genericUseReads).
// Such a parameter takes no entry copy. param is the parameter's *types.Var or its declaring *ast.Ident. literal says that
// body is a function literal's: its argument can be a variable of the enclosing function, which body can write.
func (v *Visitor) genericParamOnlyRead(param any, body *ast.BlockStmt, literal bool) bool {
	var obj *types.Var

	switch p := param.(type) {
	case *types.Var:
		obj = p
	case *ast.Ident:
		obj, _ = v.info.Defs[p].(*types.Var)
	}

	if obj == nil || body == nil || typeNeedsValueClone(obj.Type()) || !typeMayNeedValueClone(obj.Type()) {
		return false
	}

	uses, ok := v.genericValueUses(obj, body, nil)

	return ok && v.genericParamUnobservable(body, uses, literal)
}

// genericParamUnobservable reports whether nothing can write a parameter's array while body still reads it. The
// parameter holds the caller's storage (the caller passes it as it is, since the callee copies), so code that writes
// that storage before the last read would show through: Go reads its own copy. Within the read window
// (genericReadWindow), a call that can run code, a goroutine start, a channel operation, or a store whose target is not
// rooted in one of the body's own locals refuses. The call that takes the last read as an argument runs after that
// read (when no later argument runs code), and the stores of an assignment holding it on its right-hand side happen
// after it, so neither does. A function literal's parameter may hold the storage of a variable the literal captures, so
// it takes a bound local's rule for the stores (genericWindowNodeWrites).
func (v *Visitor) genericParamUnobservable(body *ast.BlockStmt, uses []*ast.Ident, literal bool) bool {
	window, ok := v.genericReadWindow(body, uses, nil)

	if !ok {
		return false
	}

	if window.lastUse == token.NoPos {
		return true
	}

	observable := false

	ast.Inspect(body, func(n ast.Node) bool {
		if observable || n == nil || n.Pos() >= window.end {
			return false
		}

		// A function literal's body runs when it is called, and the call is what the window weighs.
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		// A node running past the window acts after it: a call around the exempt one, or the store taking its result.
		if n.End() > window.end {
			return true
		}

		observable = v.genericWindowNodeWrites(n, window, literal)

		return !observable
	})

	return !observable
}

// readWindow is the span of a generic body in which code can still change what a value's reads see.
type readWindow struct {
	lastUse  token.Pos
	end      token.Pos
	extended bool          // a loop around a use carries the window past the last use's statement
	stmt     ast.Node      // the statement holding the last use
	exempt   *ast.CallExpr // the call reading the last use in an operand, when no operand after it runs code
}

// genericReadWindow returns the read window of a value with the given uses: from its binding (the caller's entry, for
// a parameter) to the end of the statement holding its last use, and to the end of any loop holding a use (a loop
// around bound, the binding, rebinds it, so it does not extend the window: loopRebinds). The whole statement counts, not just the
// code before the read: in `pick(x, mut())` the later argument runs before pick's body takes its entry copy, and in
// `a, b = x, f()` the operand hoist evaluates f() first. An if, switch or case clause counts only its header. A body
// holding a goto has no such span (ok false): control can come back to a read.
func (v *Visitor) genericReadWindow(body *ast.BlockStmt, uses []*ast.Ident, bound types.Object) (readWindow, bool) {
	var window readWindow
	var last *ast.Ident

	for _, use := range uses {
		if use.Pos() > window.lastUse {
			window.lastUse = use.Pos()
			last = use
		}
	}

	if last == nil {
		return window, true
	}

	// Each use's ancestors, found by identity rather than by position: the range-over-func lowering writes statements
	// at positions overlapping the loop's own (rangeFuncLowering.go), so a span does not say what holds a use.
	isUse := map[*ast.Ident]bool{}

	for _, use := range uses {
		isUse[use] = true
	}

	paths := map[*ast.Ident][]ast.Node{}
	var stack []ast.Node
	hasGoto := false

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if branch, isBranch := n.(*ast.BranchStmt); isBranch && branch.Tok == token.GOTO {
			hasGoto = true
		}

		if ident, isIdent := n.(*ast.Ident); isIdent && isUse[ident] {
			paths[ident] = append([]ast.Node{}, stack...)
		}

		stack = append(stack, n)

		return true
	})

	if hasGoto {
		return window, false
	}

	// childOn answers the node below path[k] on the way to use.
	childOn := func(path []ast.Node, k int, use *ast.Ident) ast.Node {
		if k+1 < len(path) {
			return path[k+1]
		}

		return use
	}

	path := paths[last]
	stmtIndex := -1

	for k := len(path) - 1; k >= 0 && stmtIndex < 0; k-- {
		if stmt, isStmt := path[k].(ast.Stmt); isStmt {
			if _, isBlock := stmt.(*ast.BlockStmt); !isBlock {
				window.stmt, stmtIndex = stmt, k
			}
		}
	}

	if window.stmt == nil {
		return window, false
	}

	rangeOnce := false

	switch stmt := window.stmt.(type) {
	case *ast.IfStmt:
		window.end = stmt.Body.Lbrace
	case *ast.SwitchStmt:
		window.end = stmt.Body.Lbrace
	case *ast.TypeSwitchStmt:
		window.end = stmt.Body.Lbrace
	case *ast.CaseClause:
		window.end = stmt.Colon
	case *ast.CommClause:
		window.end = stmt.Colon
	case *ast.RangeStmt:
		window.end = stmt.End()

		if rangeOperandOnce(stmt, childOn(path, stmtIndex, last)) {
			window.end, rangeOnce = stmt.Body.Lbrace, true
		}
	default:
		window.end = stmt.End()
	}

	stmtEnd := window.end

	// A loop holding a use carries the window to its end, unless the use is in the part that runs once before the
	// first iteration (a for-clause init, a range operand that runs code), or the loop holds bound.
	for _, use := range uses {
		usePath := paths[use]

		for k, n := range usePath {
			child := childOn(usePath, k, use)

			switch node := n.(type) {
			case *ast.ForStmt:
				if node.Init != nil && child == node.Init {
					continue
				}
			case *ast.RangeStmt:
				if rangeOperandOnce(node, child) {
					continue
				}
			default:
				continue
			}

			if bound != nil && loopRebinds(n, bound.Pos()) {
				continue
			}

			if n.End() > window.end {
				window.end = n.End()
			}
		}
	}

	window.extended = window.end != stmtEnd

	if _, isLoop := window.stmt.(*ast.ForStmt); isLoop {
		window.extended = true
	} else if _, isRange := window.stmt.(*ast.RangeStmt); isRange && !rangeOnce {
		window.extended = true
	}

	if window.extended {
		return window, true
	}

	// The call whose operand (its method receiver, or an argument) reads the last use, with no code-running operand
	// after it, runs its body after the read: it copies at entry, and what follows it cannot reach the value again.
	for k := len(path) - 1; k > stmtIndex && window.exempt == nil; k-- {
		call, isCall := path[k].(*ast.CallExpr)

		if !isCall {
			continue
		}

		operands := append([]ast.Expr{}, call.Args...)
		onPath := childOn(path, k, last)

		if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel {
			if selection := v.info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
				operands = append([]ast.Expr{sel.X}, operands...)

				if onPath == sel {
					onPath = childOn(path, k+1, last)
				}
			}
		}

		for j, operand := range operands {
			if operand != onPath || exprRunsCode(operand) {
				continue
			}

			runsCode := false

			for _, later := range operands[j+1:] {
				if exprRunsCode(later) {
					runsCode = true
				}
			}

			if !runsCode {
				window.exempt = call
				window.end = call.End()
			}
		}
	}

	return window, true
}

// rangeOperandOnce reports whether child, the node holding a use below a range statement, is the statement's operand
// and that operand runs code (`range n.Path()`): Go evaluates it once, before the first iteration, and the loop ranges
// over its result, so the body cannot read the value through it. An operand that only reads (`range t`, `range t.arr`)
// is read as the loop runs.
func rangeOperandOnce(stmt *ast.RangeStmt, child ast.Node) bool {
	return child == stmt.X && exprRunsCode(stmt.X)
}

// exprRunsCode reports whether evaluating expr can run code other than its own reads: a call (a conversion included,
// to keep it simple) or a channel receive.
func exprRunsCode(expr ast.Expr) bool {
	runs := false

	ast.Inspect(expr, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			runs = true
		case *ast.UnaryExpr:
			if node.Op == token.ARROW {
				runs = true
			}
		}

		return !runs
	})

	return runs
}

// genericWindowNodeWrites reports whether n, a node inside a read window, can write storage the value's reads see.
// typeParamElements adds the rule of a bound local, and of a function literal's parameter: an element write through a type
// parameter's array core, or a value assigned in place, may write the very array the value came from, even when the store
// is rooted in a local.
func (v *Visitor) genericWindowNodeWrites(n ast.Node, window readWindow, typeParamElements bool) bool {
	storeWrites := func(target ast.Expr) bool {
		if target == nil {
			return false
		}

		if !v.storeRootedInOwnLocal(target) {
			return true
		}

		if typeParamElements && v.storesInTypeParamArray(target) {
			return true
		}

		// An assignment made in place (valueAssignMethod) writes the storage its variable has, which a local bound from
		// that variable shares while its copy is left out: `o := x; x = y`, with x a generic struct.
		return typeParamElements && v.valueAssignMethodAt(target) != ""
	}

	switch node := n.(type) {
	case *ast.CallExpr:
		return !v.callCannotWrite(node) && node != window.exempt
	case *ast.SendStmt, *ast.SelectStmt, *ast.GoStmt:
		return true
	case *ast.UnaryExpr:
		return node.Op == token.ARROW
	case *ast.AssignStmt:
		// The stores happen after the right-hand side is read; the last read may be there.
		if !window.extended && len(node.Rhs) > 0 && node.Rhs[0].Pos() <= window.lastUse && window.lastUse < node.Rhs[len(node.Rhs)-1].End() {
			return false
		}

		for _, target := range node.Lhs {
			if storeWrites(target) {
				return true
			}
		}
	case *ast.IncDecStmt:
		return storeWrites(node.X)
	case *ast.RangeStmt:
		// A range over a channel receives from it, and what another goroutine wrote before it sent or closed is seen then.
		if rangesOverChannel(v.getExprType(node.X)) {
			return true
		}

		if node.Tok == token.ASSIGN {
			return storeWrites(node.Key) || storeWrites(node.Value)
		}
	}

	return false
}

// storesInTypeParamArray reports whether a store into target writes inside a type parameter's array, at any step of the way
// down: `x[0] = 7`, `x[0][1] = 7` with `E ~[2][2]int`, `x.V[0].n = 7`.
func (v *Visitor) storesInTypeParamArray(target ast.Expr) bool {
	for {
		switch t := ast.Unparen(target).(type) {
		case *ast.IndexExpr:
			if typeIsTypeParam(v.getExprType(t.X)) {
				return true
			}

			target = t.X
		case *ast.SelectorExpr:
			target = t.X
		default:
			return false
		}
	}
}

// rangesOverChannel reports whether t, a range statement's operand, is a channel, or a type parameter for one.
func rangesOverChannel(t types.Type) bool {
	if t == nil {
		return false
	}

	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		for _, term := range typesOfTypeSet(t) {
			if _, isChan := term.Underlying().(*types.Chan); isChan {
				return true
			}
		}

		return false
	}

	_, isChan := t.Underlying().(*types.Chan)

	return isChan
}

// hasArrayCore reports whether t is an array, or a type parameter whose constraint's core type is one.
func (v *Visitor) hasArrayCore(t types.Type) bool {
	if t == nil {
		return false
	}

	t = types.Unalias(t)

	if typeParam, isTypeParam := t.(*types.TypeParam); isTypeParam {
		t = v.getConstraintType(typeParam)

		if t == nil {
			return false
		}
	}

	_, isArray := t.Underlying().(*types.Array)

	return isArray
}

// storeRootedInOwnLocal reports whether a store into target writes only storage of the current function's own locals:
// target is a local variable, or an element of an array or a field of a struct reached from one without a pointer,
// slice or map in between. A package variable, or anything reached through a pointer, a slice or a map, may be storage
// a caller handed in.
func (v *Visitor) storeRootedInOwnLocal(target ast.Expr) bool {
	for {
		switch t := ast.Unparen(target).(type) {
		case *ast.Ident:
			if t.Name == "_" {
				return true
			}

			obj, isVar := v.info.ObjectOf(t).(*types.Var)

			return isVar && !obj.IsField() && obj.Pkg() != nil && obj.Parent() != obj.Pkg().Scope()
		case *ast.IndexExpr:
			if !v.hasArrayCore(v.getExprType(t.X)) {
				return false
			}

			target = t.X
		case *ast.SelectorExpr:
			selection := v.info.Selections[t]

			if selection == nil || selection.Kind() != types.FieldVal || selection.Indirect() {
				return false
			}

			if _, isPointer := v.getExprType(t.X).Underlying().(*types.Pointer); isPointer {
				return false
			}

			target = t.X
		default:
			return false
		}
	}
}

// genericBindUnobservable reports whether the copy a generic body's local binding would take (`x := s[i]`, a range
// value) is unobservable: the local is bound exactly once, only read or compared afterwards, and nothing between the
// binding and the end of its read window (genericReadWindow) can write its source: no call, channel operation, store
// not rooted in an own local, element write through a type parameter's array core or assignment made in place, and no
// loop around a use that the binding is outside of. bindEnd is where the binding has taken effect: the end of its
// statement, or the opening brace of a range body. The binding's own statement may assign another variable in place, after
// the read and so with the same effect (`a, q := q, f()`, which declares a alone).
func (v *Visitor) genericBindUnobservable(lhs ast.Expr, bindEnd token.Pos) bool {
	ident, isIdent := ast.Unparen(lhs).(*ast.Ident)

	if !isIdent || ident.Name == "_" || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return false
	}

	obj, isVar := v.info.Defs[ident].(*types.Var)

	if !isVar || typeNeedsValueClone(obj.Type()) || !typeMayNeedValueClone(obj.Type()) || v.isHeapBoxedExpr(ident) {
		return false
	}

	body := v.currentFuncDecl.Body

	if bindEnd == token.NoPos {
		bindEnd = innermostBindingEnd(body, ident)

		if bindEnd == token.NoPos || v.bindingAssignsInPlace(body, ident) {
			return false
		}
	}

	uses, ok := v.genericValueUses(obj, body, ident)

	if !ok {
		return false
	}

	window, ok := v.genericReadWindow(body, uses, obj)

	if !ok {
		return false
	}

	if window.lastUse == token.NoPos {
		return true
	}

	observable := false

	ast.Inspect(body, func(n ast.Node) bool {
		if observable || n == nil {
			return false
		}

		// A function literal's body runs when it is called, and the call is what the window weighs; not the literal
		// the binding is in.
		if lit, isLit := n.(*ast.FuncLit); isLit && !(obj.Pos() >= lit.Pos() && obj.Pos() < lit.End()) {
			return false
		}

		switch node := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			// A use inside a loop the binding is outside of runs again after the loop's later statements.
			if !loopRebinds(node, obj.Pos()) {
				for _, use := range uses {
					if use.Pos() >= node.Pos() && use.Pos() < node.End() {
						observable = true
					}
				}
			}
		}

		if n.Pos() < bindEnd || n.End() > window.end {
			return !observable
		}

		if !observable {
			observable = v.genericWindowNodeWrites(n, window, true)
		}

		return !observable
	})

	return !observable
}

// loopRebinds reports whether loop binds the local declared at pos anew in every round: one declared in its body, or a range
// statement's own. A for statement's init binds once, before the first round (`for o, i := x, 0; i < 2; i++`), and the
// variable of a later round takes the value of the one before.
func loopRebinds(loop ast.Node, pos token.Pos) bool {
	if forStmt, isFor := loop.(*ast.ForStmt); isFor {
		return forStmt.Body.Pos() <= pos && pos < forStmt.Body.End()
	}

	return loop.Pos() <= pos && pos < loop.End()
}

// callCannotWrite reports whether a call runs no code that could write an array: a conversion, or len or cap.
func (v *Visitor) callCannotWrite(call *ast.CallExpr) bool {
	if v.callExprIsTypeConversion(call) {
		return true
	}

	if fun, isIdent := ast.Unparen(call.Fun).(*ast.Ident); isIdent {
		if builtin, isBuiltin := v.info.Uses[fun].(*types.Builtin); isBuiltin {
			return builtin.Name() == "len" || builtin.Name() == "cap"
		}
	}

	return false
}

// genericValueUses lists obj's uses in body and reports whether every one only reads the value (genericUseReads), none
// sits in a function literal that does not declare obj, and nothing writes obj or takes its address. bindIdent is the
// one binding a local may have (its defining identifier); a parameter passes nil and may have none.
func (v *Visitor) genericValueUses(obj *types.Var, body *ast.BlockStmt, bindIdent *ast.Ident) ([]*ast.Ident, bool) {
	var uses []*ast.Ident
	var stack []ast.Node
	ok := true

	ast.Inspect(body, func(n ast.Node) bool {
		if !ok {
			return false
		}

		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if ident, isIdent := n.(*ast.Ident); isIdent && ident != bindIdent {
			if v.info.Uses[ident] == obj {
				uses = append(uses, ident)

				if !v.genericUseReads(ident, stack) {
					ok = false
				}

				for _, outer := range stack {
					if lit, isLit := outer.(*ast.FuncLit); isLit && !(obj.Pos() >= lit.Pos() && obj.Pos() < lit.End()) {
						ok = false
					}
				}
			} else if v.info.Defs[ident] == obj {
				ok = false // a second declaration of the same object cannot happen; refuse rather than guess
			}
		}

		stack = append(stack, n)

		return true
	})

	return uses, ok
}

// genericElementPathWritten reports whether the element path ending at stack's last node -- an index of the value --
// is written in place. The path climbs through further indexes of an array (an element of an element is still the
// value's storage) and value-field selections (`a[0].base.inner.v`), and is written when its top is an assignment's
// target, an increment or decrement, a range key or value, an address operand, a sliced operand, or the receiver of a
// pointer method. An index of a slice, map or pointer leaves the value's storage, so the climb stops there.
func (v *Visitor) genericElementPathWritten(stack []ast.Node) bool {
	i := len(stack) - 1
	top := stack[i]

	for i--; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.ParenExpr:
			top = n
			continue
		case *ast.IndexExpr:
			if n.X == top {
				if _, isArray := arrayCore(v.info.TypeOf(top.(ast.Expr))); isArray {
					top = n
					continue
				}
			}
		case *ast.SelectorExpr:
			if selection := v.info.Selections[n]; n.X == top && selection != nil {
				if selection.Kind() == types.FieldVal && !selection.Indirect() {
					top = n
					continue
				}

				if selection.Kind() == types.MethodVal {
					if signature, ok := selection.Obj().Type().(*types.Signature); ok && signature.Recv() != nil {
						if _, isPointer := types.Unalias(signature.Recv().Type()).(*types.Pointer); isPointer {
							return true
						}
					}
				}
			}
		}

		break
	}

	if i < 0 {
		return false
	}

	switch n := stack[i].(type) {
	case *ast.AssignStmt:
		for _, target := range n.Lhs {
			if target == top {
				return true
			}
		}
	case *ast.IncDecStmt:
		return true
	case *ast.RangeStmt:
		return n.Key == top || n.Value == top
	case *ast.UnaryExpr:
		return n.Op == token.AND
	case *ast.SliceExpr:
		return n.X == top
	}

	return false
}

// genericUseReads reports whether one use of a type-parameter value only reads it, or hands it to a site that takes
// its own copy: an operand of a comparison or other binary operator, a switch tag or case value, an argument to a
// parameter that is not an interface (the callee copies what it keeps), an appended value, the value stored into an
// element, a field, a pointer or a boxed local, a send, a composite element that is not an interface, len or cap, an
// index read of an array core type, a map key read, the receiver of a method whose receiver is not a pointer and whose
// call is not deferred, or a field selected out of the value and used in one of these ways or returned. Anything else
// (a return of the value itself, a bind to a local the body owns, a conversion, a boxing into an interface, an address,
// a write, a pointer method, a deferred method, which reads its receiver at return) may keep, expose or write the value
// as it is, and refuses.
func (v *Visitor) genericUseReads(use *ast.Ident, stack []ast.Node) bool {
	return v.genericUseReadsAt(use, stack, false)
}

// genericUseReadsAt is genericUseReads for the expression use, which is the value itself, or (selected) a field
// selected out of it: stack holds use's ancestors, innermost last.
func (v *Visitor) genericUseReadsAt(use ast.Node, stack []ast.Node, selected bool) bool {
	var child ast.Node = use
	i := len(stack) - 1

	for i >= 0 {
		if _, isParen := stack[i].(*ast.ParenExpr); !isParen {
			break
		}

		child = stack[i]
		i--
	}

	if i < 0 {
		return false
	}

	parent := stack[i]

	var grandparent ast.Node

	if i > 0 {
		grandparent = stack[i-1]
	}

	switch p := parent.(type) {
	case *ast.BinaryExpr:
		return true
	case *ast.AssignStmt:
		// The right operand of a store into an element, a field, a pointer or a boxed local: the store copies what it
		// keeps. A bind to a local the body owns takes no copy (genericLocalMovesValue), so it refuses.
		for k, value := range p.Rhs {
			if value == child && len(p.Lhs) == len(p.Rhs) {
				local, toLocal := ast.Unparen(p.Lhs[k]).(*ast.Ident)
				return !toLocal || (local.Name != "_" && v.isHeapBoxedExpr(local))
			}
		}

		return false
	case *ast.SendStmt:
		return p.Value == child
	case *ast.CompositeLit:
		// An element copies into its slot, unless the slot is an interface (genericLocalOwnsValue boxes it as is).
		return literalSlotIsNotInterface(v.info.TypeOf(p), p, child, nil)
	case *ast.KeyValueExpr:
		if p.Value != child {
			return false
		}

		if lit, isLit := grandparent.(*ast.CompositeLit); isLit {
			return literalSlotIsNotInterface(v.info.TypeOf(lit), lit, child, p)
		}

		return false
	case *ast.SwitchStmt:
		return p.Tag == child
	case *ast.CaseClause:
		return true
	case *ast.IndexExpr:
		// An element is read unless the path from it -- further array indexes and value fields, `a[0].base.v`,
		// `a[1][2]` -- is written, addressed, sliced or a pointer method's receiver (genericElementPathWritten).
		if p.X == child {
			return !v.genericElementPathWritten(stack[:i+1])
		}

		switch g := grandparent.(type) {
		case *ast.AssignStmt:
			for _, target := range g.Lhs {
				if target == parent {
					return false
				}
			}
		case *ast.IncDecStmt:
			return false
		case *ast.UnaryExpr:
			if g.Op == token.AND {
				return false
			}
		case *ast.SliceExpr:
			return false
		}

		return true
	case *ast.ReturnStmt:
		// A field selected out of the value is copied by the return (only an owned local returns as it is).
		return selected
	case *ast.RangeStmt:
		// Ranging the value reads it; visitRangeStmt copies it when the loop could write it.
		return p.X == child && !selected
	case *ast.SelectorExpr:
		selection := v.info.Selections[p]

		if selection == nil || p.X != child {
			return false
		}

		// A field read out of the value reads as far as its own use does.
		if selection.Kind() == types.FieldVal {
			return v.genericUseReadsAt(p, stack[:i], true)
		}

		call, isCall := grandparent.(*ast.CallExpr)

		if !isCall || call.Fun != parent || selection.Kind() != types.MethodVal {
			return false
		}

		// A pointer method can write the value in place.
		if signature, isSignature := selection.Obj().Type().(*types.Signature); isSignature && signature.Recv() != nil {
			if _, isPointer := types.Unalias(signature.Recv().Type()).(*types.Pointer); isPointer {
				return false
			}
		}

		// A deferred call reads its receiver when the function returns, after the read window: `defer a.Put(out)`.
		if i > 1 {
			if deferStmt, isDefer := stack[i-2].(*ast.DeferStmt); isDefer && deferStmt.Call == call {
				return false
			}
		}

		return true
	case *ast.CallExpr:
		if p.Fun == child {
			return false
		}

		if fun, isIdent := ast.Unparen(p.Fun).(*ast.Ident); isIdent {
			if builtin, isBuiltin := v.info.Uses[fun].(*types.Builtin); isBuiltin {
				// append copies each value it appends (the converter's append clone).
				if builtin.Name() == "append" {
					return len(p.Args) > 0 && p.Args[0] != child && !p.Ellipsis.IsValid()
				}

				return builtin.Name() == "len" || builtin.Name() == "cap"
			}
		}

		signature, isSignature := v.getExprType(p.Fun).Underlying().(*types.Signature)

		if !isSignature || v.callExprIsTypeConversion(p) {
			return false
		}

		argIndex := -1

		for k, arg := range p.Args {
			if arg == child {
				argIndex = k
			}
		}

		if argIndex < 0 {
			return false
		}

		params := signature.Params()
		var paramType types.Type

		switch {
		case signature.Variadic() && argIndex >= params.Len()-1:
			if p.Ellipsis.IsValid() {
				return false
			}

			slice, isSlice := params.At(params.Len() - 1).Type().(*types.Slice)

			if !isSlice {
				return false
			}

			paramType = slice.Elem()
		case argIndex < params.Len():
			paramType = params.At(argIndex).Type()
		default:
			return false
		}

		if isIface, _ := isInterface(paramType); isIface && !typeIsTypeParam(paramType) {
			return false
		}

		return true
	}

	return false
}

// bindingAssignsInPlace reports whether the `:=` that declares ident also assigns a variable that exists, in place
// (valueAssignMethod).
func (v *Visitor) bindingAssignsInPlace(body *ast.BlockStmt, ident *ast.Ident) bool {
	inPlace := false

	ast.Inspect(body, func(n ast.Node) bool {
		assign, isAssign := n.(*ast.AssignStmt)

		if !isAssign {
			return !inPlace
		}

		declares, assigns := false, false

		for _, target := range assign.Lhs {
			other, isIdent := ast.Unparen(target).(*ast.Ident)

			if !isIdent {
				continue
			}

			if other == ident {
				declares = true
			} else if v.info.Uses[other] != nil && v.valueAssignMethodAt(other) != "" {
				assigns = true
			}
		}

		inPlace = inPlace || declares && assigns

		return !inPlace
	})

	return inPlace
}

// innermostBindingEnd is the end of the assignment or value spec that declares ident, or NoPos.
func innermostBindingEnd(body *ast.BlockStmt, ident *ast.Ident) token.Pos {
	end := token.NoPos
	size := token.Pos(0)

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil || ident.Pos() < n.Pos() || ident.Pos() >= n.End() {
			return false
		}

		switch n.(type) {
		case *ast.AssignStmt, *ast.ValueSpec:
			if size == 0 || n.End()-n.Pos() < size {
				end, size = n.End(), n.End()-n.Pos()
			}
		}

		return true
	})

	return end
}

// fmtPrintFuncs names the fmt print family whose arguments the any-argument clone may skip
// (fmtPrintCallKeepsNoArgument).
var fmtPrintFuncs = map[string]bool{
	"Print": true, "Println": true, "Printf": true,
	"Sprint": true, "Sprintln": true, "Sprintf": true,
	"Fprint": true, "Fprintln": true, "Fprintf": true,
	"Append": true, "Appendln": true, "Appendf": true,
	"Errorf": true,
}

// fmtPrintCallKeepsNoArgument reports whether callExpr is a call of the fmt print family that can
// take an array, or a struct holding one, without the clone an `...any` slot otherwise takes
// (COORD 005913Z). The clone exists because the interface would share the array's backing; it is
// unobservable here, and `fmt.Println(a)` then reads as Go wrote it. The proof:
//
//   - fmt keeps no argument. Every member formats its operands into its own buffer and returns or
//     writes that buffer; none stores an operand. (Errorf keeps a `%w` operand, but only an error,
//     and an error operand refuses the call below.)
//   - Nothing writes between the argument's read and fmt's read of it, because the call's arguments
//     hold no function call and no channel receive (exprMayRunCode): a conversion, len and cap run
//     no Go code, and every other call, builtins included (append and copy write), refuses the call.
//     Without that condition `fmt.Println(a, f())` lets f write a after a is read.
//   - fmt runs no Go code while it formats: no operand's type offers a String, GoString, Format or
//     Error method anywhere fmt can reach, nor holds an interface or a type parameter, whose dynamic
//     type is unknown (fmtArgTypeOffersMethod). The test covers EVERY operand, not only the array:
//     fmt formats operands in order, so `fmt.Println(c, c.hits)` with a String method on *Counter
//     that writes c.hits runs that method before fmt reads the array. The writer of Fprint* is not
//     an operand: fmt formats every operand into its buffer and only then calls Write.
//   - A deferred or spawned call is never exempt: its arguments are read at the statement and
//     formatted later, so a write between them is exactly what the clone keeps out.
func (v *Visitor) fmtPrintCallKeepsNoArgument(callExpr *ast.CallExpr, context LambdaContext) bool {
	if context.deferOrGoCall {
		return false
	}

	var name *ast.Ident

	switch fun := ast.Unparen(callExpr.Fun).(type) {
	case *ast.Ident:
		name = fun
	case *ast.SelectorExpr:
		name = fun.Sel
	default:
		return false
	}

	funcObj, ok := v.info.Uses[name].(*types.Func)

	if !ok || funcObj.Pkg() == nil || funcObj.Pkg().Path() != "fmt" || !fmtPrintFuncs[funcObj.Name()] {
		return false
	}

	if sig, ok := funcObj.Type().(*types.Signature); !ok || sig.Recv() != nil {
		return false
	}

	for i, arg := range callExpr.Args {
		if v.exprMayRunCode(arg) {
			return false
		}

		if i == 0 && strings.HasPrefix(funcObj.Name(), "Fprint") {
			continue
		}

		if fmtArgTypeOffersMethod(v.getExprType(arg)) {
			return false
		}
	}

	return true
}

// exprMayRunCode reports whether evaluating expr can run Go code or block on another goroutine: it
// holds a call that is neither a conversion nor len or cap, or a channel receive. A function
// literal's body is not evaluated, so it is not searched.
func (v *Visitor) exprMayRunCode(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		if found {
			return false
		}

		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.UnaryExpr:
			if n.Op == token.ARROW {
				found = true
			}
		case *ast.CallExpr:
			if v.callExprIsTypeConversion(n) {
				return true
			}

			if ident, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				if builtin, ok := v.info.ObjectOf(ident).(*types.Builtin); ok && (builtin.Name() == "len" || builtin.Name() == "cap") {
					return true
				}
			}

			found = true
		}

		return !found
	})

	return found
}

// fmtArgTypeOffersMethod reports whether fmt, formatting a value of type t, can call a method on it
// or on anything it prints inside it: a String, GoString, Format or Error method on t, on *t, or on
// any element, field, key or pointee reachable from t. An interface or a type parameter answers
// true, since its dynamic type is unknown.
func fmtArgTypeOffersMethod(t types.Type) bool {
	return fmtArgTypeOffersMethodSeen(t, map[types.Type]bool{})
}

func fmtArgTypeOffersMethodSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return true
	}

	t = types.Unalias(t)

	if seen[t] {
		return false
	}

	seen[t] = true

	if _, isTypeParam := t.(*types.TypeParam); isTypeParam {
		return true
	}

	for _, methodSetOf := range []types.Type{t, types.NewPointer(t)} {
		methods := types.NewMethodSet(methodSetOf)

		for _, name := range []string{"String", "GoString", "Format", "Error"} {
			if methods.Lookup(nil, name) != nil {
				return true
			}
		}
	}

	switch u := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Array:
		return fmtArgTypeOffersMethodSeen(u.Elem(), seen)
	case *types.Slice:
		return fmtArgTypeOffersMethodSeen(u.Elem(), seen)
	case *types.Pointer:
		return fmtArgTypeOffersMethodSeen(u.Elem(), seen)
	case *types.Map:
		return fmtArgTypeOffersMethodSeen(u.Key(), seen) || fmtArgTypeOffersMethodSeen(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if fmtArgTypeOffersMethodSeen(field.Type(), seen) {
				return true
			}
		}
	}

	return false
}

// literalSlotIsNotInterface reports whether the slot expr fills in a composite literal is known and is not an interface.
// An element literal written without its type where the element is a pointer, `[]*Box[T]{{V: x}}`, has the pointer as its
// type, and the slot is the pointed-to struct's.
func literalSlotIsNotInterface(literalType types.Type, literal *ast.CompositeLit, expr ast.Node, keyValue *ast.KeyValueExpr) bool {
	if literalType != nil {
		if pointer, ok := literalType.Underlying().(*types.Pointer); ok {
			literalType = pointer.Elem()
		}
	}

	target := compositeElementType(literalType, literal, expr, keyValue)

	if target == nil {
		return false
	}

	isIface, _ := isInterface(target)

	return !isIface || typeIsTypeParam(target)
}
