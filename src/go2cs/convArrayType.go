// convArrayType.go - Gbtc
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
	"slices"
	"strings"
)

// goArrayDims returns the Go fixed-size array dimensions of t, outermost first ([4][8]byte -> 4, 8),
// or nil when t is not an unnamed array type.
//
// The dimension is the ONE part of a Go array type the managed emission cannot carry: `[32]byte`
// renders as golib `array<byte>`, and C# has no const generic parameter to hold the 32 in the TYPE.
// Every other position recovers it from a live source instead -- a value reveals its own length
// (GoReflect.ArrayDimsOfValue), and a struct FIELD recovers it from the declaring type's zero
// instance, because the converter emits the dimension as a field initializer (`= new(32)`) that the
// generated parameterless constructor runs. A func PARAMETER has neither: there is no value at a
// type-only position and no initializer to read, so `reflect.TypeOf(f).In(0)` answered a dims-less
// array descriptor, `Len()` 0 and `String()` "[]uint8" -- which is why testing/quick synthesized a
// ZERO-length array for a `[32]byte` parameter and every property test over a fixed-size array ran
// against the empty value. See emitGoArrayDimsAttribute for the carrier.
func goArrayDims(t types.Type) []int64 {
	var dims []int64

	for {
		array, ok := types.Unalias(t).(*types.Array)

		if !ok {
			return dims
		}

		dims = append(dims, array.Len())
		t = array.Elem()
	}
}

// arrayOfDims is the Go array dimensions t denotes as descriptor CARGO, spelled the way the
// reflection bridge and reflect.ArrayOf spell them: each array's length, outermost first, walking
// THROUGH any pointer that stands between one array and the next. A pointer has no length of its
// own and hands its pointee's dims down unshifted, so `[4]*[4]int` is [4, 4], exactly what
// ArrayOf(4, PointerTo(ArrayOf(4, int))) composes. Every cargo producer (the parameter attribute,
// the field stamps, the nil-pointer box, the slice and channel element cargo and the array-dims
// companion) calls this one walk. Stopping at the inner pointer spelled such a type [4] and gave one
// Go type two descriptors: the inner Len read 0 and identity against ArrayOf failed.
//
// resolve is how the caller sees each array level: types.Unalias where a NAMED array must stop the
// walk (its generated wrapper knows its own length), or underlyingOf where a named array is seen as
// a literal one (Underlying sees through an alias too). goArrayDims stays the ALLOCATION walk -- nested arrays only -- because a
// `new(N, () => new(M))` initializer must not build arrays behind a pointer.
//
// A NAMED array that reaches itself again (`type node [256]*node`, or `type C [2]*D; type D [3]*C`)
// is taken once. Flat cargo cannot spell a cycle, and when resolve is underlyingOf the unguarded walk
// never ends: the converter HUNG on `(*A)(nil)`, `make(chan A, 1)` and `[]A{{}}` for `type A [2]*A`.
// The walk is a function of the type alone, so a walk that comes back to a type it has already seen
// would never end. Every walk that ends today is therefore unchanged. The check is types.Identical,
// not pointer equality, because two instances of one generic type need not share a *types.Named.
func arrayOfDims(t types.Type, resolve func(types.Type) types.Type) []int64 {
	var dims []int64
	var seen []types.Type

	for {
		if named, isNamed := types.Unalias(t).(*types.Named); isNamed {
			if slices.ContainsFunc(seen, func(prior types.Type) bool { return types.Identical(prior, named) }) {
				return dims
			}

			seen = append(seen, named)
		}

		array, ok := resolve(t).(*types.Array)

		if !ok {
			return dims
		}

		dims = append(dims, array.Len())
		t = array.Elem()

		for {
			pointer, isPointer := types.Unalias(t).(*types.Pointer)

			if !isPointer {
				break
			}

			t = pointer.Elem()
		}
	}
}

// emitGoArrayDimsAttribute renders the `[GoArrayDims(...)]` parameter attribute carrying the Go
// array dimensions t DENOTES -- its own when t is an unnamed array type, its pointee's when t is a
// pointer to one -- or "" when neither.
//
// It is a PARAMETER attribute rather than anything on the type because the parameter position is
// the only place the datum can live: the emitted delegate type is a bare `Func<array<byte>, bool>`,
// shared by `func([32]byte) bool` and `func([64]byte) bool` alike. The reflection bridge reads it
// back off the delegate INSTANCE (`Delegate.Method.GetParameters()`), which resolves for every
// shape go2cs emits -- a declared func used as a method group, a non-capturing lambda, a capturing
// lambda's display-class method, and a natural-typed lambda -- and stamps it as descriptor cargo in
// abi.TypeOf, so reflect.Type.In(i) hands out an array type that knows its length.
//
// The POINTER hop is there because `*[N]T` is where a caller ALLOCATES from the parameter type: a
// callee that must write its result through the parameter takes a pointer, so the type-only
// position a length has to survive is exactly the pointee's. net/rpc is the case -- every service
// method's reply is a `*T`, and the server does `reflect.New(mtype.ReplyType.Elem())` -- and with
// no dims on the parameter it allocated a ZERO-length array for a `*[1]int` reply, which the callee
// then indexed ("index out of range [0] with length 0", net/rpc/jsonrpc's TestBuiltinTypes). The
// dims ride the POINTER descriptor and the bridge's Elem() hands them to the pointee; one hop only,
// because one hop is what a Go signature ever spells at this position.
func emitGoArrayDimsAttribute(t types.Type) string {
	dims := paramArrayDims(t)

	if len(dims) == 0 {
		return ""
	}

	values := make([]string, len(dims))

	for i, dim := range dims {
		values[i] = fmt.Sprintf("%d", dim)
	}

	return fmt.Sprintf("[GoArrayDims(%s)] ", strings.Join(values, ", "))
}

// paramArrayDims is the Go array dimensions t DENOTES at a parameter position: its own when t is an
// unnamed array type, its pointee's when t is a pointer to one, those of the array its elements reach when t is a
// container (containerArrayDims), or nil.
func paramArrayDims(t types.Type) []int64 {
	dims := arrayOfDims(t, types.Unalias)

	if len(dims) == 0 {
		if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
			dims = arrayOfDims(pointer.Elem(), types.Unalias)
		}
	}

	if len(dims) == 0 {
		dims = containerArrayDims(t)
	}

	return dims
}

// containerArrayDims is the dims of the unnamed array that the elements of an unnamed slice, map, pointer or two-way
// channel type reach, `[][2]int`, `map[string][2]int`, `*[][2]int`, or nil. They are the ones a value of the type carries
// into an interface (typedNilContainerAccessorFor), so reflect.TypeOf(f).In(0) is the type of the argument. Elem hands
// them down unchanged. A channel with a direction states the direction instead: a slot states one thing.
func containerArrayDims(t types.Type) []int64 {
	switch container := types.Unalias(t).(type) {
	case *types.Slice:
		if dims := sliceElemArrayDims(container); len(dims) > 0 && reachesUnnamedArray(container.Elem()) {
			return dims
		}
	case *types.Chan:
		if container.Dir() != types.SendRecv {
			return nil
		}
	case *types.Map, *types.Pointer:
	default:
		return nil
	}

	if !reachesUnnamedArray(t) {
		return nil
	}

	return nilPointeeDims(t)
}

// emitParamDims renders a parameter's array dims for a method or func DECLARATION as the dims comment
// (dimsComment), which go2cs-gen records on the declaring type, and everywhere else as the attribute. The
// attribute stays where a record cannot key the method (docs/PLAN-marker-comment-parity.md, 11): "a parameter
// of a function with no declared metadata name" (a lambda or a local function), a func type and an interface
// member. A generic func or a method of a generic type is keyed (face lift D2): the key spells a type built
// from a type parameter by its open definition.
//
// A parameter whose type reaches an UNNAMED func type carries that func type's signature dims instead (chainSigDims), as
// the `/*func(...)*/` comment on a declaration and the `[GoSigDims("func(...)")]` attribute everywhere else.
func emitParamDims(t types.Type, declaration bool) string {
	if !declaration {
		if sig := chainSigDims(t); sig != "" {
			return fmt.Sprintf("[GoSigDims(\"%s\")] ", sig)
		}

		return emitGoArrayDimsAttribute(t)
	}

	if dims := paramArrayDims(t); len(dims) > 0 {
		return dimsComment(dims)
	}

	if sig := chainSigDims(t); sig != "" {
		return "/*" + sig + "*/ "
	}

	return ""
}

// paramSigDims is the signature dims text of a parameter whose type is an UNNAMED func type with a fixed-size array
// somewhere in its signature, or "" (golib's GoSigDims reads it). The emitted delegate type
// (`Func<array<uintptr>, M, array<uintptr>>`) is shared by every length, and a func-typed parameter has no value to
// measure, so reflect.TypeOf(fn).In(i).In(j) of `func(f func([2]uintptr, M) [2]uintptr)` had no length to hand out
// until the parameter stated it.
//
// The text is Go's signature with each type reduced to the dims it denotes: `func(` slots `)`, then `(` slots `)` when
// a result has any; a slot is empty, an array's dims as paramArrayDims gives them (`[2]`, `[4][8]`), or a nested
// signature. A channel with a direction is `<-`, receive only, or `->`, send only.
// `func(f func([2]uintptr, M) [2]uintptr)` states `func([2],)([2])` on f. A NAMED func type is a delegate
// declaration of its own and carries its dims there, so only an unnamed one is described here.
func paramSigDims(t types.Type) string {
	signature, ok := types.Unalias(t).(*types.Signature)

	if !ok {
		return ""
	}

	ins, anyIn := signatureDimsSlots(signature.Params())
	outs, anyOut := signatureDimsSlots(signature.Results())

	if !anyIn && !anyOut {
		return ""
	}

	text := "func(" + strings.Join(ins, ",") + ")"

	if anyOut {
		text += "(" + strings.Join(outs, ",") + ")"
	}

	return text
}

// chainSigDims is the signature dims text (paramSigDims) of the unnamed func type that t is or that its elements reach:
// `[]F`, `map[K]F`, `*F`, `chan F` and any chain of them. Elem hands it down unchanged, as it does array dims, so the text
// says the func's signature alone and the C# type says the chain. A chain that states something else on the way, an array's
// length, a map key's or a channel's direction, has "": a slot states one thing.
func chainSigDims(t types.Type) string {
	for {
		switch chain := types.Unalias(t).(type) {
		case *types.Signature:
			return paramSigDims(chain)
		case *types.Pointer:
			t = chain.Elem()
		case *types.Slice:
			t = chain.Elem()
		case *types.Map:
			if reachesUnnamedArray(chain.Key()) {
				return ""
			}

			t = chain.Elem()
		case *types.Chan:
			if chain.Dir() != types.SendRecv {
				return ""
			}

			t = chain.Elem()
		default:
			return ""
		}
	}
}

// resultSigDims is the dims text of a signature's own RESULTS, `func()(` slots `)`, or "" when no result has any: the
// text a lambda or local function carries as [return: GoSigDims(...)] and go2cs-gen records for a declaration at position
// -1. An in-slot has the direction of a channel only, `func(<-,)`, because each parameter states its own dims.
//
// With directionsRecorded the member has a [GoSigChanDir] record, and neither half states the directions of its own channels.
func resultSigDims(signature *types.Signature, directionsRecorded bool) string {
	outs, anyOut := signatureDimsSlots(signature.Results())
	ins := make([]string, signature.Params().Len())
	anyIn := false

	for i := range ins {
		if ins[i] = chanDirSlot(signature.Params().At(i).Type()); ins[i] != "" {
			anyIn = true
		}
	}

	if directionsRecorded {
		anyIn, anyOut = false, false

		for i := range outs {
			if chanDirSlot(signature.Results().At(i).Type()) != "" {
				outs[i] = ""
			}

			anyOut = anyOut || outs[i] != ""
		}
	}

	if !anyIn && !anyOut {
		return ""
	}

	text := "func()"

	if anyIn {
		text = "func(" + strings.Join(ins, ",") + ")"
	}

	if anyOut {
		text += "(" + strings.Join(outs, ",") + ")"
	}

	return text
}

// chanDirSlot is the slot of a channel type with a direction, `<-`, receive only, or `->`, send only, and "" for any other.
func chanDirSlot(t types.Type) string {
	channel, ok := types.Unalias(t).(*types.Chan)

	switch {
	case !ok || channel.Dir() == types.SendRecv:
		return ""
	case channel.Dir() == types.SendOnly:
		return "->"
	default:
		return "<-"
	}
}

// returnSigDimsAttribute is resultSigDims as the attribute list a member with no declaration record carries on its
// RETURN value, `[return: GoSigDims("func()([3])")] ` (a lambda, a local function, an interface member, the delegate of a
// defined func type), or "". A target specifier applies to the whole list, so the list is its own. golib reads it off
// the method's return parameter.
func returnSigDimsAttribute(signature *types.Signature, directionsRecorded bool) string {
	if sig := resultSigDims(signature, directionsRecorded); sig != "" {
		return "[return: GoSigDims(\"" + sig + "\")] "
	}

	return ""
}

func signatureDimsSlots(tuple *types.Tuple) ([]string, bool) {
	slots := make([]string, tuple.Len())
	stated := false

	for i := range tuple.Len() {
		t := tuple.At(i).Type()

		if dims := paramArrayDims(t); len(dims) > 0 {
			var slot strings.Builder

			for _, dim := range dims {
				fmt.Fprintf(&slot, "[%d]", dim)
			}

			slots[i] = slot.String()
			stated = true
		} else if nested := chainSigDims(t); nested != "" {
			slots[i] = nested
			stated = true
		} else if direction := chanDirSlot(t); direction != "" {
			slots[i] = direction
			stated = true
		}
	}

	return slots, stated
}

func (v *Visitor) convArrayType(arrayType *ast.ArrayType, context ArrayTypeContext) string {
	typeName := v.getExpressionTypeName(arrayType, false)

	if context.compositeInitializer && strings.Contains(typeName, "[") {
		// Remove array brackets for composite literal initialization
		start := strings.Index(typeName, "[")
		end := strings.Index(typeName[start:], "]") + start

		if end != -1 {
			typeName = typeName[:start] + typeName[end+1:]
		}
	}

	typeName = convertToCSTypeName(typeName)

	if context.indexedInitializer {
		// For indexed initialization use a sparse array for initialization of slice or array.
		// golib's support types live in the go.golib child namespace (renamed from go.runtime,
		// which collided with the REAL runtime package's import alias -- CS0576 in any package
		// importing runtime once golib is referenced, e.g. iter/weak).
		return fmt.Sprintf("golib.SparseArray<%s>", typeName)
	} else if context.compositeInitializer {
		// Use basic array type for composite literal initialization of slice or array
		return fmt.Sprintf("%s[]", typeName)
	}

	var suffix string

	if context.maxLength > 0 {
		suffix = fmt.Sprintf("(%s)", context.lengthArgs())
	}

	if v.options.preferVarDecl {
		return fmt.Sprintf("%s%s", typeName, suffix)
	}

	if len(suffix) > 0 {
		return suffix
	}

	return "()"
}
