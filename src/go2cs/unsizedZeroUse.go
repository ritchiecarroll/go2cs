// unsizedZeroUse.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// THE ARRAY ZERO, SAID AT CONVERSION. `Queue[[2]int]` with `var zero T` in Pop converts and builds, and the program panics when Pop
// runs (arrayTypeArgZero.go). The conversion knows both halves: the converted code of which generic builds a zero that only
// the type argument could size, and where the program names an array without a name for it. So it warns there (GO2CS2019),
// with the way round.

// arrayTypeArgWayRound is what a program can write instead of the unnamed array type argument array.
func arrayTypeArgWayRound(array string) string {
	return fmt.Sprintf("give the array a name (`type cell %s`), or put it in a struct, and use that type as the type argument", array)
}

// unsizedZero is one place that builds such a zero: the function or method, for the message.
type unsizedZero struct {
	builder string // `Queue.Pop`, `First`
}

// genericSlot is a type parameter by its declaration, named by path so that it outlives the package's types: an importer in the
// same run asks for it.
type genericSlot struct {
	path, name string
	index      int
}

var (
	unsizedZeroLock sync.Mutex

	// unsizedZeros is the type parameters whose zero the code of the package being converted builds with no length.
	unsizedZeros = map[*types.TypeParam]unsizedZero{}

	// unsizedZeroSlots is the same for every package converted in this run, with what a generic passes its parameter on to.
	unsizedZeroSlots = map[genericSlot]unsizedZero{}
)

// unsizedZeroCall finds the calls that build a type parameter's zero and panic for an unnamed array: `builtin.GoZero<T>`, also as the
// factory of a map read, and `@new<T>()`.
var unsizedZeroCall = regexp.MustCompile(`(?:builtin\.GoZero|@new)<`)

// recordUnsizedZeros notes which type parameters of the function or its receiver have their zero built without a length in
// text, the converted function. Only the finished text tells: the zero of `p := new(T)` before `*p = x`, or of a variable
// that starts as the box of another value, is asked for on the way and then not written.
func (v *Visitor) recordUnsizedZeros(funcDecl *ast.FuncDecl, text string) {
	fn, ok := v.info.Defs[funcDecl.Name].(*types.Func)

	if !ok || fn.Signature().TypeParams().Len()+fn.Signature().RecvTypeParams().Len() == 0 {
		return
	}

	zeros := map[string]bool{}

	for _, at := range unsizedZeroCall.FindAllStringIndex(text, -1) {
		args := topLevelTypeArgs(text[at[1]:])

		// A struct that holds T by value names itself first and then what it holds: `GoZero<Cell<T>, T>`.
		if len(args) > 1 {
			args = args[1:]
		}

		for _, arg := range args {
			zeros[arg] = true
		}
	}

	if len(zeros) == 0 {
		return
	}

	builder := fn.Name()

	if recv := fn.Signature().Recv(); recv != nil {
		if typ := shapeWitnessReceiverNamed(recv.Type()); typ != nil {
			builder = typ.Name() + "." + builder
		}
	}

	unsizedZeroLock.Lock()
	defer unsizedZeroLock.Unlock()

	for _, list := range []*types.TypeParamList{fn.Signature().TypeParams(), fn.Signature().RecvTypeParams()} {
		for i := range list.Len() {
			param := list.At(i)

			if _, seen := unsizedZeros[param]; !seen && zeros[v.getCSharpTypeName(param)] && typeParamMayBeUnnamedArray(param) {
				unsizedZeros[param] = unsizedZero{builder: builder}
			}
		}
	}
}

// topLevelTypeArgs splits a C# type-argument list, text being what follows its `<`.
func topLevelTypeArgs(text string) (args []string) {
	depth, start := 0, 0

	for i, r := range text {
		switch {
		case opensChannelArrow(text, i):
		case r == '<' || r == '(' || r == '[':
			depth++
		case r == '>' && depth == 0:
			return append(args, strings.TrimSpace(text[start:i]))
		case r == '>' || r == ')' || r == ']':
			depth--
		case r == ',' && depth == 0:
			args = append(args, strings.TrimSpace(text[start:i]))
			start = i + 1
		}
	}

	return nil
}

// genericSlotOf is the slot of position index of the generic function or type object.
func genericSlotOf(object types.Object, index int) genericSlot {
	path := ""

	if object.Pkg() != nil {
		path = object.Pkg().Path()
	}

	return genericSlot{path: path, name: object.Name(), index: index}
}

// reportUnsizedZeroUses warns, once for each generic and array type, at the first place in the package that instantiates a generic
// over an unnamed array where converted code builds the zero of that type parameter. It runs once every file is converted.
func reportUnsizedZeroUses(fset *token.FileSet, pkg *types.Package, info *types.Info) {
	unsizedZeroLock.Lock()
	defer unsizedZeroLock.Unlock()

	// The declaration that each type parameter in the package's code belongs to. A method has names of its own for its type's.
	owners := map[*types.TypeParam]genericSlot{}

	own := func(object types.Object, list *types.TypeParamList) {
		for i := range list.Len() {
			owners[list.At(i)] = genericSlotOf(object, i)
		}
	}

	for _, object := range info.Defs {
		switch object := object.(type) {
		case *types.TypeName:
			if named, ok := object.Type().(*types.Named); ok && !object.IsAlias() {
				own(object, named.TypeParams())
			}
		case *types.Func:
			own(object, object.Signature().TypeParams())

			if recv := object.Signature().Recv(); recv != nil {
				if typ := shapeWitnessReceiverNamed(recv.Type()); typ != nil {
					own(typ, object.Signature().RecvTypeParams())
				}
			}
		}
	}

	// In source order, so that the message names the first function that builds the zero, whatever the order of the files' visits.
	params := slices.SortedFunc(maps.Keys(unsizedZeros), func(a, b *types.TypeParam) int {
		from, to := fset.Position(a.Obj().Pos()), fset.Position(b.Obj().Pos())
		return cmp.Or(strings.Compare(from.Filename, to.Filename), cmp.Compare(from.Offset, to.Offset))
	})

	for _, param := range params {
		zero := unsizedZeros[param]

		if slot, ok := owners[param]; ok {
			if _, seen := unsizedZeroSlots[slot]; !seen {
				unsizedZeroSlots[slot] = zero
			}
		}
	}

	clear(unsizedZeros)

	type instantiation struct {
		ident    *ast.Ident
		object   types.Object
		typeArgs *types.TypeList
	}

	var instantiations []instantiation

	for ident, instance := range info.Instances {
		object := info.Uses[ident]

		if fn, ok := object.(*types.Func); ok {
			object = fn.Origin()
		}

		if object != nil && instance.TypeArgs != nil {
			instantiations = append(instantiations, instantiation{ident, object, instance.TypeArgs})
		}
	}

	slices.SortFunc(instantiations, func(a, b instantiation) int { return int(a.ident.Pos() - b.ident.Pos()) })

	// NewQueue[T] passes its T to Queue[T]: an array there is one here.
	for changed := true; changed; {
		changed = false

		for _, inst := range instantiations {
			for i := range inst.typeArgs.Len() {
				zero, builds := unsizedZeroSlots[genericSlotOf(inst.object, i)]
				param, isParam := types.Unalias(inst.typeArgs.At(i)).(*types.TypeParam)

				if !builds || !isParam {
					continue
				}

				if slot, ok := owners[param]; ok {
					if _, seen := unsizedZeroSlots[slot]; !seen {
						unsizedZeroSlots[slot] = zero
						changed = true
					}
				}
			}
		}
	}

	reported := map[string]bool{}

	for _, inst := range instantiations {
		for i := range inst.typeArgs.Len() {
			zero, builds := unsizedZeroSlots[genericSlotOf(inst.object, i)]

			if _, isArray := types.Unalias(inst.typeArgs.At(i)).(*types.Array); !builds || !isArray {
				continue
			}

			array := types.TypeString(inst.typeArgs.At(i), types.RelativeTo(pkg))

			if key := zero.builder + " " + array; !reported[key] {
				reported[key] = true
				reportWarningDiagnostic(fset.Position(inst.ident.Pos()).String(), diagnosticArrayTypeArgStructZero, fmt.Sprintf(
					"the converted program panics when %s builds the zero value of its type parameter: the type argument %s is an array without a "+
						"name, and C# keeps its length in the value and not in the type; %s", zero.builder, array, arrayTypeArgWayRound(array)))
			}
		}
	}
}
