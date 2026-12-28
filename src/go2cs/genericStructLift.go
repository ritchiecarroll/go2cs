// genericStructLift.go - Gbtc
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
	"slices"
	"strings"
)

// A field of a GENERIC struct written with an unnamed struct type that names the declaration's type parameters,
// `type Queue[T any] struct{ items []struct{ v T; at int } }`, lifts to a C# struct of its own as every unnamed struct
// does, and that struct is generic over the parameters it names: `partial struct Queue_items<T>`. Go spells the type
// again wherever a method fills the field, may name the parameters differently there (`func (q *Queue[E]) …`), and
// gives `Queue[int]`'s field the type `struct{ v int; at int }`, which it writes nowhere. So a reference is resolved
// from the type itself, not from its text:
//
//   - a type written in a type parameter is matched by its SHAPE, its text with each parameter numbered in order of
//     appearance (genericStructShape), and the parameters it names are the lift's arguments in that order;
//   - an instantiated copy keeps the declaration's own field objects (types.Var.Origin), which name the lift, and its
//     arguments are read by walking the declared struct and the copy side by side.
//
// An unnamed struct behind a pointer that a function asserts, `a.(*struct{ X T })`, is recorded in the same way: another
// function makes the value, `&struct{ X E }{v}`, and the two are one Go type at one argument. An assertion of the struct
// itself copies the fields into its own type, which a pointer cannot do (collectSharedAnonTypes has the ones that name no
// type parameter). It is left out where an array can be among the lift's type arguments (arrayTypeArgumentsReach): C# writes
// [2]int and [3]int as one type, and two functions' lifts, unlike one, never took the first for the second.
//
// The unnamed struct of a generic POINTER type, `type Pair[K comparable, V any] *struct{ Key K; Val V }`, is recorded as a
// field's is. A value of such a type is made from the struct written out, `Pair[int, string](&struct{ Key int; Val string }{…})`,
// so a struct written with no type parameter that is identical to one that a pointer type of this package has at some type
// arguments names the lift too (collectGenericPointerStructs).
//
// The lifts are collected before any file is visited, so a function above the declaration, or in an earlier file,
// names one through the deferred marker a non-generic declaration's lift takes (collectPendingPackageAnonStructLifts).

// genericStructLift is one such unnamed struct.
type genericStructLift struct {
	node       *ast.StructType
	structType *types.Struct
	shape      string
	params     []*types.TypeParam // in order of appearance: the order the lift declares them in
	key        string             // names the lift in its deferred marker; no Go type's text, so it matches no signature
	name       string             // the C# name the visit gave it, without its type parameters
}

// collectGenericStructLifts records the unnamed structs the package-level generic STRUCT and POINTER declarations of the
// visited files lift. A struct inside a func signature, an interface or a type-argument list lifts by other routes, and a
// defined map or slice over one is refused by name, so neither is recorded.
func collectGenericStructLifts(files []FileEntry, info *types.Info) {
	lifts := map[*ast.StructType]*genericStructLift{}
	shapes := map[string]*genericStructLift{}
	fields := map[*types.Var]*genericStructLift{}
	pointers := map[*types.Var]bool{}

	for _, entry := range files {
		if entry.manualConversion || entry.file == nil {
			continue
		}

		for _, decl := range entry.file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)

			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)

				if !ok || typeSpec.TypeParams == nil || typeSpec.Assign.IsValid() {
					continue
				}

				switch ast.Unparen(typeSpec.Type).(type) {
				case *ast.StructType, *ast.StarExpr:
				default:
					continue
				}

				ast.Inspect(typeSpec.Type, func(node ast.Node) bool {
					switch node := node.(type) {
					case *ast.FuncType, *ast.InterfaceType, *ast.IndexExpr, *ast.IndexListExpr:
						return false
					case *ast.StructType:
						if node == typeSpec.Type {
							return true
						}

						structType, ok := info.TypeOf(node).(*types.Struct)

						if !ok {
							return true
						}

						shape, params := genericStructShape(structType)

						if len(params) == 0 {
							return true
						}

						key := fmt.Sprintf("generic %s %d", typeSpec.Name.Name, node.Pos())
						lift := &genericStructLift{node: node, structType: structType, shape: shape, params: params, key: key}
						lifts[node] = lift

						if _, seen := shapes[shape]; !seen {
							shapes[shape] = lift
						}

						for i := range structType.NumFields() {
							fields[structType.Field(i)] = lift
						}

						if _, isPointer := ast.Unparen(typeSpec.Type).(*ast.StarExpr); isPointer {
							pointers[structType.Field(0)] = true
						}
					}

					return true
				})
			}
		}
	}

	programWithoutArrays := isProgramWithoutArrayTypeArguments(files, info)

	record := func(typeExpr ast.Expr) {
		pointer, isPointer := ast.Unparen(typeExpr).(*ast.StarExpr)

		if !isPointer {
			return
		}

		node, isStruct := ast.Unparen(pointer.X).(*ast.StructType)

		if !isStruct {
			return
		}

		structType, ok := info.TypeOf(node).(*types.Struct)

		// A parameter that is erased to its pointer has no place in the lift's parameter list.
		if !ok || mentionsLocalType(structType) || len(erasedTypeParamsIn(structType)) > 0 || holdsUnnamedType(structType) {
			return
		}

		shape, params := genericStructShape(structType)

		if _, seen := shapes[shape]; seen || len(params) == 0 || arrayTypeArgumentsReach(params, programWithoutArrays) {
			return
		}

		lift := &genericStructLift{node: node, structType: structType, shape: shape, params: params, key: fmt.Sprintf("generic assertion %d", node.Pos())}
		lifts[node], shapes[shape] = lift, lift
	}

	for _, entry := range files {
		if entry.manualConversion || entry.file == nil {
			continue
		}

		ast.Inspect(entry.file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.TypeAssertExpr:
				if node.Type != nil {
					record(node.Type)
				}
			case *ast.TypeSwitchStmt:
				for _, stmt := range node.Body.List {
					if clause, ok := stmt.(*ast.CaseClause); ok {
						for _, caseType := range clause.List {
							record(caseType)
						}
					}
				}
			}

			return true
		})
	}

	packageLock.Lock()
	packageGenericStructLifts, packageGenericStructLiftShapes, packageGenericStructLiftFields = lifts, shapes, fields
	packageGenericPointerStructs = collectGenericPointerStructs(info, pointers)
	packageLock.Unlock()
}

// collectGenericPointerStructs answers the unnamed structs that the generic pointer types of this package have where the
// package writes or infers their type arguments, each without a type parameter. pointers holds the first declared field of
// every struct such a type lifts.
func collectGenericPointerStructs(info *types.Info, pointers map[*types.Var]bool) []*types.Struct {
	if len(pointers) == 0 {
		return nil
	}

	var structs []*types.Struct
	seen := map[types.Type]bool{}

	for _, value := range info.Types {
		visitTypesIn(value.Type, func(t types.Type) {
			named, ok := t.(*types.Named)

			if !ok || seen[named] || named.TypeArgs().Len() == 0 || mentionsTypeParam(named, map[types.Type]bool{}) {
				return
			}

			seen[named] = true

			visitTypesIn(named.Underlying(), func(t types.Type) {
				if structType, ok := t.(*types.Struct); ok && structType.NumFields() > 0 && pointers[structType.Field(0).Origin()] {
					structs = append(structs, structType)
				}
			})
		})
	}

	// The map has no order: of two identical ones the first declared answers.
	slices.SortStableFunc(structs, func(a, b *types.Struct) int {
		return cmp.Compare(a.Field(0).Origin().Pos(), b.Field(0).Origin().Pos())
	})

	return structs
}

// isProgramWithoutArrayTypeArguments reports whether the conversion is of a main package, whose every instantiation is in its
// own files, and none has a type argument that is or holds an array.
func isProgramWithoutArrayTypeArguments(files []FileEntry, info *types.Info) bool {
	for _, entry := range files {
		if entry.file != nil && entry.file.Name.Name != "main" {
			return false
		}
	}

	for _, instance := range info.Instances {
		for i := range instance.TypeArgs.Len() {
			if holdsArray(instance.TypeArgs.At(i)) {
				return false
			}
		}
	}

	return true
}

// arrayTypeArgumentsReach reports whether one of params can stand for a type that is or holds an array: not in a program
// without one, nor under a constraint whose every term is a basic type (`~int | ~string`).
func arrayTypeArgumentsReach(params []*types.TypeParam, programWithoutArrays bool) bool {
	if programWithoutArrays {
		return false
	}

	for _, param := range params {
		terms := typeParamTermTypes(param)

		if len(terms) == 0 {
			return true
		}

		for _, term := range terms {
			if _, isBasic := term.Underlying().(*types.Basic); !isBasic {
				return true
			}
		}
	}

	return false
}

// holdsArray reports whether t is written with an array, its type arguments included. A named type's own arrays are its own.
func holdsArray(t types.Type) bool {
	holds := false

	visitTypesIn(t, func(t types.Type) {
		if _, isArray := t.(*types.Array); isArray {
			holds = true
		}
	})

	return holds
}

// holdsUnnamedType reports whether a field of structType is written with an unnamed struct or interface. Such a one has a lift
// of its own in each function, and a value of the other function's, `struct{ Y T }{v}` for the field In, does not go into the
// field of this one's (CS1503).
func holdsUnnamedType(structType *types.Struct) bool {
	holds := false

	for i := range structType.NumFields() {
		visitTypesIn(structType.Field(i).Type(), func(t types.Type) {
			switch t := t.(type) {
			case *types.Struct:
				holds = holds || t.NumFields() > 0
			case *types.Interface:
				holds = holds || !t.Empty()
			}
		})
	}

	return holds
}

// genericStructShape is a struct type's text with each type parameter numbered in order of appearance, and the
// parameters in that order. Two structs of one shape are one Go type at the same arguments.
func genericStructShape(structType *types.Struct) (string, []*types.TypeParam) {
	var params []*types.TypeParam
	var text strings.Builder

	var write func(t types.Type)

	tuple := func(tuple *types.Tuple, variadic bool) {
		text.WriteByte('(')

		for i := range tuple.Len() {
			if variadic && i == tuple.Len()-1 {
				text.WriteString("...")
			}

			write(tuple.At(i).Type())
			text.WriteByte(',')
		}

		text.WriteByte(')')
	}

	write = func(t types.Type) {
		switch typ := types.Unalias(t).(type) {
		case *types.TypeParam:
			index := len(params)

			for i, param := range params {
				if param == typ {
					index = i
				}
			}

			if index == len(params) {
				params = append(params, typ)
			}

			fmt.Fprintf(&text, "$%d", index)
		case *types.Pointer:
			text.WriteByte('*')
			write(typ.Elem())
		case *types.Slice:
			text.WriteString("[]")
			write(typ.Elem())
		case *types.Array:
			fmt.Fprintf(&text, "[%d]", typ.Len())
			write(typ.Elem())
		case *types.Map:
			text.WriteString("map[")
			write(typ.Key())
			text.WriteByte(']')
			write(typ.Elem())
		case *types.Chan:
			fmt.Fprintf(&text, "chan%d ", typ.Dir())
			write(typ.Elem())
		case *types.Signature:
			text.WriteString("func")
			tuple(typ.Params(), typ.Variadic())
			tuple(typ.Results(), false)
		case *types.Struct:
			text.WriteString("struct{")

			for i := range typ.NumFields() {
				field := typ.Field(i)

				if !field.Exported() && field.Pkg() != nil {
					text.WriteString(field.Pkg().Path() + ".")
				}

				fmt.Fprintf(&text, "%s %t ", field.Name(), field.Embedded())
				write(field.Type())
				fmt.Fprintf(&text, " %q;", typ.Tag(i))
			}

			text.WriteByte('}')
		case *types.Interface:
			text.WriteString("interface{")

			for i := range typ.NumExplicitMethods() {
				text.WriteString(typ.ExplicitMethod(i).Id())
				write(typ.ExplicitMethod(i).Type())
				text.WriteByte(';')
			}

			for i := range typ.NumEmbeddeds() {
				write(typ.EmbeddedType(i))
				text.WriteByte(';')
			}

			text.WriteByte('}')
		case *types.Union:
			for i := range typ.Len() {
				fmt.Fprintf(&text, "|%t", typ.Term(i).Tilde())
				write(typ.Term(i).Type())
			}
		case *types.Named:
			fmt.Fprintf(&text, "%p", typ.Origin().Obj())

			for i := range typ.TypeArgs().Len() {
				text.WriteByte('[')
				write(typ.TypeArgs().At(i))
				text.WriteByte(']')
			}
		default:
			text.WriteString(typ.String())
		}
	}

	write(structType)

	return text.String(), params
}

// genericStructLiftOf returns the lift an unnamed struct type names and the lift's type arguments, or nil.
func genericStructLiftOf(structType *types.Struct) (*genericStructLift, []types.Type) {
	if structType.NumFields() == 0 {
		return nil, nil
	}

	packageLock.Lock()
	lift := packageGenericStructLiftFields[structType.Field(0).Origin()]
	any := len(packageGenericStructLifts) > 0
	packageLock.Unlock()

	if lift != nil {
		args := make([]types.Type, len(lift.params))

		if !matchTypeArguments(lift.structType, structType, lift.params, args) {
			return nil, nil
		}

		return lift, args
	}

	if !any {
		return nil, nil
	}

	shape, params := genericStructShape(structType)

	if len(params) == 0 {
		packageLock.Lock()
		structs := packageGenericPointerStructs
		packageLock.Unlock()

		for _, instance := range structs {
			if instance != structType && types.Identical(instance, structType) {
				return genericStructLiftOf(instance)
			}
		}

		return nil, nil
	}

	packageLock.Lock()
	lift = packageGenericStructLiftShapes[shape]
	packageLock.Unlock()

	if lift == nil {
		return nil, nil
	}

	args := make([]types.Type, len(params))

	for i, param := range params {
		args[i] = param
	}

	return lift, args
}

// matchTypeArguments reads into args what each of params stands for in instance, a copy of the declared type. Every
// parameter is named in the declared type, so a match fills args.
func matchTypeArguments(declared, instance types.Type, params []*types.TypeParam, args []types.Type) bool {
	declared, instance = types.Unalias(declared), types.Unalias(instance)

	if param, ok := declared.(*types.TypeParam); ok {
		for i := range params {
			if params[i] == param {
				if args[i] == nil {
					args[i] = instance
				}

				return true
			}
		}

		return false
	}

	match := func(declared, instance types.Type) bool {
		return matchTypeArguments(declared, instance, params, args)
	}

	tuples := func(declared, instance *types.Tuple) bool {
		if declared.Len() != instance.Len() {
			return false
		}

		for i := range declared.Len() {
			if !match(declared.At(i).Type(), instance.At(i).Type()) {
				return false
			}
		}

		return true
	}

	switch declared := declared.(type) {
	case *types.Pointer:
		instance, ok := types.Unalias(instance).(*types.Pointer)
		return ok && match(declared.Elem(), instance.Elem())
	case *types.Slice:
		instance, ok := instance.(*types.Slice)
		return ok && match(declared.Elem(), instance.Elem())
	case *types.Array:
		instance, ok := instance.(*types.Array)
		return ok && match(declared.Elem(), instance.Elem())
	case *types.Map:
		instance, ok := instance.(*types.Map)
		return ok && match(declared.Key(), instance.Key()) && match(declared.Elem(), instance.Elem())
	case *types.Chan:
		instance, ok := instance.(*types.Chan)
		return ok && match(declared.Elem(), instance.Elem())
	case *types.Signature:
		instance, ok := instance.(*types.Signature)
		return ok && tuples(declared.Params(), instance.Params()) && tuples(declared.Results(), instance.Results())
	case *types.Struct:
		instance, ok := instance.(*types.Struct)

		if !ok || declared.NumFields() != instance.NumFields() {
			return false
		}

		for i := range declared.NumFields() {
			if !match(declared.Field(i).Type(), instance.Field(i).Type()) {
				return false
			}
		}

		return true
	case *types.Interface:
		instance, ok := instance.(*types.Interface)

		if !ok || declared.NumExplicitMethods() != instance.NumExplicitMethods() || declared.NumEmbeddeds() != instance.NumEmbeddeds() {
			return false
		}

		for i := range declared.NumExplicitMethods() {
			if !match(declared.ExplicitMethod(i).Type(), instance.ExplicitMethod(i).Type()) {
				return false
			}
		}

		for i := range declared.NumEmbeddeds() {
			if !match(declared.EmbeddedType(i), instance.EmbeddedType(i)) {
				return false
			}
		}

		return true
	case *types.Named:
		instance, ok := instance.(*types.Named)

		if !ok || declared.TypeArgs().Len() != instance.TypeArgs().Len() {
			return false
		}

		for i := range declared.TypeArgs().Len() {
			if !match(declared.TypeArgs().At(i), instance.TypeArgs().At(i)) {
				return false
			}
		}
	}

	return true
}

// genericStructLiftName spells the reference an unnamed struct type makes to a generic declaration's lift,
// `Queue_items<nint>`, or "" for any other type. The name is the deferred marker until the declaration is visited.
func (v *Visitor) genericStructLiftName(t types.Type) string {
	structType, ok := t.(*types.Struct)

	if !ok {
		return ""
	}

	lift, args := genericStructLiftOf(structType)

	if lift == nil {
		return ""
	}

	names := make([]string, len(args))

	for i, arg := range args {
		if arg == nil {
			return ""
		}

		names[i] = v.getCSharpTypeName(arg)
	}

	packageLock.Lock()
	name := lift.name
	packageLock.Unlock()

	if name == "" {
		name = dynamicTypeMarker(lift.key)
	}

	return name + liftedTypeParamList(names)
}

// genericStructLiftDeclaration returns the lift structType is the declaration of, or nil.
func genericStructLiftDeclaration(structType *ast.StructType) *genericStructLift {
	packageLock.Lock()
	defer packageLock.Unlock()

	return packageGenericStructLifts[structType]
}

// genericStructLiftParamNames answers the names of the type parameters in every declaration of the lift's shape.
func genericStructLiftParamNames(lift *genericStructLift) []string {
	packageLock.Lock()
	defer packageLock.Unlock()

	var names []string

	for _, declaration := range packageGenericStructLifts {
		if declaration.shape == lift.shape {
			for _, param := range declaration.params {
				names = append(names, param.Obj().Name())
			}
		}
	}

	return names
}

// reusableGenericStructLift returns the name of an earlier declaration's lift of the same shape, which is the same Go
// type, where this one may take it: name is the lift this declaration would declare, and a member whose name needs a
// public type takes only a lift declared public (visitStructType's rule for a lift that closes over nothing).
func reusableGenericStructLift(lift *genericStructLift, name string) string {
	packageLock.Lock()
	first := packageGenericStructLiftShapes[lift.shape]
	existing := ""

	if first != nil && first != lift {
		existing = first.name
	}

	packageLock.Unlock()

	if existing == "" || liftNameNeedsPublicType(name) && !liftDeclaredPublic(existing) {
		return ""
	}

	return existing
}

// recordGenericStructLift records the name the visit gave a lift, for the references after it, and for the markers of
// those before it.
func recordGenericStructLift(lift *genericStructLift, name string) {
	packageLock.Lock()
	defer packageLock.Unlock()

	lift.name = name
	packageDeclaredAnonStructLiftNames[lift.key] = name
}
