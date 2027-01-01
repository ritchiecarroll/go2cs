// visitArrayType.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// Handles array and slice types in context of a TypeSpec
func (v *Visitor) visitArrayType(arrayType *ast.ArrayType, identType types.Type, name string, comment *ast.CommentGroup) {
	// Resolve the element type's C# name. A simple identifier element (e.g. `type d [3]rune`)
	// keeps its written name so the GoType attribute reads `[3]rune`; a composite element — a
	// selector, a (generic) instantiation, a pointer, etc. (e.g. `[N]atomic.Pointer[entry[K, V]]`)
	// — must be resolved through the type system, since getIdentifier would collapse it to just
	// its leading identifier (`atomic`), mangling the GoType and the generated array element.
	var csTypeName, goTypeName string

	// An anonymous-struct (or -interface) element of a NAMED array/slice type — `type semTable
	// [N]struct{…}` (runtime/sema) — must be lifted to a named type, otherwise the GoType
	// attribute and any `&t[i].field` (which emits `.of(ElemType.ᏑField)`) reference a raw,
	// un-compilable `struct{…}`. Lift it (named after the array type) and use the lifted name.
	if structType, ok := arrayType.Elt.(*ast.StructType); ok && !isEmptyStruct(structType) {
		eltType := v.info.TypeOf(arrayType.Elt)

		if !v.liftedTypeExists(structType) {
			liftedName := v.visitStructType(structType, eltType, name, nil, true, nil)

			// Over the declaration's type parameters the lift takes them as its arguments: `type Pair[T any] [2]struct{ V T }`.
			if constructed, ok := v.liftedTypeMap[eltType]; ok {
				liftedName = constructed
			}

			csTypeName = liftedName
			goTypeName = liftedName
		} else if ln, ok := v.liftedTypeMap[eltType]; ok {
			csTypeName = ln
			goTypeName = ln
		}
	} else if interfaceType, ok := arrayType.Elt.(*ast.InterfaceType); ok && !interfaceType.Incomplete && len(interfaceType.Methods.List) > 0 {
		eltType := v.info.TypeOf(arrayType.Elt)

		if !v.liftedTypeExists(interfaceType) {
			liftedName := v.visitInterfaceType(interfaceType, eltType, name, nil, true, nil)
			csTypeName = liftedName
			goTypeName = liftedName
		} else if ln, ok := v.liftedTypeMap[eltType]; ok {
			csTypeName = ln
			goTypeName = ln
		}
	} else {
		// An anonymous struct or interface the element reaches through a composition (`type S
		// []map[string]struct{ X int }`, `[N]*struct{…}`) lifts as a defined map's key or value does; the element
		// itself is not the lift, so its name still comes from the type system below, which reads the lift.
		v.liftDefinedTypeComponent(arrayType.Elt, name)
	}

	if csTypeName != "" {
		// element already resolved to a lifted name above
	} else if ident := getIdentifier(arrayType.Elt); ident != nil && isSimpleIdentExpr(arrayType.Elt) && !v.liftedTypeExists(arrayType.Elt) && !v.typeIsErasedPointerCore(v.info.TypeOf(arrayType.Elt)) {
		// An ERASED type parameter (`type ps []P` under `[P *cell]`) is not in the emitted parameter list, so its
		// written name binds nothing: it takes the type system's rendering below, its pointer type (`[]ж<cell>`).
		goTypeName = ident.Name

		if ownName, own := predeclaredNamedType(v.info.TypeOf(arrayType.Elt), v.pkg); own {
			goTypeName = ownName
		}

		csTypeName = convertToCSTypeName(goTypeName)
	} else if eltType := v.info.TypeOf(arrayType.Elt); eltType != nil {
		// Use the fully-qualified name (getFullyQualifiedTypeName) rather than the package-aliased form: the
		// GoType attribute is consumed by the generated array-backed partial, which lives in a file
		// without this file's package-relative `using` aliases (e.g. `using atomic = ...`), so an
		// aliased element type would be unresolvable there (CS0246). The leading namespace segment
		// must be the CANONICAL qualifier, never a file-local Δ collision-rename (same rule as the
		// visitTypeSpec global-using target).
		csTypeName = canonicalizeQualifierRename(convertToCSTypeName(v.getFullyQualifiedTypeName(eltType, false)))
		goTypeName = csTypeName
	} else {
		typeName := v.getPrintedNode(arrayType.Elt)
		v.showWarning("@visitArrayType - Failed to resolve 'ast.ArrayType' element %s", typeName)
		v.writeOutputLn("// [...]%s", typeName)
		return
	}

	// The length is converted from its written expression (`[bufSize]byte`); a slice has none.
	var length func() (value, expr string)

	if arrayType.Len != nil {
		length = func() (string, string) {
			var arrayLenValue string
			arrayLenExpr := v.convExpr(arrayType.Len, nil)

			// Check if length expression is in type information
			if tv, ok := v.info.Types[arrayType.Len]; ok {
				// Check if it's a constant
				if tv.Value != nil {
					if length, ok := constArrayLength(tv.Value); ok {
						arrayLenValue = length
					}
				}
			}

			if len(arrayLenValue) > 0 {
				arrayLenExpr = v.arrayLengthNote(arrayType.Len, arrayLenExpr)
			}

			return arrayLenValue, arrayLenExpr
		}
	}

	v.emitDefinedArrayType(csTypeName, goTypeName, v.info.TypeOf(arrayType.Elt), length, identType, name, comment, arrayType.Elt.End())
}

// emitDefinedArrayType writes a defined slice or array type's declaration from its resolved element names, its element
// type and, for an array, a length callback (nil for a slice) answering the exact constant value and the converted
// length expression. A defined type over ANOTHER package's alias of a slice or array, `type DS lib.SA` with
// `SA = []fs.FileMode`, comes here too (emitDefinedOverAliasTarget), so it takes the same marker as the literal would:
// before, it took the alias's spelling, which the generated wrapper cannot index or range. The trailing comment rides
// commentAnchor for the literal; the alias route's comment is the pending one visitTypeSpec set for it.
func (v *Visitor) emitDefinedArrayType(csTypeName, goTypeName string, eltType types.Type, length func() (value, expr string), identType types.Type, name string, comment *ast.CommentGroup, commentAnchor token.Pos) {
	access := v.consumePendingTypeAccess()

	// A slice/array type declared inside a function body (`type People []Person`, example_test.go)
	// cannot be a method-body statement in C#; hoist it to member level (see liftLocalTypeDecl). A
	// package-level declaration is unaffected — target is v.outputBuilder and finish() is a no-op.
	preLiftName := name
	name, target, finish := v.liftLocalTypeDecl(name, identType)

	// The element was resolved ABOVE, i.e. before this declaration's own hoist registered its
	// lifted name — so a SELF-referential local type (`type recursiveSlice []recursiveSlice`,
	// gob's encoder_test.go) rendered the source name, which no longer exists at member level
	// (CS0246 in the generated array partial). Re-resolve the element through liftedTypeMap
	// whenever a hoist actually renamed the declaration; a package-level declaration never
	// renames, so its emission is unchanged.
	if name != preLiftName {
		if eltType != nil {
			if liftedElt, ok := v.liftedTypeMap[eltType]; ok {
				csTypeName, goTypeName = liftedElt, liftedElt
			}
		}
	}

	typeLenDeviation := token.Pos(len(csTypeName) - len(goTypeName))

	if !v.inFunction {
		target.WriteString(v.newline)
	}
	v.writePendingTypeDoc(target)

	// A lifted function-local type's Go name rides its accessibility record where one is written.
	localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))

	// The definition (`[]T`, `[N]T`) rides the declaration's name as its face-lift comment
	// (goTypeMarker); a length whose literal value differs from its source expression keeps the
	// `/* [expr]T */` annotation line ahead of the declaration.
	var definition, annotation string

	if length == nil {
		// Handle slice type
		definition = fmt.Sprintf("[]%s", rootGoTypeDescriptor(csTypeName))
	} else {
		// Handle array type
		arrayLenValue, arrayLenExpr := length()

		if len(arrayLenValue) > 0 && arrayLenValue != arrayLenExpr {
			definition = fmt.Sprintf("[%s]%s", arrayLenValue, rootGoTypeDescriptor(csTypeName))
			annotation = fmt.Sprintf("/* [%s]%s */%s", arrayLenExpr, csTypeName, v.newline)
		} else {
			definition = fmt.Sprintf("[%s]%s", arrayLenExpr, rootGoTypeDescriptor(csTypeName))
		}
	}

	goTypeAttr, goTypeComment := goTypeMarker(definition)
	v.writeString(target, "%s%s%s%s", localName, v.twinValueAttribute(identType), goTypeAttr, annotation)

	// Append generic type parameters and constraints (e.g. `<K, V> where K : new()`) for a generic
	// named array type so the forward declaration matches its uses, and the constraints propagate
	// type-wide to the generated array-backed partial (whose element type may require them).
	typeParams, constraints := v.getGenericDefinition(identType)
	typeParams = v.liftedDeclTypeParams(identType, typeParams)

	v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType))
	v.writeString(target, "%s%s%s%spartial struct %s%s%s%s;", keyDimsComment(definedContainerKeyDims(identType)), namedArrayElemDimsAttr(identType), definedContainerDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
	v.writeCommentString(target, comment, commentAnchor+typeLenDeviation)
	v.writePendingTypeComment(target, identType)
	target.WriteString(v.newline)
	finish()
}

// constArrayLength renders the exact decimal length of a CONSTANT array-length expression, or
// reports false when the constant is not an integer the emission can carry (the caller then keeps
// the converted length EXPRESSION, which is what it already does for a non-constant length).
//
// It exists because go/types does NOT normalise an array length's recorded constant value, and
// `constant.Int64Val` PANICS — it does not return `(0, false)` — for any value that is neither Int
// nor Unknown kind. `Checker.arrayLength` (go/types/typexpr.go:536) applies `constant.ToInt` to a
// LOCAL copy purely to test representability and records the operand's own, un-normalised value, so
// the perfectly legal
//
//	const S = 1e6
//	var x [S]byte          // reflect/all_test.go:5185, TestSliceOverflow
//
// leaves `info.Types[arrayType.Len].Value` at **Float** kind (`1e+06`) — and a zero-imaginary
// complex length (`const C = 1e1 + 0i; var x [C]byte`, equally legal) leaves it at **Complex** kind.
// Both panicked the three array-length sites; `constant.ToInt` folds either into Int, and yields
// unknownVal — hence `(0, false)`, never a panic — for anything it cannot.
//
// This is the ONE reachable arm of a two-position class. go/types leaves the recorded value
// un-normalised wherever the spec says a constant must be *representable as* an integer rather than
// *converted to* one, which is exactly two positions: array lengths and SHIFT COUNTS (`x << 1e0` is
// legal and records Float kind too — measured). The shift arm already normalises correctly
// (`constIntShiftValue`, convBinaryExpr.go), which is why only the array arm ever panicked. Every
// other integer-required position — index, slice bound, `make` length/cap, composite-literal array
// key — IS converted by go/types (`isValidIndex` → `convertUntyped`) and records Int kind, so none
// of them can reach this shape; measured across 24 probe shapes rather than assumed.
//
// The remaining array-typed emissions are structurally immune and deliberately untouched: a struct
// field, a func parameter/result, a composite-literal type, a pointer/map/slice element and a type
// alias all resolve their length through `types.Array.Len()`, an `int64` go/types has already
// normalised, never through the AST node's recorded constant.
func constArrayLength(value constant.Value) (string, bool) {
	intValue := constant.ToInt(value)

	if intValue.Kind() != constant.Int {
		return "", false
	}

	length, exact := constant.Int64Val(intValue)

	if !exact {
		return "", false
	}

	return strconv.FormatInt(length, 10), true
}

// namedArrayElemDimsAttr renders the dims comment (`/*[2][3]*/`, dimsComment) a NAMED fixed-array type
// needs when its ELEMENT is itself an unnamed fixed array (`type nn [2][3]int`), or "" for every other
// shape. go2cs-gen reads it for the wrapper's backing and re-emits it as `[GoArrayDims(...)]` on a
// generated partial, where golib reads it.
//
// It is the one fact about such a type that reaches C# nowhere else. The wrapper's descriptor is
// `[2]array<nint>` — the inner 3 is gone — and go2cs-gen builds the wrapper's backing lazily as
// `new array<array<nint>>(2)`, i.e. two elements of `default(array<nint>)`: a LENGTH-ZERO array
// where Go has three zeroed ints. Nothing downstream can repair that, because an `array<T>`'s length
// is INSTANCE state and the lazy backing has no instance to read it from — which is exactly why this
// is a converter stamp rather than a golib or generator inference. Measured before the fix, against
// `go run`: `var d nn` printed `2 0 [[] []]` where Go prints `2 3 [[0 0 0] [0 0 0]]`, and the first
// indexed write panicked.
//
// Emitted ONLY for a nested-array element, and the discriminator is exact rather than approximate:
// goArrayDims walks unnamed arrays only, so it returns 2+ dimensions precisely when the element is
// one — one dimension for `[4]byte`, for `[2]wa` over a struct, and for `[2]ni` over a NAMED array
// (whose own wrapper allocates its own backing, so it needs nothing). The corpus census at this cut
// puts that population at ZERO of 59 named array wrappers, so the stamp costs the emission nothing
// today; a struct element needs no cargo at all, because go2cs-gen already owns that predicate and
// owns the cross-ASSEMBLY half of it the converter could not supply.
func namedArrayElemDimsAttr(namedType types.Type) string {
	if namedType == nil {
		return ""
	}

	if dims := goArrayDims(namedType.Underlying()); len(dims) > 1 {
		return dimsComment(dims)
	}

	return ""
}

// definedContainerDimsComment renders the dims comment (dimsComment) a DEFINED slice, map or channel type
// carries when its element chain reaches an unnamed fixed array (`type S [][3]int` -> `/*[3]*/`), or "" for
// every other shape. go2cs-gen re-emits it as `[GoArrayDims(...)]` on a generated partial, where golib's
// TypeStampedDims reads it as the type's own descriptor cargo -- the stamp a defined POINTER to an array
// already carries (visitTypeSpec, 7g).
//
// The wrapper's descriptor spells `[]array<nint>`, and an `array<T>`'s length is instance state, so a route
// with no value to measure (TypeFor, a nil S, Elem() of []S, a struct field of type S) read every length
// as 0, while a value's WithElemDims cargo built a second descriptor for the same Go type. The stamp holds
// the lengths the type spells itself: the walk passes through slices, pointers, channels and map values
// (golib hands the cargo down unshifted at each, abi.Elem) and counts array levels, and it stops at a
// named type, which answers for its own lengths (a named array its marker, a defined container its own
// stamp). A chain that ends at a type parameter stamps nothing: the type argument's arrays would be
// cargo the declaration cannot spell for every instantiation.
func definedContainerDimsComment(namedType types.Type) string {
	if dims := definedContainerDims(namedType); len(dims) > 0 {
		return dimsComment(dims)
	}

	return ""
}

// overNamedDimsComment is the dims comments of a type declared over another defined one, `type M2 M1`. Go gives M2 what
// `type M1 map[string][2]int` has, and M2's wrapper names M1 and holds the bare container, so its declaration states the
// lengths M1's does: a slice's, map's or channel's (definedContainerDimsComment), a map key's, or a pointer's. A type over
// a named ARRAY states none: its wrapper holds a value of that type, where golib finds the length (DefinedArrayDims).
func overNamedDimsComment(namedType types.Type) string {
	if namedType == nil {
		return ""
	}

	if _, isArray := namedType.Underlying().(*types.Array); isArray {
		return ""
	}

	if dims := nilArrayPtrDims(namedType.Underlying()); len(dims) > 0 {
		return dimsComment(dims)
	}

	return keyDimsComment(definedContainerKeyDims(namedType)) + definedContainerDimsComment(namedType)
}

// definedContainerDims answers the dims definedContainerDimsComment renders, outermost first, or nil.
func definedContainerDims(namedType types.Type) []int64 {
	if namedType == nil {
		return nil
	}

	var elem types.Type

	switch container := namedType.Underlying().(type) {
	case *types.Slice:
		elem = container.Elem()
	case *types.Map:
		elem = container.Elem()
	case *types.Chan:
		elem = container.Elem()
	default:
		return nil
	}

	return elementChainArrayDims(elem)
}

// definedContainerKeyDims answers the map KEY dims a DEFINED container carries as its own key cargo, walked as
// definedContainerDims walks an element, or nil: a defined map's own key (`type MK map[[2]int]int` -> [2]), and
// for a defined slice, array or channel the key of the first map its element chain reaches through slices,
// arrays, pointers and channels (`type SM []map[[2]int]bool` -> [2]). golib hands the key cargo down each of
// those hops unshifted (abi.Elem), so it arrives at that map; a map consumes it as its own, so a map reached
// through another map's value has no slot and stamps nothing.
func definedContainerKeyDims(namedType types.Type) []int64 {
	if namedType == nil {
		return nil
	}

	var t types.Type

	switch container := namedType.Underlying().(type) {
	case *types.Map:
		return elementChainArrayDims(container.Key())
	case *types.Slice:
		t = container.Elem()
	case *types.Array:
		t = container.Elem()
	case *types.Chan:
		t = container.Elem()
	default:
		return nil
	}

	if key := elementChainMapKey(t); key != nil {
		return elementChainArrayDims(key)
	}

	return nil
}

// elementChainArrayDims walks t through slices, pointers, channels, map values and unnamed arrays, collecting
// each array's length, and stops at the first named type or anything else. It answers nil when the chain
// ends at a type parameter.
func elementChainArrayDims(t types.Type) []int64 {
	var dims []int64

	for range 64 {
		switch e := types.Unalias(t).(type) {
		case *types.Array:
			dims = append(dims, e.Len())
			t = e.Elem()
		case *types.Slice:
			t = e.Elem()
		case *types.Pointer:
			t = e.Elem()
		case *types.Chan:
			t = e.Elem()
		case *types.Map:
			t = e.Elem()
		case *types.TypeParam:
			return nil
		default:
			return dims
		}
	}

	return nil
}

// arrayZeroValueArgs renders the constructor arguments for a fixed-size array's zero value: the
// length, plus an element factory when `default(T)` is not usable storage for the element type.
//
// golib's `new array<T>(N)` fills its backing with `default(T)`, which is only the correct Go zero
// value when `default(T)` is itself well formed. It is NOT when the element is:
//
//   - another UNNAMED fixed-size array — `[2][4]byte` emits `array<array<byte>>`, and the inner
//     length lives only in the Go type, never in `array<T>`, so every element would keep a null
//     backing: `len(x[1])` reports 0 (Go says 4) and the first indexed write panics; or
//   - a struct whose own zero value needs construction — `default(T)` skips the generated
//     constructor that runs its fixed-array field initializers and builds its embed fields.
//
// A NAMED array element (`type row [4]byte`) needs no factory: its generated wrapper allocates its
// backing lazily from its own known size (go2cs-gen's `m_value ??= new row(4)`).
//
// Mirrors go2cs-gen's AppendZeroValueInitializers, which does the same for struct FIELDS. Every
// other element type renders the bare length, so only genuinely nested shapes change.
func (v *Visitor) arrayZeroValueArgs(lengthExpr string, arrayType types.Type) string {
	if arrayType == nil {
		return lengthExpr
	}

	array, ok := arrayType.Underlying().(*types.Array)

	if !ok {
		return lengthExpr
	}

	return arrayLengthArgs(lengthExpr, v.arrayElemFactory(array.Elem()))
}

// arrayLengthArgs is the ONE place the `array<T>` length-plus-factory argument list is spelled:
// the length alone when `default(T)` is already the element's Go zero value, and the length plus
// the construction lambda when it is not.
//
// Four renderers reach the same argument list from different directions — the zero-value ladder
// (arrayZeroValueArgs), the composite literal's short-literal padding, the constant-indexed
// literal's `array<T>(N){[i] = v}` form, and the named-array wrapper's — and the defect this
// closes was precisely that they did not all carry the factory. Spelling it once is what keeps a
// fifth caller from being added without it.
func arrayLengthArgs(lengthExpr string, elemFactory string) string {
	if elemFactory == "" {
		return lengthExpr
	}

	return fmt.Sprintf("%s, () => %s", lengthExpr, elemFactory)
}

// zeroValueInitializer renders the initializer a DECLARATION SITE must use for a type's Go zero
// value — the `<expr>` in `T name = <expr>;`. C# `default` runs neither a constructor nor a field
// initializer, so it is the correct Go zero value only for a type whose all-bits-zero form is
// already usable storage. Three shapes are not, and each has an existing construction route:
//
//   - an UNNAMED fixed-size array (`[16]byte`): golib's `array<T>` carries its length in the
//     constructed instance, so `default(array<T>)` has length 0 and a null backing where Go has N
//     zeroed elements. `new(N)` (plus arrayZeroValueArgs' element factory for a nested/needy
//     element) builds it. A NAMED array type is excluded — its generated wrapper allocates its
//     backing lazily from its own known size, exactly as arrayElemFactory documents;
//   - a struct with a PROMOTED EMBED, whose embed fields (a pointer embed's nil box) only a
//     constructor builds — `new(nil)`;
//   - a struct carrying a fixed-array field at any depth, whose `= new(N)` field initializer only
//     runs inside an explicitly declared constructor — `new()` (go2cs-gen always emits the
//     parameterless one for this reason).
//
// This is the single ladder every zero-value declaration site shares: the local and global `var x
// T` paths (visitValueSpec) and the named-result prologues (visitFuncDecl, iifeOperations). The
// value-spec paths resolve an array's length from the AST first so a symbolic length keeps its
// `/* bufSize */` comment; this types-only form is what a site with no type syntax in hand uses.
func (v *Visitor) zeroValueInitializer(t types.Type) string {
	if t == nil {
		return "default"
	}

	if zero := v.typeParamZero(t); zero != "" {
		return zero
	}

	if _, isNamed := types.Unalias(t).(*types.Named); !isNamed {
		if array, isArray := t.Underlying().(*types.Array); isArray {
			return fmt.Sprintf("new(%s)", v.arrayZeroValueArgs(strconv.FormatInt(array.Len(), 10), array))
		}
	}

	// A DIRECTIONAL channel's zero value is the nil channel OF THAT TYPE, and its direction is the
	// one part `default(channel<T>)` cannot express — the same shape as the array length above, and
	// carried the same way (see chanDirectionCargo.go). Every other channel keeps `default`.
	if nilChan := v.chanDirNilValue(t); nilChan != "" {
		return nilChan
	}

	// A POINTER to an array, or to a container of arrays, is the typed nil that carries the lengths
	// (`ж<array<T>>.NilBoxOfDims(N)`): `default` is the dims-less nil every other position already
	// replaces (arrayDimsNilCargo.go). A named result `(argv *[N]T)` is that zero exactly as `var p
	// *[N]T` is (slice-array-addr-dims M2).
	if nilArray := v.nilArrayPtrValueForTarget(t); nilArray != "" {
		return nilArray
	}

	if v.structHasPromotedEmbeds(t) {
		return "new(nil)"
	}

	if v.structZeroValueNeedsConstruction(t) {
		return "new()"
	}

	return "default"
}

// typeParamZero renders the zero value of a TYPE PARAMETER, or "" when t is not one. The rungs above
// decide from the static type, and a type parameter has none to decide from: its type argument can
// be a struct whose `default` is broken (a fixed-array field, a promoted embed). golib's GoZero<T>()
// reads the construction go2cs-gen registers for each such non-generic struct, panics by name for an
// unnamed array type argument (whose length is not in its C# type; arrayTypeArgZero.go), and is
// `default` for every other type argument.
func (v *Visitor) typeParamZero(t types.Type) string {
	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); !isTypeParam {
		if zero := v.arrayCoreZero(t); zero != "" {
			return zero
		}

		// A struct that holds a type parameter by value (`var c Cell[T]`): its zero tests the parameter the same way.
		return v.unsizedStructZero(t)
	}

	// A type parameter that carries an array-dims companion builds its zero from the dims the call
	// site supplied, since an array type argument's length is not in its C# type (arrayDimsCompanion.go).
	if companion := v.arrayDimsCompanionFor(t); companion != "" {
		return fmt.Sprintf("GoArrayZero.Of<%s, %s>()", v.getCSharpTypeName(t), companion)
	}

	// A constraint that states the array type states its length.
	if zero := v.arrayCoreZero(t); zero != "" {
		return zero
	}

	// No companion: builtin.GoZero<T>() panics by name when the type argument is an array, whose length nothing here
	// carries (arrayTypeArgZero.go). rangeBoxSeed (visitRangeStmt.go) matches this spelling in a range variable's heap
	// box to seed the box with the iteration value instead: respell it there too, or that unseen zero refuses again.
	return fmt.Sprintf("builtin.GoZero<%s>()", v.getCSharpTypeName(t))
}

// arrayElemFactory renders the target-typed construction expression for one element of a
// fixed-size array, or "" when `default(T)` is already the correct zero value. See
// arrayZeroValueArgs for which element shapes need one.
func (v *Visitor) arrayElemFactory(elemType types.Type) string {
	if elemType == nil {
		return ""
	}

	// An element of a type parameter that carries an array-dims companion is an array of the dims the call site supplied,
	// or the plain zero where it supplied none (arrayDimsCompanion.go).
	if companion := v.arrayDimsCompanionFor(elemType); companion != "" {
		return fmt.Sprintf("GoArrayZero.Of<%s, %s>()", v.getCSharpTypeName(elemType), companion)
	}

	if zero := v.arrayCoreZero(elemType); zero != "" {
		return zero
	}

	// A NAMED element keeps its own zero-value handling — an array wrapper allocates its backing
	// lazily, and a struct routes through the constructor forms below — so only an unnamed nested
	// array needs its length threaded through here.
	if _, isNamed := types.Unalias(elemType).(*types.Named); !isNamed {
		if innerArray, isArray := elemType.Underlying().(*types.Array); isArray {
			return fmt.Sprintf("new(%s)", v.arrayZeroValueArgs(strconv.FormatInt(innerArray.Len(), 10), innerArray))
		}
	}

	// Mirrors the zero-value construction the local/global variable paths already emit for these
	// struct shapes (a promoted embed's field, a pointer embed's nil box, is built only by a constructor).
	if v.structHasPromotedEmbeds(elemType) {
		return "new(nil)"
	}

	if v.structZeroValueNeedsConstruction(elemType) {
		return "new()"
	}

	return ""
}

// isSimpleIdentExpr reports whether an expression is a bare identifier (not a selector, index,
// star, etc.), so a single-identifier array element keeps its written name in the GoType attribute.
func isSimpleIdentExpr(expr ast.Expr) bool {
	_, ok := expr.(*ast.Ident)
	return ok
}

// canonicalizeQualifierRename strips a file-local import collision-rename (Δ) from the LEADING
// namespace segment of a fully-qualified type name destined for a GoType descriptor: the
// generated partial that consumes the descriptor has no file-local using aliases, so the
// segment must be the CANONICAL package qualifier (`IoLike.FsLike_package.Info` roots through
// the go namespace), never the renamed alias (`ΔIoLike.…` resolves nowhere in the .g.cs).
// Mirrors the visitTypeSpec global-using-target un-rename; a Δ-renamed TYPE segment is left
// untouched — only an entry the import-rename map produced is reverted.
func canonicalizeQualifierRename(typeName string) string {
	if seg, rest, found := strings.Cut(typeName, "."); found {
		if canonical, wasRenamed := strings.CutPrefix(seg, ShadowVarMarker); wasRenamed && packageImportAliasRenames[canonical] == seg {
			return canonical + "." + rest
		}
	}

	return typeName
}
