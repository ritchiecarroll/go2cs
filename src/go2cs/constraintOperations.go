// constraintOperations.go - Gbtc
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
	"sort"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// In the case of generic constraints, restrictions in C# work somewhat differently than in Go. In C# a constraint
// can be a class, an interface and a few special cases. In Go, all constraints are interfaces and can be restricted
// to types, i.e., structs and heap-allocated types alike. Since at the point of the C# code conversion Go will have
// already parsed and validated the code, we can assume that all the type-based constraints will have been satisfied.
// Also, any defined method-set constraints will be handled as normal for existing interface conversion handling.
// The remaining step to be handled is to determine the set of operators that all types in the constraint type-set
// have in common, which is the set of operators that the C# code will need to account for. There are five sets of
// operators to be considered: Sum, Arithmetic, Integer, Comparison and Ordered. See "Operators" section in the Go
// specification for more details: https://go.dev/ref/spec#Operators

/*
	Sum operator:
	+    sum                    integers, floats, complex values, string

	Arithmetic operators:
	-    difference             integers, floats, complex values
	*    product                integers, floats, complex values
	/    quotient               integers, floats, complex values

	Integer operators:
	%    remainder              integers
	&    bitwise AND            integers
	|    bitwise OR             integers
	^    bitwise XOR            integers
	&^   bit clear (AND NOT)    integers
	<<   left shift             integer << integer >= 0
	>>   right shift            integer >> integer >= 0

	Comparison operators:
	==    equal                 [comparable types]
	!=    not equal             [comparable types]

	Ordered operators:
	<     less                  [ordered types]
	<=    less or equal         [ordered types]
	>     greater               [ordered types]
	>=    greater or equal      [ordered types]

	[comparable types]:         bool, integers, floats, complex values, string, pointer, channel, struct, array
	[ordered types]:            integers, floats, string
*/

// ConstraintType represents the possible range of constraint types
// in Go where operators can be applied.
type ConstraintType int

// Comparable types are the widest set of types that can be used with the
// `==` and `!=` operators. Each type in Go that can support these operators
// should be represented by a unique enum value here:

const (
	Invalid ConstraintType = iota
	Bool
	Int
	Int8
	Int16
	Int32
	Int64
	Uint
	Uint8
	Uint16
	Uint32
	Uint64
	Uintptr
	Float32
	Float64
	Complex64
	Complex128
	String
	Pointer
	Array
	Channel
	Struct
	// Slice is a member that supports NO operator: Go compares a slice only against nil, and it has no +
	// or <. It must still be a member, because a type set gets an operator only when EVERY member supports
	// it, and a member that contributed nothing let its partners decide alone: `net.IP | string` lifted
	// string's +, == and < onto a slice (H7 class D, crypto/x509's nameConstraintsSet, CS0315). Map,
	// Function and interface terms take Invalid for the same reason; it sits in no operator set either.
	Slice
)

// OperatorSet represents the set of operators that can be applied to
// the types in the constraint type set.
type OperatorSet int

const (
	// SumOperator represents the `+` operator
	SumOperator OperatorSet = iota

	// ArithmeticOperators represents the `-`, `*`, `/` operators
	ArithmeticOperators

	// IntegerOperators represents the `%`, `&`, `|`, `^`, `&^`, `<<`, `>>` operators
	IntegerOperators

	// ComparableOperators represents the `==`, `!=` operators
	ComparableOperators

	// OrderedOperators represents the `<`, `<=`, `>`, `>=` operators
	OrderedOperators
)

// operators is a map of operator sets to the operators string representations.
// Only valid C# operators are defined here, so "&^" is not included.
var operators = map[OperatorSet][]string{
	SumOperator:         {"+"},
	ArithmeticOperators: {"-", "*", "/"},
	IntegerOperators:    {"%", "&", "|", "^", "<<", ">>"},
	ComparableOperators: {"==", "!="},
	OrderedOperators:    {"<", "<=", ">", ">="},
}

// sumOperatorTypes are types that can be used with the sum operator, i.e.,
// `+`, which includes all numeric types plus strings.
var sumOperatorTypes = hashset.NewHashSet([]ConstraintType{
	Int, Int8, Int16, Int32, Int64, Uint, Uint8, Uint16, Uint32, Uint64,
	Float32, Float64, Complex64, Complex128, String,
})

// arithmeticOperatorTypes are types that can be used with arithmetic operators,
// i.e.: `-`, `*`, `/`, which includes all numeric types.
var arithmeticOperatorTypes = hashset.NewHashSet([]ConstraintType{
	Int, Int8, Int16, Int32, Int64, Uint, Uint8, Uint16, Uint32, Uint64,
	Float32, Float64, Complex64, Complex128,
})

// integerOperatorTypes are types that can be used with integer arithmetic
// operators, i.e.: `%`, `&`, `|`, `^`, `&^`, `<<`, `>>`
var integerOperatorTypes = hashset.NewHashSet([]ConstraintType{
	Int, Int8, Int16, Int32, Int64, Uint, Uint8, Uint16, Uint32, Uint64,
})

// comparableOperatorTypes are types that can be compared for equality, i.e.,
// those that support the `==` and `!=` operators. This is the widest set of
// supported operator types.
//
// ⚠ Widest here means widest that the LIFT can express, which is narrower than Go's `==`. These
// sets decide whether `IEqualityOperators<T, T, bool>` is written into a C# `where` clause, and
// that constraint is a claim about the type ARGUMENT implementing a BCL interface — not about the
// operator being available. The composite Go kinds Go compares perfectly well (Pointer, Channel,
// Array, Struct) implement nothing of the sort: golib's `ж<T>`/`channel<T>`/`array<T>` and every
// `[GoType]` struct compare through Equals/AreEqual, never through `op_Equality`. Lifting for them
// therefore produced a constraint NO instantiation can satisfy — CS0315 at every call site, with
// the diagnostic naming the concrete type rather than the constraint that cannot admit it.
//
// The corpus witness is runtime/pprof's `testProfileRecordNullPadding[T runtime.StackRecord |
// runtime.MemProfileRecord | runtime.BlockProfileRecord]`, whose five call sites were the whole of
// that package's 174-verdict build wall. It is also the ONLY converter-emitted IEqualityOperators
// clause in the corpus that is not on a numeric or ordered union (censused at the fix), which is
// the shape's own signature: a composite type set lifts the comparable operators ALONE, with no
// arithmetic siblings, because it is a subset of no other set here.
//
// The array-core constraint branch in getGenericDefinition already suppressed the same spurious
// lift by hand (`suppressLiftedConstraints`, ~[N]E). Removing the composite kinds states that rule
// once, where the operator sets are defined, instead of per constraint SHAPE — a union of named
// array types took no such branch. Go's own comparability is unaffected: the checker validated
// every instantiation before conversion, and emitted equality on a type parameter routes through
// AreEqual, exactly as the built-in `comparable` arm already documents.
//
// BOOL is out for the same reason. System.Boolean implements no IEqualityOperators, and neither does a
// defined bool type's [GoType] struct, so a type set holding bool lifted a constraint that no bool argument
// satisfies: CS0315 at every call (otel's attribute/internal `sliceElem`, `bool | int64 | float64 | string`;
// H's wall 8). Equality on such a T already routes through AreEqual, so nothing in a generic body needed it.
var comparableOperatorTypes = hashset.NewHashSet([]ConstraintType{
	Int, Int8, Int16, Int32, Int64, Uint, Uint8, Uint16, Uint32, Uint64,
	Float32, Float64, Complex64, Complex128, String,
})

// orderedOperatorTypes are types that can be ordered, i.e., those that support
// the `<`, `<=`, `>`, `>=` operators. This is a subset of the comparable types.
var orderedOperatorTypes = hashset.NewHashSet([]ConstraintType{
	Int, Int8, Int16, Int32, Int64, Uint, Uint8, Uint16, Uint32, Uint64,
	Float32, Float64, String,
})

// getOperatorSet takes a set of constraint types and returns the set of
// operators that can be applied to those types. This is used to determine
// which operators can be used in generic functions and methods.
func getOperatorSet(constraintTypes hashset.HashSet[ConstraintType]) hashset.HashSet[OperatorSet] {
	operatorSet := hashset.HashSet[OperatorSet]{}

	// An empty constraint type set (e.g. a slice or map constraint) supports no
	// lifted operators. Without this guard the empty set would count as a subset
	// of every operator-type set below and incorrectly gain all operators.
	if constraintTypes.IsEmpty() {
		return operatorSet
	}

	if constraintTypes.IsSubsetOfSet(comparableOperatorTypes) {
		operatorSet.Add(ComparableOperators)
	}

	if constraintTypes.IsSubsetOfSet(orderedOperatorTypes) {
		operatorSet.Add(OrderedOperators)
	}

	if constraintTypes.IsSubsetOfSet(arithmeticOperatorTypes) {
		operatorSet.Add(ArithmeticOperators)
	}

	if constraintTypes.IsSubsetOfSet(integerOperatorTypes) {
		operatorSet.Add(IntegerOperators)
	}

	if constraintTypes.IsSubsetOfSet(sumOperatorTypes) {
		operatorSet.Add(SumOperator)
	}

	return operatorSet
}

// getOperatorSetAsString takes a set of operator sets and returns a string
// representation of the operators in those sets.
func getOperatorSetAsString(operatorSets hashset.HashSet[OperatorSet]) string {
	operatorSetKeys := operatorSets.Keys()

	sort.Slice(operatorSetKeys, func(i, j int) bool {
		return int(operatorSetKeys[i]) < int(operatorSetKeys[j])
	})

	results := []string{}

	for _, opSet := range operatorSetKeys {
		results = append(results, operators[opSet]...)
	}

	if len(results) == 0 {
		return "none"
	}

	return strings.Join(results, ", ")
}

// getOperatorSetAttributes takes a set of operator sets and returns a string
// representation of the attribute targets of those sets.
func getOperatorSetAttributes(operatorSets hashset.HashSet[OperatorSet]) string {
	operatorSetKeys := operatorSets.Keys()

	sort.Slice(operatorSetKeys, func(i, j int) bool {
		return int(operatorSetKeys[i]) < int(operatorSetKeys[j])
	})

	targets := []string{}

	for _, opSet := range operatorSetKeys {
		var setName string

		switch opSet {
		case SumOperator:
			setName = "Sum"
		case ArithmeticOperators:
			setName = "Arithmetic"
		case IntegerOperators:
			setName = "Integer"
		case ComparableOperators:
			setName = "Comparable"
		case OrderedOperators:
			setName = "Ordered"
		default:
			setName = ""
		}

		if len(setName) > 0 {
			targets = append(targets, setName)
		}
	}

	return strings.Join(targets, ", ")
}

// getLiftedConstraints takes a constraint type and its name and returns the
// lifted C# operator constraints for that type.
func (v *Visitor) getLiftedConstraints(typ types.Type, name string) string {
	typeConstraints := v.getConstraintTypeSetFromType(typ)
	operatorSets := getOperatorSet(typeConstraints)

	operatorSetKeys := operatorSets.Keys()

	sort.Slice(operatorSetKeys, func(i, j int) bool {
		return int(operatorSetKeys[i]) < int(operatorSetKeys[j])
	})

	liftedConstraints := []string{}

	for _, opSet := range operatorSetKeys {
		var constraints []string

		switch opSet {
		case SumOperator:
			constraints = []string{
				fmt.Sprintf("IAdditionOperators<%s, %s, %s>", name, name, name),
			}
		case ArithmeticOperators:
			constraints = []string{
				fmt.Sprintf("ISubtractionOperators<%s, %s, %s>", name, name, name),
				fmt.Sprintf("IMultiplyOperators<%s, %s, %s>", name, name, name),
				fmt.Sprintf("IDivisionOperators<%s, %s, %s>", name, name, name),
				// `i++` / `i--` on a type parameter (reflect rangeNum's loop, CS0023) binds
				// these. They live in the numeric-only Arithmetic set — NOT the
				// string-including Sum set (@string implements neither). Mirrors the
				// go2cs-gen InterfaceTypeTemplate "Arithmetic" list — keep the two in sync.
				fmt.Sprintf("IIncrementOperators<%s>", name),
				fmt.Sprintf("IDecrementOperators<%s>", name),
				// Unary `-x` on a type parameter (math/rand/v2's
				// `keep[T int | uint | … | uint64](x T) T { return -x }`, CS0023). Numeric-only,
				// like increment/decrement — @string has no negation. Every .NET primitive numeric
				// satisfies this through INumberBase; a go2cs-gen NAMED numeric type satisfies it
				// because NumericTypeTemplate now emits the operator for unsigned types too (as
				// Go's wrap-around `0 - x`) — keep the three lists in sync.
				fmt.Sprintf("IUnaryNegationOperators<%s, %s>", name, name),
			}
		case IntegerOperators:
			constraints = []string{
				fmt.Sprintf("IModulusOperators<%s, %s, %s>", name, name, name),
				fmt.Sprintf("IBitwiseOperators<%s, %s, %s>", name, name, name),
				// The shift-count type parameter is `int`, matching the BCL: every binary
				// integer implements IShiftOperators<TSelf, int, TSelf> (only `int` itself
				// also satisfies the self-typed shape). The emitted shift form is
				// `x << (int)(k)` (intCastOperand coerces every shift count to int), so this
				// is exactly the shape a generic body requires (strconv bsearch
				// ~uint16|~uint32 — CS0315 on ushort/uint instantiations).
				fmt.Sprintf("IShiftOperators<%s, int, %s>", name, name),
			}
		case ComparableOperators:
			constraints = []string{
				fmt.Sprintf("IEqualityOperators<%s, %s, bool>", name, name),
			}
		case OrderedOperators:
			constraints = []string{
				fmt.Sprintf("IComparisonOperators<%s, %s, bool>", name, name),
			}
		default:
			constraints = []string{}
		}

		for _, constraint := range constraints {
			liftedConstraints = append(liftedConstraints, numericsConstraint(constraint))
		}
	}

	return strings.Join(liftedConstraints, ", ")
}

// isTypeConstraint determines if an interface type or type expression represents a type constraint
func (v *Visitor) isTypeConstraint(expr ast.Expr) (bool, int) {
	// Check if we're dealing with an interface type
	if ifaceType, ok := expr.(*ast.InterfaceType); ok {
		// Empty interface{} is not a type constraint
		if len(ifaceType.Methods.List) == 0 {
			return false, 0
		}

		// Check if any method in the interface is an embedded type constraint
		for _, method := range ifaceType.Methods.List {
			// If there's no name, it's an embedded type
			if len(method.Names) == 0 {
				// Check if this embedded type is a constraint
				if ok, count := v.exprIsTypeConstraint(method.Type); ok {
					return true, count
				}
			}
		}

		return false, 0
	}

	// If it's not an interface type, check if it's a constraint directly
	return v.exprIsTypeConstraint(expr)
}

// exprIsTypeConstraint determines if a expression represents a type constraint
func (v *Visitor) exprIsTypeConstraint(expr ast.Expr) (bool, int) {
	// An alias of a pointer type (`Ptr[T]` under `type Ptr[T any] = *T`, an instantiated generic alias the cases
	// below do not see) is the pointer term itself, as the StarExpr case.
	if termType := v.info.TypeOf(expr); termType != nil {
		if _, isAlias := termType.(*types.Alias); isAlias {
			if _, isPointer := types.Unalias(termType).(*types.Pointer); isPointer {
				return true, 0
			}
		}
	}

	switch t := expr.(type) {
	case *ast.UnaryExpr:
		// Check for the ~ operator, an approximate type constraint
		return t.Op == token.TILDE, 0

	case *ast.BinaryExpr:
		// If it's a binary expression with | operator, it's a union type constraint
		return t.Op == token.OR, 0

	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.StructType:
		// Any other type literal that stands alone (`interface{ []byte }`, no tilde and no union) is a term as well.
		// It was emitted as a base of the interface, `slice<byte>` (CS0527). An array still is, and a struct that holds one: a
		// type parameter with such an argument has zero values of length 0 in some forms, with no message (Known issues).
		return !typeNeedsValueClone(v.info.TypeOf(expr)), 0

	case *ast.StarExpr:
		// A pointer type literal (`interface{ *T }`) is a type-set term, not an embeddable
		// interface — without this it rode the embedded-interface path and emitted an interface
		// inheriting the struct ж<T> (CS0527). The declaration keeps the constraint-comment
		// convention; its USE sites erase (see pointerCoreConstraint).
		return true, 0

	case *ast.Ident, *ast.SelectorExpr:
		// For named types, we check if they're type constraints
		// by looking at their type definition
		obj := v.info.TypeOf(expr)

		if obj != nil {
			if ok, count := v.typeIsTypeConstraint(obj); ok {
				return true, count
			}
		}
	}

	return false, 0
}

// isConstraintInterface checks if an interface represents a type constraint
func (v *Visitor) isConstraintInterface(iface *types.Interface) (bool, int) {
	for i := range iface.NumEmbeddeds() {
		if ok, _ := v.typeIsTypeConstraint(iface.EmbeddedType(i)); ok {
			return true, iface.NumMethods()
		}
	}

	return false, 0
}

// typeIsTypeConstraint determines if a type represents a type constraint
func (v *Visitor) typeIsTypeConstraint(typ types.Type) (bool, int) {
	switch t := typ.(type) {
	case *types.Interface:
		return v.isConstraintInterface(t)

	case *types.Union:
		// Union types are always constraints
		return true, 0

	case *types.Named:
		// For a named type, recursively check its underlying type
		return v.typeIsTypeConstraint(t.Underlying())

	case *types.Alias:
		// An alias is what it denotes. Without this arm an embedded alias of an interface
		// (google.golang.org/protobuf's `type ExtensionDescriptor = FieldDescriptor`, embedded in
		// ExtensionTypeDescriptor) fell to the default arm, read as a type-set term, and turned the
		// embedding interface into a constraint, `ExtensionTypeDescriptor<ΔT>`, that no plain use
		// could name (CS0305).
		return v.typeIsTypeConstraint(types.Unalias(t))

	case *types.TypeParam:
		// Type parameters themselves aren’t constraints
		return false, 0

	default:
		// Any other concrete type (basic, map, slice, channel, array, etc.)
		// is a valid type literal constraint
		return true, 0
	}
}

// getConstraintTypeSetFromExpr collects all underlying type constraints
func (v *Visitor) getConstraintTypeSetFromExpr(expr ast.Expr) hashset.HashSet[ConstraintType] {
	var results []types.Type

	// Helper to process expressions recursively
	var process func(ast.Expr)

	process = func(e ast.Expr) {
		switch t := e.(type) {
		case *ast.UnaryExpr:
			// For ~ operator, we need to process the underlying type
			// meaning "any type whose underlying type is X"
			if t.Op == token.TILDE {
				// Get the type information for the operand
				operandType := v.info.TypeOf(t.X)

				if operandType == nil {
					// Fallback to processing the expression directly
					process(t.X)
				} else {
					results = append(results, operandType)
				}

				return
			}

		case *ast.BinaryExpr:
			if t.Op == token.OR {
				// Process both sides of the OR expression
				process(t.X)
				process(t.Y)
				return
			}

		case *ast.Ident:
			obj := v.info.Uses[t]
			if typeName, ok := obj.(*types.TypeName); ok {
				typ := typeName.Type()
				underlying := typ.Underlying()

				if iface, isIface := underlying.(*types.Interface); isIface {
					if !iface.Empty() {
						// It's an interface type set, so recursively extract its embedded constraints
						results = append(results, v.getConstraintsFromType(typ)...)
					}

					return
				}

				// Every other named term is a MEMBER of the type set and is added as itself, whatever its
				// underlying kind: getConstraintTypeSet classifies it by that kind. A named slice (an `IP`
				// declared beside the interface) was skipped here, so it never reached the set at all.
				results = append(results, typ)
			}

		case *ast.SelectorExpr:
			sel := v.info.Uses[t.Sel]
			if typeName, ok := sel.(*types.TypeName); ok {
				typ := typeName.Type()
				underlying := typ.Underlying()

				// Another package's constraint holds the terms of its type set, as one of this package does: `cmp.Ordered`
				// beside a method gave the constraint no operator (CS0019, CS0314).
				if iface, isIface := underlying.(*types.Interface); isIface && !iface.IsMethodSet() && !isPredeclaredComparable(typ) {
					results = append(results, v.getConstraintsFromType(typ)...)
				} else {
					results = append(results, typ)
				}
			}

		case *ast.InterfaceType:
			for _, method := range t.Methods.List {
				if len(method.Names) == 0 {
					// It's an embedded type
					process(method.Type)
				}
			}

		// Handle composite types in AST directly
		case *ast.StarExpr, *ast.ArrayType, *ast.ChanType, *ast.StructType, *ast.MapType, *ast.FuncType:
			// If we encounter one of these directly in the AST, try to get its type
			if typeInfo := v.info.TypeOf(t); typeInfo != nil {
				results = append(results, typeInfo)
			}
		default:
			results = append(results, types.Default(nil))
		}
	}

	process(expr)

	// Convert the type results to a HashSet of ConstraintType
	return getConstraintTypeSet(results)
}

// getConstraintsFromType recursively collects the concrete underlying types from a given types.Type,
// ensuring that union types (and similar constructs) are fully expanded.
func (v *Visitor) getConstraintsFromType(typ types.Type) []types.Type {
	var constraints []types.Type

	switch t := typ.(type) {
	case *types.Named:
		// Check if the underlying type is a composite type
		underlying := t.Underlying()
		switch underlying.(type) {
		case *types.Pointer, *types.Array, *types.Chan, *types.Struct:
			// Composite types are valid constraints, add the named type directly
			constraints = append(constraints, t)
		default:
			// For other named types, continue recursing into the underlying type
			constraints = append(constraints, v.getConstraintsFromType(underlying)...)
		}

	case *types.Interface:
		// If it's an interface type set, iterate over embedded types.
		// This covers the case where the interface inherits constraints.
		if narrowed := narrowedConstraintTerms(t); narrowed != nil {
			for _, term := range narrowed {
				constraints = append(constraints, v.getConstraintsFromType(term.typ)...)
			}
		} else if !t.Empty() {
			for i := range t.NumEmbeddeds() {
				embedded := t.EmbeddedType(i)
				constraints = append(constraints, v.getConstraintsFromType(embedded)...)
			}
		} else {
			// Otherwise, treat the interface itself as a constraint.
			constraints = append(constraints, t)
		}

	case *types.Union:
		// Instead of returning the union type directly, recursively extract its terms.
		for i := range t.Len() {
			term := t.Term(i) // Each term has a .Type field.
			constraints = append(constraints, v.getConstraintsFromType(term.Type())...)
		}

	case *types.Alias:
		// An alias stands for the type it names (`type NumAlias = Number` embedded in a constraint, a union term
		// `NumAlias | ~string`, an alias of an instantiated method-set interface `type IntGetter = Getter[int]`), so
		// its terms are that type's. Taken as one term of its own it held no operators, which emptied a nested
		// alias's arithmetic (CS0019) and sent a method-set alias to the composite arm's `new()` (CS1929, CS0310).
		constraints = append(constraints, v.getConstraintsFromType(types.Unalias(t))...)

	case *types.Pointer, *types.Array, *types.Chan, *types.Struct:
		// These composite types are valid constraints, add them directly
		constraints = append(constraints, t)

	default:
		// For any other concrete type (basic, etc.), add it directly.
		constraints = append(constraints, t)
	}

	return constraints
}

func (v *Visitor) getConstraintTypeSetFromType(typ types.Type) hashset.HashSet[ConstraintType] {
	return getConstraintTypeSet(v.getConstraintsFromType(typ))
}

// constraintTypeSetIsInexpressible reports whether a constraint names a real Go type set that no C#
// `where` clause can express — every term is a COMPOSITE kind (struct, array, pointer, channel), so
// the terms share no liftable operator (see comparableOperatorTypes) and no single golib interface
// covers them.
//
// It is deliberately the LAST question getGenericDefinition asks, after every shape with an answer
// (`string | []byte`, slice, array-core, map, channel, func, the bare `string`/`[]byte`/`comparable`
// cases) has been tried, so it never intercepts a constraint that has an emission. An EMPTY type set
// is not this: that is a method-set or unconstrained interface, which the arms after the chain
// handle on their own terms.
func (v *Visitor) constraintTypeSetIsInexpressible(constraint types.Type) bool {
	typeSet := v.getConstraintTypeSetFromType(constraint)

	if typeSet.IsEmpty() {
		return false
	}

	return getOperatorSet(typeSet).IsEmpty()
}

func getConstraintTypeSet(constraintTypes []types.Type) hashset.HashSet[ConstraintType] {
	// Convert the type results to a HashSet of ConstraintType
	constraintTypeSet := hashset.HashSet[ConstraintType]{}

	for _, typ := range constraintTypes {
		switch t := typ.(type) {
		case *types.Basic:
			switch t.Kind() {
			case types.Bool:
				constraintTypeSet.Add(Bool)
			case types.Int:
				constraintTypeSet.Add(Int)
			case types.Int8:
				constraintTypeSet.Add(Int8)
			case types.Int16:
				constraintTypeSet.Add(Int16)
			case types.Int32:
				constraintTypeSet.Add(Int32)
			case types.Int64:
				constraintTypeSet.Add(Int64)
			case types.Uint:
				constraintTypeSet.Add(Uint)
			case types.Uint8:
				constraintTypeSet.Add(Uint8)
			case types.Uint16:
				constraintTypeSet.Add(Uint16)
			case types.Uint32:
				constraintTypeSet.Add(Uint32)
			case types.Uint64:
				constraintTypeSet.Add(Uint64)
			case types.Float32:
				constraintTypeSet.Add(Float32)
			case types.Float64:
				constraintTypeSet.Add(Float64)
			case types.Complex64:
				constraintTypeSet.Add(Complex64)
			case types.Complex128:
				constraintTypeSet.Add(Complex128)
			case types.String:
				constraintTypeSet.Add(String)
			}
		case *types.Pointer:
			constraintTypeSet.Add(Pointer)
		case *types.Array:
			// Arrays are comparable in Go when their element type is comparable.
			constraintTypeSet.Add(Array)
		case *types.Slice:
			// Slices are not comparable in Go (only against nil): a member in no operator set.
			constraintTypeSet.Add(Slice)
		case *types.Chan:
			constraintTypeSet.Add(Channel)
		case *types.Struct:
			constraintTypeSet.Add(Struct)
		case *types.Named:
			// A named member supports exactly the operators of its underlying type, as Go types it: a named
			// struct is a Struct, a named int an Int, a named slice (net.IP) a Slice. Only the struct case
			// was classified, so every other named member contributed nothing to the set.
			constraintTypeSet.UnionWithSet(getConstraintTypeSet([]types.Type{t.Underlying()}))
		default:
			constraintTypeSet.Add(Invalid)
		}
	}

	return constraintTypeSet
}

// pointerCoreConstraint reports whether the type parameter's constraint type-set is a single,
// non-tilde pointer term (`[P *T]`), returning the pointer type. Such a term's type set is a
// singleton — P is definitionally its pointer type at every instantiation (Go spec, "Interface
// types") — so the emission ERASES P: it is dropped from the C# generic parameter list and every
// occurrence renders as the pointer type itself (`ж<T>`), letting the normal pointer machinery
// (deref alias, escape heap box, argument passing) apply unchanged. Approximate (`~*T`), union,
// and method-carrying pointer constraints are declined (zero stdlib occurrences; callers keep
// the current emission and warn): a named pointer type emits as a `[GoType("ж<E>")]` wrapper
// class, which is not identity with `ж<E>`. See DESIGN-pointer-core-typeparam.md.
func pointerCoreConstraint(typeParam *types.TypeParam) (*types.Pointer, bool) {
	if typeParam == nil {
		return nil, false
	}

	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	if !ok {
		return nil, false
	}

	if pointer, ok := interfacePointerTerm(iface, 0); ok {
		return pointer, true
	}

	return pointerMethodCore(typeParam)
}

// pointerMethodCore reports the pointer-method constraint idiom, `[T any, PT interface{ *T; M() }]` (inline or named,
// Go's own generics proposal teaches it): a constraint whose type set is the single non-tilde pointer term `*T`, T a
// type parameter of the same declaration, beside methods. Its type set is still the singleton *T, so the parameter is
// erased to `ж<T>` exactly as a methodless `[P *T]` is, and its methods are carried by a shape witness over the box
// (shapeWitness.go), since C# cannot call them on a box of an unknown T.
func pointerMethodCore(typeParam *types.TypeParam) (*types.Pointer, bool) {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 {
		return nil, false
	}

	pointer, ok := interfacePointerTermBesideMethods(iface, 0)

	if !ok {
		return nil, false
	}

	if elem, ok := types.Unalias(pointer.Elem()).(*types.TypeParam); !ok || elem == typeParam {
		return nil, false
	}

	return pointer, true
}

// interfacePointerTermBesideMethods finds the single non-tilde pointer term of an interface that may also carry
// methods: every embedded element is that one term, or an interface contributing methods only (none, or the same
// single term, nested). Any second term, a tilde or a non-pointer term declines.
func interfacePointerTermBesideMethods(iface *types.Interface, depth int) (*types.Pointer, bool) {
	if depth > 8 {
		return nil, false
	}

	var found *types.Pointer

	take := func(pointer *types.Pointer) bool {
		if found != nil {
			return false
		}

		found = pointer
		return true
	}

	for i := range iface.NumEmbeddeds() {
		// An embedded alias of the pointer (`interface{ Ptr[T]; M() }`, `type Ptr[T any] = *T`) is the pointer.
		switch embedded := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			if embedded.Len() != 1 || embedded.Term(0).Tilde() {
				return nil, false
			}

			// An alias of the pointer (`type Ptr[T any] = *T`, `interface{ Ptr[T]; M() }`) is the pointer: go/types keeps
			// the alias in the term.
			pointer, ok := types.Unalias(embedded.Term(0).Type()).(*types.Pointer)

			if !ok || !take(pointer) {
				return nil, false
			}
		case *types.Pointer:
			if !take(embedded) {
				return nil, false
			}
		default:
			nested, ok := embedded.Underlying().(*types.Interface)

			if !ok {
				return nil, false
			}

			if nested.IsMethodSet() {
				continue
			}

			pointer, ok := interfacePointerTermBesideMethods(nested, depth+1)

			if !ok || !take(pointer) {
				return nil, false
			}
		}
	}

	return found, found != nil
}

// interfacePointerTerm reports whether the interface's type-set is a single non-tilde pointer
// term, unwrapping a NAMED (or aliased) constraint interface embedded inside another —
// `interface{ PtrOf[X] }` must resolve identically to the direct `PtrOf[X]` spelling (both name
// the same singleton type set). The depth cap guards degenerate self-referential constraint
// shapes; real constraints nest one or two levels.
func interfacePointerTerm(iface *types.Interface, depth int) (*types.Pointer, bool) {
	if depth > 8 || iface.NumMethods() > 0 {
		return nil, false
	}

	// The type set is the one element that adds a term: an element beside it that adds none (`any`, `comparable`, a
	// methodless interface with no terms) leaves the set as it is, so `interface{ *int; any }` is `[P *int]`.
	var term types.Type

	for i := range iface.NumEmbeddeds() {
		if embeddedAddsNoTerm(iface.EmbeddedType(i), 0) {
			continue
		}

		if term != nil {
			return nil, false
		}

		term = iface.EmbeddedType(i)
	}

	if term == nil {
		return nil, false
	}

	// The single embedded element is the term type directly, a one-term union (go/types wraps
	// explicit terms in a Union; both shapes appear in practice), or a named constraint interface.
	// An alias of the pointer (`[P Ptr[T]]` under `type Ptr[T any] = *T`) is the pointer: go/types keeps the alias.
	switch embedded := types.Unalias(term).(type) {
	case *types.Union:
		if embedded.Len() != 1 || embedded.Term(0).Tilde() {
			return nil, false
		}

		pointer, ok := types.Unalias(embedded.Term(0).Type()).(*types.Pointer)
		return pointer, ok

	case *types.Pointer:
		return embedded, true

	default:
		if nested, ok := embedded.Underlying().(*types.Interface); ok {
			return interfacePointerTerm(nested, depth+1)
		}
	}

	return nil, false
}

// constraintHasPointerTerm reports whether the type parameter's constraint type-set mentions any
// pointer term at all. Used only to WARN about the pointer-core shapes pointerCoreConstraint
// declines to erase (approximate `~*T`, unions, method-carrying interfaces) — those keep the
// operator-lift fallback emission, which cannot express pointer semantics on the parameter.
func constraintHasPointerTerm(typeParam *types.TypeParam) bool {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	if !ok {
		return false
	}

	return interfaceHasPointerTerm(iface, 0)
}

// constraintIsMethodSetWithPointerNamedUnion is isMethodSetWithPointerNamedUnion asked of a type parameter's
// constraint. getGenericDefinition's pointer-constraint WARNING consults it, so the one shape the declaration and the
// proxy now emit on purpose (fips140's `Point[P]`, RED 8) stops reporting "emission may not compile": that warning
// named RED 8 at every site since the hop (29 for 29, crypto/elliptic 0), and after the cure its correct count is 0.
func constraintIsMethodSetWithPointerNamedUnion(typeParam *types.TypeParam) bool {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	return ok && isMethodSetWithPointerNamedUnion(iface)
}

func interfaceHasPointerTerm(iface *types.Interface, depth int) bool {
	if depth > 8 {
		return false
	}

	for i := range iface.NumEmbeddeds() {
		switch embedded := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			for j := range embedded.Len() {
				term := embedded.Term(j).Type()

				if _, ok := types.Unalias(term).(*types.Pointer); ok {
					return true
				}

				// ⚠ A UNION TERM CAN ITSELF BE A NAMED CONSTRAINT INTERFACE, and the pointer then
				// sits one level further in: runtime's `mapBenchmarkElemType interface {
				// mapBenchmarkKeyType | []int32 }` reaches `*int32` only through the first term.
				// Testing each term for *types.Pointer alone made this function answer FALSE for a
				// type set that plainly mentions a pointer — against its own doc comment — so the
				// warning above under-reported and the constraint arm that consults it kept
				// `new()` on 14 of the row's 28 sites. Recurse, under the same depth cap.
				if nested, ok := term.Underlying().(*types.Interface); ok && interfaceHasPointerTerm(nested, depth+1) {
					return true
				}
			}
		case *types.Pointer:
			return true
		default:
			if nested, ok := embedded.Underlying().(*types.Interface); ok && interfaceHasPointerTerm(nested, depth+1) {
				return true
			}
		}
	}

	return false
}

// collectErasedTypeParams returns the pointer-core (erased) type parameters of a FUNCTION's own
// type-parameter list, keyed by identity — nil when none. Populated into v.erasedTypeParams at
// visitFuncDecl entry: erasure is strictly a property of a plain function declaration (a generic
// NAMED type's parameters — including a method's receiver type parameters — are never erased, so
// every consumer gates on this identity set rather than re-deriving from the constraint alone,
// which would half-erase declined shapes).
func collectErasedTypeParams(signature *types.Signature) map[*types.TypeParam]*types.Pointer {
	if signature == nil {
		return nil
	}

	typeParams := signature.TypeParams()

	if typeParams == nil {
		return nil
	}

	var erased map[*types.TypeParam]*types.Pointer

	for i := range typeParams.Len() {
		typeParam := typeParams.At(i)

		if pointer, ok := pointerCoreConstraint(typeParam); ok {
			if erased == nil {
				erased = map[*types.TypeParam]*types.Pointer{}
			}

			erased[typeParam] = pointer
		}
	}

	return erased
}

// typeParamErased reports whether the type parameter is ERASED in the current emission context —
// i.e. it belongs to the function declaration being emitted and its constraint is a single
// non-tilde pointer term. Identity-keyed, so a same-named parameter of some other declaration
// (a generic named type, a named func type, another function) never matches.
func (v *Visitor) typeParamErased(typeParam *types.TypeParam) (*types.Pointer, bool) {
	if pointer, ok := v.erasedTypeParams[typeParam]; ok {
		return pointer, true
	}

	// The pointer-method idiom's parameter is erased in EVERY declaration that has one -- a generic type's fields and its
	// methods' receiver lists included -- because its witness takes its place in the list (shapeWitness.go). It only
	// appears inside its own declaration, so no other context can meet it.
	if decl := shapeWitnessDeclOwning(typeParam); decl != nil {
		return pointerMethodCore(typeParam)
	}

	return nil, false
}

// paramPointerType resolves a type's pointer form for parameter/ident classification: a
// *types.Pointer directly, or the erased pointer of a pointer-core type parameter of the CURRENT
// function (see typeParamErased) — so a `p P` parameter under `[P *T]` takes the same deref-alias
// and box (`Ꮡ`) conventions as a plain `p *T` parameter.
func (v *Visitor) paramPointerType(t types.Type) (*types.Pointer, bool) {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer, true
	}

	if typeParam, ok := types.Unalias(t).(*types.TypeParam); ok {
		return v.typeParamErased(typeParam)
	}

	return nil, false
}

// paramTypeIsErasedInScope reports whether a callee's parameter type, AFTER instantiation, is an erased type parameter
// of the code being converted: an explicit `rec[T, PT](n-1, p)` inside `rec` itself instantiates the slot at the
// caller's own `PT`, which renders as `ж<T>`, so the argument is passed as the box. The callee's own declared
// parameters are signatureErasedParamPointerOk's.
func (v *Visitor) paramTypeIsErasedInScope(t types.Type) bool {
	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return false
	}

	_, erased := v.typeParamErased(typeParam)
	return erased
}

// signatureErasedParamPointer reports the erased pointer behind a CALLEE's declared parameter
// type: a pointer-core type parameter counts only when the signature ITSELF declares it (its own
// TypeParams list — a method's receiver type parameters are never erased, so an argument landing
// in such a slot keeps the plain render).
func signatureErasedParamPointer(sig *types.Signature, t types.Type) (*types.Pointer, bool) {
	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok || sig == nil {
		return nil, false
	}

	typeParams := sig.TypeParams()

	if typeParams == nil {
		return nil, false
	}

	for i := range typeParams.Len() {
		if typeParams.At(i) == typeParam {
			return pointerCoreConstraint(typeParam)
		}
	}

	return nil, false
}

// signatureErasedParamPointerOk is the boolean form of signatureErasedParamPointer for use in
// compound conditions.
func signatureErasedParamPointerOk(sig *types.Signature, t types.Type) bool {
	_, ok := signatureErasedParamPointer(sig, t)
	return ok
}

// unerasedPointerCore reports whether a pointer-core type parameter is NOT erased where it is met: a generic NAMED
// type's (its methods' receiver type parameters too) that no shape witness carries. It renders as itself, a C# type
// parameter whose `where` clause was dropped with the pointer term, so in C# it reaches no interface its constraint
// names, while its Go type set is exactly {*T}. zap's `objectValues[T any, P ObjectMarshalerPtr[T]]` is the shape.
func (v *Visitor) unerasedPointerCore(typeParam *types.TypeParam) bool {
	if _, core := pointerCoreConstraint(typeParam); !core {
		return false
	}

	_, erased := v.typeParamErased(typeParam)
	return !erased
}

// typeIsErasedPointerCore reports whether t is an ERASED pointer-core type parameter of the
// current function (the boolean form of typeParamErased over a types.Type).
func (v *Visitor) typeIsErasedPointerCore(t types.Type) bool {
	typeParam, ok := types.Unalias(t).(*types.TypeParam)

	if !ok {
		return false
	}

	_, erased := v.typeParamErased(typeParam)
	return erased
}

// explicitTypeArgsAfterErasure filters an EXPLICIT Go instantiation's written type-argument
// expressions (`clone[*thing, thing]`, `setThrough[*int](…)` — including partial lists), removing
// positions whose declared callee type parameter is erased (pointer-core): those positions no
// longer exist in the emitted C# generic parameter list, so rendering them verbatim is an arity
// mismatch (CS0305) or a mis-bound argument (CS1503 on a partial list). A non-function target, an
// unresolvable base, or a callee with nothing erased returns the original slice unchanged (false)
// — those paths stay byte-identical.
func (v *Visitor) explicitTypeArgsAfterErasure(x ast.Expr, indices []ast.Expr) ([]ast.Expr, bool) {
	var funIdent *ast.Ident

	switch e := x.(type) {
	case *ast.Ident:
		funIdent = e
	case *ast.SelectorExpr:
		funIdent = e.Sel
	}

	if funIdent == nil {
		return indices, false
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return indices, false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.TypeParams() == nil {
		return indices, false
	}

	typeParams := sig.TypeParams()
	kept := make([]ast.Expr, 0, len(indices))
	erasedAny := false

	for i, index := range indices {
		if i < typeParams.Len() {
			if _, erased := pointerCoreConstraint(typeParams.At(i)); erased {
				erasedAny = true
				continue
			}
		}

		kept = append(kept, index)
	}

	if !erasedAny {
		return indices, false
	}

	return kept, true
}

// renderedTypeArgs renders an instantiation's type arguments for emission, skipping positions
// whose declared type parameter is erased (pointer-core, see pointerCoreConstraint) — those no
// longer exist in the emitted C# generic parameter list. funIdent resolves the callee's declared
// type-parameter list; the result is always non-nil — an EMPTY list means every position was
// erased (emit no `<...>`).
func (v *Visitor) renderedTypeArgs(funIdent *ast.Ident, typeArgs *types.TypeList) []string {
	typeParams := v.signatureTypeParams(funIdent)

	// THE COMPANION'S USE. `reflect.TypeFor[T]()` inside a generic declaration that threads T reads
	// the COMPANION, never T: T is the value's type and stays exactly what it was (`object` for an
	// erased alias), while the companion is the carrier the call site bound. This is the only
	// substitution the arc makes to an existing rendering, and it is confined to the one callee that
	// reads a Go NAME out of a static type — see descriptorCompanion.go on why the identity surface
	// (`abi.TypeFor`) is deliberately not touched.
	if len(v.currentFuncCompanionNames) > 0 && typeArgs.Len() == 1 && isReflectTypeForSelector(v.info, funIdent) {
		if typeParam, isTypeParam := typeArgs.At(0).(*types.TypeParam); isTypeParam {
			if companion, hasCompanion := v.currentFuncCompanionNames[typeParam]; hasCompanion {
				return []string{companion}
			}
		}
	}

	names := make([]string, 0, typeArgs.Len())

	for i := range typeArgs.Len() {
		if typeParams != nil && i < typeParams.Len() {
			if _, erased := pointerCoreConstraint(typeParams.At(i)); erased {
				continue
			}
		}

		// A pointer argument against a SELF-REFERENTIAL generic method-set constraint renders as
		// its constraint proxy, not as the box: `where P : nistPoint<P>` is a nominal C# bound the
		// golib box can never satisfy (see constraintProxyFor).
		if proxyName, ok := v.constraintProxySigArg(funIdent, typeArgs, i); ok {
			names = append(names, proxyName)
			continue
		}

		// A pointer argument against a NON-self-referential method-set constraint, reached only
		// as a func RESULT, renders as the constraint itself: the call site projects each such
		// delegate through the pointer adapter (see funcResultProjection).
		if _, constraint, ok := v.funcResultProjection(funIdent, typeArgs, i); ok {
			names = append(names, v.getCSharpTypeName(constraint))
			continue
		}

		// The same pointer, reached only inside []T parameters, renders as the constraint too: the element-wise
		// widening projects each argument to it (sliceWideningRoute), and an explicit instantiation must name what
		// the inferred call binds, `lib.Walk[*item](nil)` emitting `lib.Walk<lib.Namer>(default)`.
		if constraint, ok := v.sliceOnlyConstraintTypeArg(funIdent, typeArgs, i); ok {
			names = append(names, v.getCSharpTypeName(constraint))
			continue
		}

		// reflect.TypeFor reads nothing but the name of its type argument.
		if isReflectTypeForSelector(v.info, funIdent) {
			names = append(names, v.namingTypeArg(typeArgs.At(i)))
			continue
		}

		names = append(names, v.getCSharpTypeName(typeArgs.At(i)))
	}

	// THE SHAPE WITNESS'S SUPPLY: a selected function's canonical witness for each selected position, directly after
	// the declared arguments, where its declaration put the witness parameters (shapeWitness.go).
	if funcObj, isFunc := v.info.ObjectOf(funIdent).(*types.Func); isFunc {
		names = append(names, v.shapeWitnessInstanceArgs(funcObj.Origin(), typeArgs, shapeWitnessCSharp)...)
	}

	// THE COMPANION'S SUPPLY. A callee that threads gains one argument per name-reading parameter,
	// appended in declared order after every real argument — the DESCRIPTOR CARRIER when the Go type
	// argument is a defined-over-interface type the emission erased to a `using` alias, and the
	// argument's OWN rendering otherwise. The second half is what keeps an unerased instantiation
	// byte-identical in meaning to before the thread: `testHandle<testString>` becomes
	// `testHandle<testString, testString>`, and `reflect.TypeFor` inside answers exactly what it
	// answered when it read T.
	if funcObj, isFunc := v.info.ObjectOf(funIdent).(*types.Func); isFunc {
		for _, index := range v.descriptorCompanionParams(funcObj) {
			if index >= typeArgs.Len() {
				continue
			}

			if typeParams != nil && index < typeParams.Len() {
				if _, erased := pointerCoreConstraint(typeParams.At(index)); erased {
					continue
				}
			}

			typeArg := typeArgs.At(index)

			names = append(names, v.namingTypeArg(typeArg))
		}

		// THE ARRAY-DIMS COMPANION'S SUPPLY: one argument per carrying type parameter, after the
		// descriptor companions, in declared order; for an additive overload only when the call has
		// dims to pass (arrayDimsCompanion.go).
		names = append(names, v.arrayDimsCompanionSupply(funcObj, typeArgs)...)
	}

	return names
}

// completedInstantiationTypeArgs renders the FULL resolved type-argument list for an explicit Go
// instantiation whose written list is PARTIAL — fewer arguments than the emitted C# generic
// parameter list has positions. Go allows a prefix (`Equal[Slice]` against `Equal[S ~[]E, E
// comparable]`, slices' own iter_test) and infers the rest through core types; C# has no partial
// instantiation at all, so the written prefix emits as `Equal<Slice>` against a two-parameter
// method — CS0305, "requires 2 type arguments". go/types already resolved the whole list into
// info.Instances keyed by the base's name ident.
//
// Returns nil — leaving the written list to render verbatim, byte for byte as before — whenever
// the instantiation is COMPLETE (the overwhelmingly common case), the base is not a generic
// function, or nothing was recorded. written is the list AFTER erasure filtering
// (explicitTypeArgsAfterErasure), and the rendered list is filtered the same way, so an erased
// pointer-core position cannot make a complete instantiation look partial.
//
// The completed list renders every position from its go/types TYPE, the written ones included. A
// written ANONYMOUS type (`TypeAssert[interface{ A() }]`, reflect's all_test.go) has no C# name until
// a lift declares it, and only visiting its type expression lifts it. A complete list visits it on
// the way to rendering it. This path never did, so the type rendered as raw Go text,
// `interface{A()}`, an unresolved dynamic type that ends the conversion. The written arguments are
// therefore visited first (liftWrittenTypeArgs), and the type rendering resolves to that lift.
func (v *Visitor) completedInstantiationTypeArgs(x ast.Expr, written []ast.Expr) []string {
	var funIdent *ast.Ident

	switch e := x.(type) {
	case *ast.Ident:
		funIdent = e
	case *ast.SelectorExpr:
		funIdent = e.Sel
	}

	if funIdent == nil {
		return nil
	}

	if _, isFunc := v.info.ObjectOf(funIdent).(*types.Func); !isFunc {
		return nil
	}

	inst, ok := v.info.Instances[funIdent]

	if !ok || inst.TypeArgs == nil {
		return nil
	}

	if inst.TypeArgs.Len() > len(written) {
		v.liftWrittenTypeArgs(written)
	}

	rendered := v.renderedTypeArgs(funIdent, inst.TypeArgs)

	if len(rendered) <= len(written) {
		return nil
	}

	return rendered
}

// liftWrittenTypeArgs visits each written type argument that spells an anonymous interface or struct
// type, for the lift that declares its C# name; the rendering itself is discarded. A named type has
// nothing to lift and is not visited.
func (v *Visitor) liftWrittenTypeArgs(written []ast.Expr) {
	for _, arg := range written {
		anonymous := false

		ast.Inspect(arg, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.InterfaceType, *ast.StructType:
				anonymous = true
			}

			return !anonymous
		})

		if anonymous {
			_ = v.convExpr(arg, nil)
		}
	}
}

func (v *Visitor) getConstraintType(typeConstraint *types.TypeParam) types.Type {
	if typeConstraint == nil {
		return nil
	}

	// Get the constraint
	constraint := typeConstraint.Constraint()

	// The constraint is typically an interface type
	iface, ok := constraint.Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	typeConstraints := v.getConstraintsFromType(iface)

	if len(typeConstraints) > 0 {
		return typeConstraints[0]
	}

	return nil
}

// getArrayConstraintElem reports whether the constraint interface's type-set is a single array
// core (`~[N]E` / `[N]E`, e.g. ML-KEM's `~[256]fieldElement`), returning the shared element type.
// A named-array `[GoType]` wrapper (ringElement, nttElement) implements golib's IArray<E>, so such
// a constraint maps to `where T : IArray<E>` — which exposes the array surface (indexing, length,
// `(nint, E)` ranging) the generic body needs — rather than the spurious IEqualityOperators<T,T,bool>
// the Array member of the comparable operator set would otherwise lift (CS0315: the array-wrapper
// struct cannot satisfy it, and it exposes no indexer/enumerator for the body's `t[i]`/`range t`).
func (v *Visitor) getArrayConstraintElem(iface *types.Interface) (types.Type, bool) {
	if iface == nil {
		return nil, false
	}

	constraints := v.getConstraintsFromType(iface)

	if len(constraints) == 0 {
		return nil, false
	}

	return arrayTermsElem(constraints)
}

// arrayTermsElem is the element type of a type set of arrays, or of slices beside at least one array, that all hold one
// element type: `[4]byte | [8]byte`, `[]int | [5]int`. golib's ISlice<E> is an IArray<E>, so both kinds of type argument
// have the surface Go allows a body over such a set: an index, len, cap and an element's address. A union of differing
// element types has no single IArray<E>. Slices alone are ISlice<E>'s.
func arrayTermsElem(terms []types.Type) (types.Type, bool) {
	var elem types.Type
	hasArray := false

	for _, term := range terms {
		var termElem types.Type

		switch underlying := term.Underlying().(type) {
		case *types.Array:
			termElem, hasArray = underlying.Elem(), true
		case *types.Slice:
			termElem = underlying.Elem()
		default:
			return nil, false
		}

		if elem != nil && !types.Identical(elem, termElem) {
			return nil, false
		}

		elem = termElem
	}

	return elem, hasArray
}

// ---- Generic definitions and constraint proxies ----
//
// getGenericDefinition renders a Go generic type's C# definition — its type parameter list plus
// the `where` clauses the constraints translate into. constraintProxyArg and its predicate handle
// the case C# cannot express directly: a Go constraint that admits a POINTER type, which the
// converter routes through a generated proxy rather than a `where` clause.

func (v *Visitor) getGenericDefinition(srcType types.Type) (string, string) {
	var named *types.Named
	var signature *types.Signature
	var ok bool

	if named, ok = srcType.(*types.Named); !ok {
		if signature, ok = srcType.(*types.Signature); !ok {
			return "", ""
		}
	}

	var typeParams *types.TypeParamList

	if named != nil {
		typeParams = named.TypeParams()
	} else {
		typeParams = signature.TypeParams()

		if typeParams == nil {
			typeParams = signature.RecvTypeParams()
		}
	}

	if typeParams == nil || typeParams.Len() == 0 {
		return "", ""
	}

	typeParamNames := make([]string, typeParams.Len())
	erasedParams := make([]bool, typeParams.Len())
	constraintNames := []string{}

	// Pointer-core ERASURE applies to FUNCTION type parameters only (`func clone[P *T, T any]`):
	// erasing a generic NAMED type's parameter would change the type's emitted arity at every
	// instantiation site — a surface with zero stdlib occurrences, declined with a warning until
	// a real case exists. Receiver type parameters (a generic type's method) belong to the named
	// type and are equally excluded, as is a named generic FUNC TYPE's list (not the function
	// declaration being emitted — the renderer's identity set wouldn't cover it).
	eraseAllowed := named == nil && signature == v.currentFuncSignature && typeParams == signature.TypeParams()

	// A NARROW SHAPE-WITNESS declaration (shapeWitness.go): a selected type parameter keeps NO clause -- it is the box or
	// the value itself, which cannot implement the constraint nominally -- and a carrier gains its witness parameters.
	witness := v.shapeWitnessDeclOfList(named, signature, typeParams)

	for i := range typeParams.Len() {
		typeParam := typeParams.At(i)
		typeParamNames[i] = typeParam.Obj().Name()

		// A type parameter named after a C# 15 reserved type-position keyword is Δ-renamed package-wide
		// (csReservedTypeNames); its uses already spell through getSanitizedIdentifier, so the declaration
		// must too. Scoped to that set so no other type parameter's spelling moves.
		if csReservedTypeNames.Contains(typeParamNames[i]) {
			typeParamNames[i] = getSanitizedIdentifier(typeParamNames[i])
		}

		if witness != nil && witness.tps[i] != nil {
			// The pointer-method idiom's parameter is erased to its box, and its witness parameter takes its place.
			if pointer, ok := pointerMethodCore(typeParam); ok {
				erasedParams[i] = true
				constraintNames = append(constraintNames, fmt.Sprintf("%s%s    /* where %s : %s (erased: %s renders as %s) */",
					v.newline, v.indent(v.indentLevel), typeParamNames[i], v.erasedConstraintName(typeParam, genericOwner(named, signature, typeParams), i), typeParamNames[i], v.pointerMethodCoreBox(pointer)))
			} else if named != nil && !witness.carrier && isInterfaceType(named) {
				// An interface that carries no witness has nothing left in C# that says what its T is, so the Go
				// constraint stays as a comment.
				constraintNames = append(constraintNames, fmt.Sprintf("%s%s    /* where %s : %s (not a C# clause: a pointer does not implement %s) */",
					v.newline, v.indent(v.indentLevel), typeParamNames[i], v.erasedConstraintName(typeParam, genericOwner(named, signature, typeParams), i), v.erasedConstraintName(typeParam, genericOwner(named, signature, typeParams), i)))
			}

			// The witness calls the constraint's methods. A type term beside them (`interface{ ~int64; String() string }`)
			// gives T the operators and the surface it gives without them, and the clause of the term alone says so.
			terms := constraintWithoutMethods(typeParam.Constraint().Underlying().(*types.Interface))

			if terms == nil || erasedParams[i] {
				continue
			}

			typeParam = types.NewTypeParam(types.NewTypeName(typeParam.Obj().Pos(), typeParam.Obj().Pkg(), typeParam.Obj().Name(), nil), terms)
		} else if iface, ok := typeParam.Constraint().Underlying().(*types.Interface); ok {
			// A body that uses no method of such a constraint needs the term's clause alone, as it needs none for a constraint
			// of methods (methodSetConstraintNeeded): a type of another package has the operators and not the interface.
			if fn := v.currentGenericFunc(signature); fn != nil && !v.methodSetConstraintNeeded(fn, i) {
				if terms := constraintWithoutMethods(iface); terms != nil {
					typeParam = types.NewTypeParam(types.NewTypeName(typeParam.Obj().Pos(), typeParam.Obj().Pkg(), typeParam.Obj().Name(), nil), terms)
				}
			}
		}

		// A single non-tilde pointer term (`[P *T]`) has a singleton type set — P is
		// definitionally *T — so P is erased: dropped from the emitted `<...>` list and `where`
		// clauses, rendering inline as `ж<T>` everywhere it appears (see the getAliasQualifiedTypeName arm and
		// pointerCoreConstraint). A breadcrumb comment keeps the Go constraint visible. A pointer set with
		// one core type that is not erased (approximate `~*T`, a union over one pointer, a generic named
		// type's `[P *T]`) takes ICorePointer (typeParamCorePointer); any other pointer-term shape warns
		// instead of silently mis-emitting the operator-lift fallback.
		if pointer, ok := pointerCoreConstraint(typeParam); ok {
			if eraseAllowed {
				erasedParams[i] = true
				csForm := fmt.Sprintf("%s<%s>", PointerPrefix, convertToCSTypeName(v.getAliasQualifiedTypeName(pointer.Elem(), false)))
				constraintNames = append(constraintNames, fmt.Sprintf("%s%s    /* where %s : %s (erased: %s renders as %s) */",
					v.newline, v.indent(v.indentLevel), typeParamNames[i], v.getAliasQualifiedTypeName(pointer, false), typeParamNames[i], csForm))
				continue
			}

			// Not erased, it takes ICorePointer below (typeParamCorePointer).
		} else if _, core := typeParamCorePointer(typeParam); !core && constraintHasPointerTerm(typeParam) && !constraintIsMethodSetWithPointerNamedUnion(typeParam) && !typeParamPointerTerms(typeParam) {
			v.showWarning("@getGenericDefinition - approximate/union/method-carrying pointer constraint `%s` on `%s` is not erased; emission may not compile", typeParam.Constraint().String(), srcType.String())
		}

		// A constraint named through an alias, or through a defined type over an interface, is decided and spelled by
		// the interface it names when C# has no name for it (constraintDeclaredTarget).
		constraint := constraintDeclaredTarget(typeParam.Constraint())
		var constraintName string

		// Check if the constraint type is an anonymous interface. One carrying methods was LIFTED to a
		// named interface (liftTypeParamConstraints) and is named by that lift; an operator-only type
		// set keeps its Go text, which only the arms below read and none emits.
		if iface, ok := constraint.(*types.Interface); ok {
			constraintName = constraint.String()

			if iface.NumMethods() > 0 {
				constraintName = v.liftedConstraintName(iface, genericOwner(named, signature, typeParams), i)
			}
		} else {
			constraintName = v.getAliasQualifiedTypeName(constraint, false)
		}

		if len(constraintName) == 0 || constraintName == "any" || constraintName == "interface{}" || embeddedAddsNoTerm(constraint, 0) {
			// A constraint that narrows by no term, `comparable` or `any` reached through a named interface
			// (`type Cmp interface{ comparable }`), an inline one or an alias, takes the answer the bare `comparable`
			// arm below takes: no clause. `where T : Cmp, new()` admitted no Go type (CS0315), and the inline form
			// was emitted as Go text.
			//
			// An unconstrained (`any`) type parameter gets NO C# constraint. Previously `new()` was
			// added (so `@new<T>`/`make` could construct it, and to force `@string` over `System.String`
			// for generic string args). But `new()` rejects a delegate/func type argument — Go's
			// `atomic.Pointer[func()]` is valid yet `Pointer<Action>` failed CS0310 — and it is no
			// longer required: golib `@new<T>` constructs via the runtime (no new() bound), and string
			// literals are cast to `@string` at generic call sites. Leave it unconstrained.
			constraintName = ""
		} else {
			var iface *types.Interface

			switch typ := constraint.(type) {
			case *types.Interface:
				iface = typ
			case *types.Named:
				iface = typ.Underlying().(*types.Interface)
			case *types.Alias:
				// An alias of a method-set interface keeps its name, which its `global using` declares; the arms
				// below decide by the interface it names. Read past it, they warned and spelled the bare name.
				iface, _ = types.Unalias(typ).Underlying().(*types.Interface)
			case *types.Signature:
				iface = typ.Recv().Type().Underlying().(*types.Interface)
			default:
				iface = nil
			}

			if iface != nil {
				originalConstraint := fmt.Sprintf("/* %s */", constraintName)
				constraintName = strings.TrimPrefix(strings.TrimSpace(constraintName), "~")
				constraintExpr := strings.ReplaceAll(constraintName, " ", "")
				var typeConstraint string
				// `string | []byte` union members share no operators, so suppress the spurious lifted
				// operator constraints (IAddition/IComparison/...) for it; set in the union branch below.
				suppressLiftedConstraints := false
				// A core-pointer set (typeParamCorePointer) takes no `new()`: its box ж<T> is abstract (CS0310).
				pointerCore := false

				// Check for common Go types, e.g., slice, map, channel, etc. The `string | []byte`
				// UNION is checked FIRST: its `[]byte | string` ordering starts with "[]" and would
				// otherwise take the ISlice branch with the raw union as the element type
				// (`ISlice<byte | string>` — CS1003 cascade, time/format.go's appendNano family).
				// It is decided from the TYPE SET, never the constraint's text, so `~[]byte | ~string`
				// and a named constraint (uax29's stringish.Interface) map too; see
				// typeParamIsStringByteUnion for the terms that count and the one limit.
				if typeParamIsStringByteUnion(typeParam) {
					// Go's `string | []byte` union — emit the read-only byte-sequence interface
					// both @string and slice<byte> implement; C# cannot express the "or" directly.
					// SELF-REFERENTIAL in the type parameter (`IByteSeq<bytes, byte>`, the CRTP
					// shape) so the sub-slice indexer returns the type parameter ITSELF: Go bodies
					// sub-slice these values constantly, and an interface-typed sub-slice result
					// boxed the concrete struct on every one. See golib IByteSeq.
					typeConstraint = fmt.Sprintf("IByteSeq<%s, byte>", typeParamNames[i])
					suppressLiftedConstraints = true
				} else if typeParamIsByteSeqString(typeParam) {
					// A string-only type set (`~string`, `string`, a named `interface{ ~string }`) takes the
					// same self-referential IByteSeq<T, byte>, so an index reads a byte and a sub-slice
					// returns T, and KEEPS the lifted operator constraints: Go's ~string has +, == and the
					// ordering operators, and @string and every defined string type go2cs-gen wraps implement
					// them. It was ISlice<byte>, which neither implements, so no type argument at all could
					// satisfy it (CS0315, the built-in string included). One that also lists methods carries
					// it beside its lifted interface (the method arm below).
					typeConstraint = fmt.Sprintf("IByteSeq<%s, byte>", typeParamNames[i])
				} else if core := typeParamSliceCore(typeParam); core != nil && strings.HasPrefix(constraintExpr, "[]") {
					// Handle slice via ISlice interface. ISliceWrap supplies the S-preserving factory:
					// a sub-slice or append of a constrained S must yield S again (Go's named-slice
					// semantics), which golib's subslice<S, T>/append<S, T> realize through S.Wrap.
					//
					// The element comes from the type, never the constraint's text, which names one of this
					// package's own types by its import path: `[S ~[]Shape]` in package main of module app was
					// `ISlice<app_package.Shape>` (CS0246), where the package class is main_package.
					elemType := convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false))
					typeConstraint = fmt.Sprintf("ISlice<%s>, ISupportMake<%s>, ISliceWrap<%s, %s>", elemType, typeParamNames[i], typeParamNames[i], elemType)
				} else if arrayElem, isArrayCore := v.getArrayConstraintElem(iface); isArrayCore {
					// Handle an array-core constraint `~[N]E` (ML-KEM's `~[256]fieldElement`) via the
					// IArray interface. The named-array [GoType] wrapper (ringElement, nttElement)
					// implements IArray<E>, so this exposes the array surface — indexing, length,
					// `(nint, E)` ranging/deconstruction — that the generic body binds against, and
					// the wrapper type arguments satisfy the constraint. The Array member of the
					// comparable operator set would otherwise lift IEqualityOperators<T, T, bool>,
					// which the wrapper cannot satisfy and which exposes no array surface (CS0315,
					// plus CS0021/CS1579/CS8130 on the body's `t[i]`/`range t`/deconstruction).
					elemType := convertToCSTypeName(v.getAliasQualifiedTypeName(arrayElem, false))
					typeConstraint = fmt.Sprintf("IArray<%s>", elemType)
					suppressLiftedConstraints = true
				} else if strings.HasPrefix(constraintExpr, "chan ") {
					// Handle channel via IChannel interface
					typeConstraint = fmt.Sprintf("IChannel<%s>, ISupportMake<%s>", convertToCSTypeName(constraintName[5:]), typeParamNames[i])
				} else if strings.HasPrefix(constraintExpr, "chan<- ") {
					// Handle send-only channel via IChannel interface
					typeConstraint = fmt.Sprintf("IChannel<%s>, ISupportMake<%s>", convertToCSTypeName(constraintName[7:]), typeParamNames[i])
				} else if strings.HasPrefix(constraintExpr, "<-chan ") {
					// Handle receive-only channel via IChannel interface
					typeConstraint = fmt.Sprintf("IChannel<%s>, ISupportMake<%s>", convertToCSTypeName(constraintName[7:]), typeParamNames[i])
				} else if core := typeParamSliceCore(typeParam); core != nil {
					// A slice set reached through a named constraint (`interface{ Ints }`, `Ints2`) has no `[]` in
					// its text; its type set names the element, and it takes the same ISlice surface.
					elemType := convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false))
					typeConstraint = fmt.Sprintf("ISlice<%s>, ISupportMake<%s>, ISliceWrap<%s, %s>", elemType, typeParamNames[i], typeParamNames[i], elemType)
				} else if core := typeParamMapCore(typeParam); core != nil {
					// The map twin: a map set reached through a named constraint takes the same IMap surface.
					typeConstraint = fmt.Sprintf("IMap<%s, %s>, ISupportMake<%s>", convertToCSTypeName(v.getAliasQualifiedTypeName(core.Key(), false)), convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false)), typeParamNames[i])
				} else if core := typeParamChanCore(typeParam); core != nil {
					// The channel twin: `~chan E`, or a channel set reached through a named constraint, takes the IChannel
					// surface the `chan ` prefix arms write. The operations on the parameter (receive, send, range, close)
					// reach it through typeChanCore.
					typeConstraint = fmt.Sprintf("IChannel<%s>, ISupportMake<%s>", convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false)), typeParamNames[i])
				} else if core, ok := typeParamCorePointer(typeParam); ok {
					// A pointer set with one core type that is not erased, `[P ~*T]` or `[P *T | NamedPtr]` (or a generic
					// type's `[P *T]`): a type argument is the box ж<T> or a named pointer type, and both implement golib's
					// ICorePointer, self-referential in P. Its members are the conversions Go writes between P and *T,
					// which C# cannot cast between a type parameter and a class: `(*T)(p)` is `p?.Box`, `P(q)` is
					// `P.FromBox(q)`, and `*p` binds IPointer's Value.
					typeConstraint = fmt.Sprintf("ICorePointer<%s, %s>", typeParamNames[i], convertToCSTypeName(v.getAliasQualifiedTypeName(core.Elem(), false)))
					suppressLiftedConstraints = true
					pointerCore = true
				} else if typeParamIsFuncOnly(typeParam) {
					// A func type, or a union of them: every C# type argument is a delegate. The calls and conversions the
					// parameter takes in Go are written with golib's GoFuncConversion (funcTypeParams.go).
					constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : %s global::System.Delegate", v.newline, v.indent(v.indentLevel), typeParamNames[i], originalConstraint))
					continue
				} else {
					// (A string-only type set takes IByteSeq above, decided from the type set; a lone `[]byte`
					// takes the `[]` prefix arm.)
					if constraintExpr == "comparable" {
						// Go's built-in `comparable` admits every ==-able Go type — numerics,
						// strings, pointers, channels, comparable structs/arrays/interfaces. No C#
						// constraint can express that set: golib's comparable<T> CRTP is
						// implemented by NOTHING (every real instantiation failed — blocking
						// maps.Keys), and lifting IEqualityOperators would reject structs, which
						// Go admits. Emit NO C# constraint at all: Go's checker already validated
						// every instantiation, and emitted equality on type parameters routes
						// through AreEqual (object equality), not operator ==. The `new()` this
						// arm used to emit is gone with the B1 per-kind split — a Go pointer type
						// argument now instantiates at the abstract `ж<T>`, which no constructor
						// constraint can admit (unique's HashTrieMap[*abi.Type, any] was the
						// corpus witness), and nothing needed it: golib `@new<T>` constructs via
						// the runtime and no comparable-constrained body constructs its parameter.
						continue
					} else if !isMethodSetWithPointerNamedUnion(iface) && v.constraintTypeSetIsInexpressible(constraint) && interfaceHasPointerTerm(iface, 0) {
						// ⚠ THE SAME INEXPRESSIBLE TYPE SET, but with a POINTER term in it — and the
						// arm below keeps `new()` on the stated premise that "a composite type set
						// admits no pointer type argument, every term is a value type". runtime's
						// `mapBenchmarkKeyType = int32 | int64 | string | smallType | mediumType |
						// bigType | *int32` falsifies exactly that premise: the value terms
						// instantiate fine and the POINTER term instantiates at `ж<int32>`, which
						// is `public abstract partial class ж<T>` — and CS0310 wants a non-abstract
						// type with a public parameterless constructor. 22 of them in one row, and
						// no golib change can reach it, because the abstractness is what makes a Go
						// pointer a reference at all.
						//
						// So this takes the `comparable` arm's answer above rather than the one
						// below, for that arm's own reason, quoted because it is the same sentence:
						// "a Go pointer type argument now instantiates at the abstract ж<T>, which
						// no constructor constraint can admit". Emit NO C# constraint: Go's checker
						// validated every instantiation before conversion, so the clause has
						// nothing left to enforce, and the breadcrumb cannot ride alone (`where K :
						// /* name */` is a constraint clause with no constraint).
						//
						// The predicate is the one the WARNING at the head of this function already
						// uses — interfaceHasPointerTerm, through constraintHasPointerTerm — so
						// this is that warning's shape finally acted on rather than a second
						// spelling of it. The warning has been right at every one of these sites
						// and the emission ignored it.
						continue
					} else if iface.NumMethods() == 0 && v.constraintTypeSetIsInexpressible(constraint) {
						// METHOD-FREE. A union beside methods (`~struct{ n int } | ~[2]int; Name() string`) has the
						// interface itself to say, and the method arm says it: `where T : named<T>, new()`, and
						// `where T : Num<T>, new()` for a generic one (arrow-go's `decimal.Num[T]`). This arm's
						// `/* named */ new()` left `v.Name()` unbound (CS1929).
						// A union whose terms are all COMPOSITE Go types — runtime/pprof's
						// `[T runtime.StackRecord | runtime.MemProfileRecord |
						// runtime.BlockProfileRecord]`. Every earlier arm in this chain has been
						// tried, so there is no interface to name: the terms share no operator (see
						// comparableOperatorTypes) and no golib surface, and their only common C#
						// property is being constructible. Falling through to the generic tail below
						// would emit the Go union text verbatim as a C# constraint list
						// (`where T : runtime.StackRecord | runtime.MemProfileRecord | …`) —
						// CS1003 ×4, a syntax error rather than a type error.
						//
						// Emit the constraint as the breadcrumb comment plus `new()`, the same
						// answer the `comparable` arm above reaches for the same reason: Go's own
						// checker validated every instantiation before conversion, so the C# clause
						// has nothing left to enforce. `new()` is kept (unlike that arm) because a
						// composite type set admits no pointer type argument — every term is a
						// value type — and the generic tail would have appended it anyway.
						//
						// A NAMED constraint over such a union (internal/trace's `EventDetails`, nine struct
						// types) carries its union in the breadcrumb beside its name, `/* EventDetails =
						// Metric | Label | … */`. The bare name hid the one fact that makes `new()` the honest
						// answer here, that the type set is a union of value types with no method to elide,
						// and the elided-constraint ratchet (repoguard, RED 8 (d)), which reads the comment
						// and cannot resolve a name, gated `/* EventDetails */ new()` as a lost constraint.
						// An INLINE union is spelled the same way, terms by package NAME: Go's own spelling,
						// and the ratchet's term grammar, which go/types' import-path form (`crypto/x509.
						// parsedURI`, crypto/x509's checkConstraints) fails, gating a legitimate union.
						if named != nil && !v.interfaceNeedsConstructible(named, i) {
							// An interface constructs nothing, and `new()` on its own parameter is one that every
							// interface built on it must repeat: `add_T<T> : Num<T>` over `Num[T Kinds]` does not (CS0310).
							union := constraintName

							if text, ok := constraintUnionText(constraint, v.pkg); ok {
								union = fmt.Sprintf("%s = %s", constraintName, text)
							}

							constraintNames = append(constraintNames, fmt.Sprintf("%s%s    /* where %s : %s (not a C# clause) */", v.newline, v.indent(v.indentLevel), typeParamNames[i], union))
							continue
						}

						if union, ok := constraintUnionText(constraint, v.pkg); ok {
							if _, isNamed := types.Unalias(constraint).(*types.Named); isNamed {
								originalConstraint = fmt.Sprintf("/* %s = %s */", constraintName, union)
							} else {
								originalConstraint = fmt.Sprintf("/* %s */", union)
							}
						}

						if typeParamHasFuncTerm(typeParam) {
							constraintNames = append(constraintNames, fmt.Sprintf("%s%s    /* where %s : %s */", v.newline, v.indent(v.indentLevel), typeParamNames[i], strings.Trim(originalConstraint, "/* ")))
							continue
						}

						constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : %s new()", v.newline, v.indent(v.indentLevel), typeParamNames[i], originalConstraint))
						continue
					}
				}

				if iface.NumMethods() == 0 {
					// For type-constraint only interfaces, C# native types cannot directly implement
					// interface, so all base-type operator constraints must be lifted to generic type
					// constraint defintion. This can get very noisy and C# does not have a mechanism
					// to hide these constraints in partial method declarations in generated code like
					// it does for structs. For partial methods, all constraint defintions are forced
					// to match, so there is no current benefit to declaring a partial method here.
					liftedConstraints := v.getLiftedConstraints(constraint, typeParamNames[i])

					// The `string | []byte` union has no common operators; drop the spurious lifted set.
					if suppressLiftedConstraints {
						liftedConstraints = ""
					}

					if len(liftedConstraints) > 0 {
						if len(typeConstraint) == 0 {
							constraintName = fmt.Sprintf("%s %s", originalConstraint, liftedConstraints)
						} else {
							constraintName = fmt.Sprintf("%s %s, %s", originalConstraint, typeConstraint, liftedConstraints)
						}
					} else {
						if len(typeConstraint) == 0 {
							constraintName = fmt.Sprintf("%s %s", originalConstraint, constraintName)
						} else {
							constraintName = fmt.Sprintf("%s %s", originalConstraint, typeConstraint)
						}
					}
				} else if isMethodSetBeyondComparable(iface) || isMethodSetWithPointerNamedUnion(iface) {
					// A method set beside a pointer-to-named union (fips140's `Point[P]`) takes this arm
					// too: visitInterfaceType emits it as a pure method set with the union as a comment, and
					// constraintProxyFor admits it on the same predicate, so the declaration and the proxy
					// agree. Left in the composite-union arm above it rendered `/* Point[P] */ new()`, which
					// neither the box nor the proxy (no parameterless constructor) satisfies — CS0310 (RED 8).
					//
					// A REGULAR method-set interface (a pure method set, no type-term unions —
					// go/ast's `Node` in `walkList[N Node]`) is emitted arity-0 by
					// visitInterfaceType, NOT as the generic CRTP form that union+method
					// constraint interfaces take below (`ConstraintTest1<ΔT>`), so the type
					// parameter constrains against the interface itself (`where N : Node` —
					// the phantom `Node<N>` was CS0308). NO `new()` either: the instantiation
					// may itself be an INTERFACE (walkList takes N=Stmt/Expr/Spec/Decl), which
					// cannot satisfy a constructor constraint.
					//
					// An embedded `comparable` is discounted for exactly the reason the bare-constraint
					// arm above emits nothing for it: it is not expressible in C#, so it cannot be what
					// makes an otherwise-method-set interface generic (see isMethodSetBeyondComparable).
					//
					// A FUNCTION's own type parameter keeps the clause only where its body uses the
					// parameter as the interface (methodSetConstraintNeeded): a pointer type argument is
					// golib's box, which cannot implement it, so an unneeded clause only refuses Go 1.26's
					// errors.AsType[*DNSError] (CS0311).
					if fn := v.currentGenericFunc(signature); fn != nil && !v.methodSetConstraintNeeded(fn, i) {
						continue
					}

					constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : %s", v.newline, v.indent(v.indentLevel), typeParamNames[i], convertToCSTypeName(constraintName)))
					continue
				} else {
					// If interface has methods, can safely assume generic type must implement it directly. A constraint
					// that is generic itself (`equaler[T]`, or an inline one whose method names T and whose lift is
					// `oneSelf_T<T>`) already names its type arguments, so it is spelled as C# and takes no `<T>` more.
					//
					// Such a lift cannot carry the term's operators on its declaration, as the non-generic lift does
					// (`plain<ΔT> /*operators = …*/`), because its T is the constraint's own argument and not the
					// implementer; so the clause takes the operator list the methodless `[T ~int]` takes, after the
					// term's surface as there, and a body's `a < b` or `b + 1` binds.
					liftedOperators := ""

					if effective, _ := v.effectiveConstraint(typeParam); isGenericConstraintNamed(effective) {
						constraintName = convertToCSTypeName(constraintName)

						if !suppressLiftedConstraints {
							liftedOperators = v.getLiftedConstraints(constraint, typeParamNames[i])
						}
					} else {
						constraintName = fmt.Sprintf("%s<%s>", constraintName, typeParamNames[i])
					}

					// A type term beside the methods keeps the surface the same term takes without them: the
					// lifted interface carries the operators and the methods, and the term's surface carries
					// the rest, decided from the type set by the arms above: IByteSeq for `~string` or
					// `~string | ~[]byte` (len, the index, the sub-slice, the conversions), ISlice for
					// `~[]E` (range, len, the index, make, append), IMap for `~map[K]V`.
					if len(typeConstraint) > 0 {
						constraintName = fmt.Sprintf("%s, %s", constraintName, typeConstraint)
					}

					if len(liftedOperators) > 0 {
						constraintName = fmt.Sprintf("%s, %s", constraintName, liftedOperators)
					}
				}

				if !pointerCore {
					constraintName = fmt.Sprintf("%s, new()", constraintName)
				}
			} else {
				v.showWarning("@getGenericDefinition - constraint `%s` on `%s` is not an interface", constraintName, srcType.String())
			}
		}

		// An unconstrained type parameter emits no `where` clause at all (the type-param name still
		// appears in the `<…>` list above).
		if len(constraintName) == 0 {
			continue
		}

		constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : %s", v.newline, v.indent(v.indentLevel), typeParamNames[i], constraintName))
	}

	// Erased (pointer-core) parameters leave the emitted list; a list that erases to empty emits
	// no `<...>` at all (the function is no longer generic in C# terms — its breadcrumb where-
	// comment still rides the constraints string).
	emittedNames := make([]string, 0, len(typeParamNames))

	for i, name := range typeParamNames {
		if !erasedParams[i] {
			emittedNames = append(emittedNames, name)
		}
	}

	// WITNESS PARAMETERS ride directly after the declared ones, in declared order, each `where TI : struct, IΔshape<T>`.
	if witness != nil && witness.carrier {
		for i := range typeParams.Len() {
			if witness.tps[i] == nil {
				continue
			}

			witnessName := v.shapeWitnessParamName(typeParams.At(i))
			constraintNamed := shapeWitnessNamedConstraint(typeParams.At(i))
			v.recordShapeWitnessInterface(constraintNamed)
			emittedNames = append(emittedNames, witnessName)
			self := typeParamNames[i]

			if pointer, ok := pointerMethodCore(typeParams.At(i)); ok {
				self = v.pointerMethodCoreBox(pointer)
			}

			constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : struct, %s", v.newline, v.indent(v.indentLevel), witnessName,
				v.shapeWitnessInterfaceRef(constraintNamed, self)))
		}

		// The EXTRA families' witness parameters follow every position's own (shapeWitnessComputeFamilies), each under
		// its home's witness interface: `where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>`.
		for i := range typeParams.Len() {
			if witness.tps[i] == nil || len(witness.extras[i]) == 0 {
				continue
			}

			self := typeParamNames[i]

			if pointer, ok := pointerMethodCore(typeParams.At(i)); ok {
				self = v.pointerMethodCoreBox(pointer)
			}

			names := v.shapeWitnessExtraNames(typeParams.At(i), witness.extras[i])

			for k, extra := range witness.extras[i] {
				emittedNames = append(emittedNames, names[k])
				constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : struct, %s", v.newline, v.indent(v.indentLevel), names[k],
					v.shapeWitnessFamilyRef(extra, self)))
			}
		}
	}

	// DESCRIPTOR COMPANIONS ride at the END of the list, after every declared parameter, so a call
	// site appends its extra arguments without disturbing the positions Go itself wrote — and so an
	// EXPLICIT partial instantiation (completedInstantiationTypeArgs) still counts the declared
	// positions the way Go does. Ascending by declared index (descriptorCompanionParams sorts), and
	// UNCONSTRAINED by construction: the companion is only ever bound to an uninhabited carrier
	// interface or to the type argument itself, and any `where` clause naming the real parameter's
	// constraint would reject one or the other. The map is keyed by this declaration's OWN type
	// parameter objects, so a generic named type's list reaching here finds nothing.
	if len(v.currentFuncCompanionNames) > 0 {
		for i := range typeParams.Len() {
			if erasedParams[i] {
				continue
			}

			if companion, hasCompanion := v.currentFuncCompanionNames[typeParams.At(i)]; hasCompanion {
				emittedNames = append(emittedNames, companion)
			}
		}
	}

	// ARRAY-DIMS COMPANIONS ride after the descriptor companions, in declared order, each bound to
	// golib's IGoArrayDims (arrayDimsCompanion.go). Keyed by this declaration's own type parameters,
	// so a generic named type's list finds nothing.
	if len(v.currentFuncArrayDimsNames) > 0 {
		for i := range typeParams.Len() {
			if erasedParams[i] {
				continue
			}

			if companion, hasCompanion := v.currentFuncArrayDimsNames[typeParams.At(i)]; hasCompanion {
				emittedNames = append(emittedNames, companion)
				constraintNames = append(constraintNames, fmt.Sprintf("%s%s    where %s : IGoArrayDims", v.newline, v.indent(v.indentLevel), companion))
			}
		}
	}

	if len(emittedNames) == 0 {
		return "", strings.Join(constraintNames, "")
	}

	// A type declared in a generic function lists that function's parameters first (`f_box<T, K>`), as its uses name them.
	if named != nil {
		emittedNames = append(v.localGenericOuterParams(named), emittedNames...)
	}

	return fmt.Sprintf("<%s>", strings.Join(emittedNames, ", ")), strings.Join(constraintNames, "")
}

// recordValueConstraintImplementation records the nominal implementation a VALUE type argument needs at
// a method-set constraint naming no type parameter — `pair[T nameI]`, or the lifted
// `pair[T interface{ Name() string }]`, at `tagged`. C# checks `where T : nameI` as `tagged : nameI`,
// which only a GoImplement record makes go2cs-gen declare, and a record was minted only where a CALL
// converted an argument to the type parameter (convertToInterfaceType). A generic TYPE instantiated
// at a value type with no such call — `pair[tagged]{…}` — was CS0315, named or inline alike. Both
// instantiation forms call it, a generic TYPE from constraintProxyArg and a FUNCTION from
// constraintProxySigArg, so the record is minted there; it is a set, so a pair a call already
// recorded is unchanged. An instantiated GENERIC constraint
// (`Adder[A]`, `Adder[int]`) is recordClosedConstraintImplementation's, which closes it over the
// argument; a lifted inline constraint naming a type parameter (`Min_T<T>`) is not closed by either.
//
// fn is the generic FUNCTION whose index'th parameter this is, nil for a generic TYPE. A function's
// method-set clause is emitted only where its body needs it (methodSetConstraintNeeded), and no
// clause asks for no record: Go 1.26's errors.AsType[E error] at a value error type drops its clause,
// and recording `GoImplement<alert, error>` there declared an implementation nothing checks.
func (v *Visitor) recordValueConstraintImplementation(typeParam *types.TypeParam, typeArg types.Type, fn *types.Func, index int) {
	named, ok := types.Unalias(typeArg).(*types.Named)

	if !ok || typeContainsTypeParams(typeArg) && !v.recordsConstraintByDefinition(typeArg) {
		return
	}

	if _, isInterface := named.Underlying().(*types.Interface); isInterface {
		return
	}

	constraint := types.Unalias(typeParam.Constraint())

	if generic, ok := constraint.(*types.Named); ok && generic.TypeArgs().Len() > 0 {
		return
	}

	iface, ok := constraint.Underlying().(*types.Interface)

	// The predicate is getGenericDefinition's own for the nominal clause, so a constraint that embeds `comparable`
	// beside its methods (`type Keyed interface { comparable; Key() string }`, a map key type with a method) is
	// recorded exactly where its `where K : Keyed` is emitted. IsMethodSet alone answered false there, and every
	// value instantiation was CS0315.
	if !ok || iface.NumMethods() == 0 || !isMethodSetBeyondComparable(iface) || typeContainsTypeParams(constraint) {
		return
	}

	for i := 0; i < iface.NumMethods(); i++ {
		sig := iface.Method(i).Type().(*types.Signature)

		for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
			for j := 0; j < tuple.Len(); j++ {
				if typeContainsTypeParams(tuple.At(j).Type()) {
					return
				}
			}
		}
	}

	if !types.Satisfies(typeArg, iface) {
		return
	}

	if fn != nil && !v.methodSetConstraintNeeded(fn, index) {
		return
	}

	v.recordConstraintImplementation(constraint, typeArg)
}

// liftedConstraintName names an anonymous inline constraint by the interface liftTypeParamConstraints
// lifted it to. The lift is found by this visitor's own map (the declaration itself, or a function's
// own constraint). A METHOD of a generic type reaches the constraint as its receiver's copy, a
// different object, possibly in another file: a lift that captures no parameter is found by its
// signature in the package registry, and one that captures any (`Ord_T<T>`) by its DECLARATION
// (constraintLiftKey on owner and index), since such a lift is never registered by signature. Either
// way a lift not yet visited is a deferred marker the file-visit barrier resolves.
//
// The lift is declared over the parameters it captures, in declared order (liftCapturedTypeParams), so
// its arguments are composed HERE from the same walk over this copy: a receiver may rename them
// (`func (b *Box[U]) …`), and its constraint then names U where the declaration named T.
func (v *Visitor) liftedConstraintName(iface *types.Interface, owner *types.Named, index int) string {
	lifted := inlineConstraintLifted(iface)

	// A receiver's copy of its type's constraint is known by the type.
	if lifted == iface && owner != nil {
		lifted = cmp.Or(equalInlineConstraintOwners[constraintLiftKey(owner, index)], iface)
	}

	captured := inlineConstraintLiftArgs(iface, lifted)
	name, ok := equalInlineConstraintLift(iface)

	if !ok {
		name, ok = v.liftedNameFor(iface)
	}

	if !ok && len(captured) > 0 && owner != nil {
		key := constraintLiftKey(owner, index)

		if name = lookupConstraintLift(key); name == "" {
			name = dynamicTypeMarker(key)
		}

		ok = true
	}

	if !ok {
		if name = lookupDynamicTypeName(liftSignature(iface)); name == "" {
			if name = lookupProductionDynamicTypeName(liftSignature(iface)); name == "" {
				// A constraint written through another package's alias of an interface literal (`type NumStr =
				// interface{ ~int; String() string }`) names the lift that package published for it.
				if name = v.importedDynamicInterfaceName(iface); name == "" {
					name = dynamicTypeMarker(liftSignature(iface))
				}
			}
		}
	}

	if idx := strings.Index(name, "<"); idx >= 0 {
		name = name[:idx]
	}

	return name + liftedTypeParamList(capturedTypeParamNames(captured))
}

// erasedConstraintName spells an erased pointer-method parameter's constraint for its breadcrumb comment the way the
// declaration's own where clause spells it: an inline constraint carrying methods by its lift. A method of a generic
// type reaches the constraint as its receiver's own copy, whose Go text no lift is registered under, so spelling it
// as Go left the raw interface in the comment and stopped the conversion as an unresolved dynamic type.
func (v *Visitor) erasedConstraintName(typeParam *types.TypeParam, owner *types.Named, index int) string {
	if iface, ok := typeParam.Constraint().(*types.Interface); ok && iface.NumMethods() > 0 {
		return v.liftedConstraintName(iface, owner, index)
	}

	return v.getAliasQualifiedTypeName(typeParam.Constraint(), false)
}

// genericOwner is the generic TYPE whose parameter list typeParams is: the named type itself, or a
// method's receiver type (its origin); nil for a function's own list.
func genericOwner(named *types.Named, signature *types.Signature, typeParams *types.TypeParamList) *types.Named {
	if named != nil {
		return named.Origin()
	}

	if signature == nil || signature.Recv() == nil || signature.RecvTypeParams() != typeParams {
		return nil
	}

	recv := signature.Recv().Type()

	if pointer, ok := types.Unalias(recv).(*types.Pointer); ok {
		recv = pointer.Elem()
	}

	if recvNamed, ok := types.Unalias(recv).(*types.Named); ok {
		return recvNamed.Origin()
	}

	return nil
}

// constraintUnionText renders a constraint's type set when it is exactly one union of type terms, NAMED
// (`type EventDetails interface { Metric | Label | … }`) or inline (`[P string | net.IP | parsedURI]`), each
// term spelled as Go writes it: with its package NAME (never its import path), bare in the package that
// declares the constraint (`local` for an inline one), and a `~` kept. Anything else (a method, an embedded
// interface beside the union, more than one embedded element) answers false, and the breadcrumb keeps the
// text it had.
func constraintUnionText(constraint types.Type, local *types.Package) (string, bool) {
	var iface *types.Interface

	switch c := types.Unalias(constraint).(type) {
	case *types.Named:
		iface, _ = c.Underlying().(*types.Interface)
		local = c.Obj().Pkg()
	case *types.Interface:
		iface = c
	}

	if iface == nil || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return "", false
	}

	union, ok := iface.EmbeddedType(0).(*types.Union)

	if !ok || union.Len() < 2 {
		return "", false
	}

	qualifier := func(pkg *types.Package) string {
		if pkg == local {
			return ""
		}

		return pkg.Name()
	}

	terms := make([]string, union.Len())

	for i := range union.Len() {
		term := union.Term(i)
		terms[i] = types.TypeString(term.Type(), qualifier)

		if term.Tilde() {
			terms[i] = "~" + terms[i]
		}
	}

	return strings.Join(terms, " | "), true
}

// constraintProxyArg reports the C# constraint-proxy type name to render for type argument i of an
// instantiated generic `named`, when that argument is a POINTER to a named type AND the matching
// type parameter carries a SELF-REFERENTIAL generic method-set interface constraint — Go's
// `nistCurve[Point nistPoint[Point]]` instantiated with `*P224Point`. The golib box ж<P224Point>
// cannot NOMINALLY implement nistPoint<…> (it is a sealed golib type in another assembly, and Go's
// structural satisfaction has no C# analog), and the interface is self-referential so the value
// can't widen to the interface either. So the argument renders as the generated proxy
// `P224PointжnistPoint : nistPoint<itself>` (ImplementGenerator's EmitConstraintProxy), and this
// also registers the (element, interface) pair so package_info emits its ConstraintProxy record.
// Returns ("", false) for every other argument, leaving normal rendering untouched.
func (v *Visitor) constraintProxyArg(named *types.Named, i int) (string, bool) {
	origin := named.Origin()

	if origin == nil {
		return "", false
	}

	typeParams := origin.TypeParams()

	if typeParams == nil || i >= typeParams.Len() || named.TypeArgs() == nil || i >= named.TypeArgs().Len() {
		return "", false
	}

	// A shape-witness position binds the type argument itself (shapeWitness.go).
	if shapeWitnessed(origin.Obj(), i) {
		return "", false
	}

	v.recordValueConstraintImplementation(typeParams.At(i), named.TypeArgs().At(i), nil, i)
	v.recordInstantiatedConstraint(typeParams, named.TypeArgs(), i)

	return v.constraintProxyFor(typeParams.At(i), named.TypeArgs().At(i))
}

// recordNominalProductionConstraint notes a generic instantiation whose type ARGUMENT is a
// PRODUCTION type and whose type PARAMETER carries a constraint interface declared by the
// package-under-test's own `_test.go` files — the one shape the white-box reference model cannot
// serve.
//
// The reference model's premise is that interface-implementation records are RELOCATABLE: a
// production struct is foreign to the test compilation, so go2cs-gen emits a value or pointer
// ADAPTER class in the test anchor instead of a partial production struct. That holds wherever the
// interface is reached by BOXING. It does not hold here: C# checks `where P : netipTypeCmp`
// NOMINALLY, against the type argument itself, and no adapter stands in that position — the
// argument's own base list must name the interface, which only a partial declaration can add, which
// a closed referenced type forbids. `net/netip`'s `checkStringParseRoundTrip[P netipTypeCmp]`,
// called with `Addr`, `AddrPort` and `Prefix`, is CS0315 five times for exactly this reason.
//
// The constraint side reuses isMethodSetBeyondComparable — the SAME predicate getGenericDefinition
// uses to choose the nominal arm — so the gate and the emission can never disagree about which
// constraints are nominal. The interface must be TEST-declared: that is the case where the
// production compilation provably never recorded the implement, because the interface does not
// exist in it at all. A foreign package's interface is a real member of a real referenced assembly
// and a different question, deliberately not answered here.
func (v *Visitor) recordNominalProductionConstraint(typeParam *types.TypeParam, typeArg types.Type) {
	if !v.options.testWhiteboxReference || typeParam == nil || typeArg == nil {
		return
	}

	// Only a VALUE type argument reaches C#'s nominal check as itself; a pointer arrives boxed as
	// ж<T> and is the constraint-proxy machinery's business below.
	argNamed, ok := types.Unalias(typeArg).(*types.Named)

	if !ok {
		return
	}

	argObj := argNamed.Obj()

	if argObj == nil || argObj.Pkg() == nil || argObj.Pkg().Path() != v.options.packageUnderTestPath() ||
		v.declaredInTestFile(argObj) {
		return
	}

	constraintNamed, ok := types.Unalias(typeParam.Constraint()).(*types.Named)

	if !ok {
		return
	}

	constraintObj := constraintNamed.Obj()

	if constraintObj == nil || !v.declaredInTestFile(constraintObj) {
		return
	}

	iface, ok := constraintNamed.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || !isMethodSetBeyondComparable(iface) {
		return
	}

	packageLock.Lock()
	nominalProductionConstraints.Add(argObj.Name() + "|" + constraintObj.Name())
	packageLock.Unlock()
}

// recordsConstraintByDefinition reports whether a type argument that mentions a type parameter of the enclosing function
// can still be recorded as implementing its constraint: a generic type of this package, not an interface, instantiated
// over them (`Two[Node[V]]()`, `Intersect[[]E, ss[E, []E]]`). An assembly attribute cannot name V, and
// convertToInterfaceType records the type's DEFINITION for it, `GoImplement(typeof(Node<>), typeof(Two_V))`.
func (v *Visitor) recordsConstraintByDefinition(typeArg types.Type) bool {
	named, ok := types.Unalias(typeArg).(*types.Named)

	return ok && named.Obj().Pkg() == v.pkg && !isInterfaceType(named) && named.TypeArgs().Len() > 0
}

// recordClosedConstraintImplementation records the nominal implementation a VALUE type argument needs
// to satisfy a GENERIC method-set constraint — `Sum[A Adder[A]]` at `vec` emits `where A : Adder<A>`,
// which C# checks as `vec : Adder<vec>`, and only a GoImplement record makes go2cs-gen declare that
// base. A non-generic constraint gets its record where the argument converts to the type parameter
// (convertToInterfaceType), but that site sees the constraint over the callee's OWN type parameter,
// `Adder[A]`, which no concrete type implements, so the generic form went unrecorded and every such
// instantiation was CS0315. It is the shape Go 1.26's self-referential constraints are written in
// (`type Adder[A Adder[A]] interface`), and it predates them: `Adder[A any]` failed identically.
//
// The constraint is closed over the argument where it names this type parameter. A constraint naming
// any OTHER type parameter (`Linker[T, N]` at N) is left alone here, since only the instantiation knows
// what that one is; recordInstantiatedConstraint closes it there.
func (v *Visitor) recordClosedConstraintImplementation(typeParam *types.TypeParam, typeArg types.Type) {
	v.recordClosedConstraint(typeParam, typeArg, nil)
}

// recordInstantiatedConstraint closes a constraint naming ANOTHER type parameter over the whole
// instantiation, where every argument is known. Two spellings reach it: an inline constraint whose lift
// captures the other parameter (`[K comparable, T interface{ ~[2]int; Key() K }]` lifts to
// `keyOne_T<K>`), and a named generic method-set constraint given it as an argument
// (`[K any, T into[K]]`). Either declares `where T : keyOne_T<K>` / `where T : into<K>`, which C#
// checks as `Pair : keyOne_T<nint>` / `Name : into<nint>`, and that record is written only here.
func (v *Visitor) recordInstantiatedConstraint(typeParams *types.TypeParamList, typeArgs *types.TypeList, index int) {
	if typeParams == nil || typeArgs == nil || index >= typeParams.Len() || index >= typeArgs.Len() || typeParams.Len() != typeArgs.Len() {
		return
	}

	typeParam := typeParams.At(index)
	namesAnother := false

	for _, named := range constraintNamedTypeParams(typeParam) {
		if named != typeParam {
			namesAnother = true
		}
	}

	if !namesAnother {
		return
	}

	v.recordClosedConstraint(typeParam, typeArgs.At(index), func(tp *types.TypeParam) (types.Type, bool) {
		for j := range typeParams.Len() {
			if typeParams.At(j) == tp {
				return typeArgs.At(j), true
			}
		}

		return nil, false
	})
}

// recordClosedConstraint is the closing both records share: siblings, when given, supplies the argument
// of a type parameter other than typeParam.
func (v *Visitor) recordClosedConstraint(typeParam *types.TypeParam, typeArg types.Type, siblings func(*types.TypeParam) (types.Type, bool)) {
	if _, ok := types.Unalias(typeArg).(*types.Named); !ok || typeContainsTypeParams(typeArg) && !v.recordsConstraintByDefinition(typeArg) {
		return
	}

	// An inline constraint naming its own parameter is read through its lift's named view
	// (inlineConstraintNamed); one whose lift is not named yet replays after the barrier.
	constraint, resolved := v.effectiveConstraint(typeParam)

	if !resolved {
		v.deferConstraintRecord(typeParam, func() { v.recordClosedConstraint(typeParam, typeArg, siblings) })
		return
	}

	constraintNamed, ok := types.Unalias(constraint).(*types.Named)

	if !ok || constraintNamed.TypeArgs().Len() == 0 {
		return
	}

	// A type term beside the methods (`equaler[T] interface{ ~[2]int; Equal(T) bool }`) is recorded the same way:
	// the closed constraint's lift carries no static operators (a generic constraint interface takes none), so the
	// generic attribute form holds it, and types.Implements below checks the term. An inline lift's named view
	// (`oneSelf_T[T]` over `~[2]int; Equal(T) bool`) is one such constraint.
	if iface, ok := constraintNamed.Underlying().(*types.Interface); !ok || iface.NumMethods() == 0 {
		return
	}

	closedArgs := make([]types.Type, constraintNamed.TypeArgs().Len())

	for i := range closedArgs {
		arg := constraintNamed.TypeArgs().At(i)
		mapping := map[*types.TypeParam]types.Type{}

		// The argument is a type parameter or a type naming some (`into[K]`, `into[[]K]`).
		for _, tp := range liftCapturedTypeParams(arg) {
			if tp == typeParam {
				mapping[tp] = typeArg
			} else if sibling, found := closeSibling(tp, siblings, typeContainsTypeParams(typeArg)); found {
				mapping[tp] = sibling
			} else {
				return
			}
		}

		closedArgs[i] = substituteTypeParams(arg, mapping)
	}

	closed, err := types.Instantiate(nil, constraintNamed.Origin(), closedArgs, true)

	if err != nil {
		return
	}

	if iface, ok := closed.Underlying().(*types.Interface); !ok || !types.Satisfies(typeArg, iface) {
		return
	}

	// A generic of this package asks no struct to implement the constraint beyond its first choice: it takes a witness for
	// it, or has no clause where its body calls no method (shapeWitnessBeyondFirstChoice).
	if typeParam.Obj().Pkg() == v.pkg && shapeWitnessBeyondFirstChoice(typeArg, closed) {
		return
	}

	// Once per pair, and marked BEFORE recording: rendering a self-referential constraint's closed
	// form (`Adder[vec]`) instantiates Adder's own `A` at `vec` and reaches this pair again.
	key := typeArg.String() + "|" + closed.String()

	if v.closedConstraintsRecorded[key] {
		return
	}

	if v.closedConstraintsRecorded == nil {
		v.closedConstraintsRecorded = make(map[string]bool)
	}

	v.closedConstraintsRecorded[key] = true
	v.recordConstraintImplementation(closed, typeArg)
}

// constraintNamedTypeParams lists the type parameters typeParam's constraint names: those an inline
// constraint's lift captures, or those the arguments of a named generic constraint name (`into[K]` and
// `into[[]K]` name K). Any other constraint names none.
func constraintNamedTypeParams(typeParam *types.TypeParam) []*types.TypeParam {
	if iface, inline := typeParam.Constraint().(*types.Interface); inline {
		return liftCapturedTypeParams(iface)
	}

	named, ok := types.Unalias(typeParam.Constraint()).(*types.Named)

	if !ok {
		return nil
	}

	var params []*types.TypeParam

	for i := range named.TypeArgs().Len() {
		params = append(params, liftCapturedTypeParams(named.TypeArgs().At(i))...)
	}

	return params
}

// closeSibling answers the argument a constraint's OTHER type parameter takes in this instantiation,
// when it is known and concrete, or open where the type argument is recorded by its definition
// (recordsConstraintByDefinition); siblings is given only by recordInstantiatedConstraint.
func closeSibling(tp *types.TypeParam, siblings func(*types.TypeParam) (types.Type, bool), open bool) (types.Type, bool) {
	if siblings == nil {
		return nil, false
	}

	sibling, found := siblings(tp)

	if !found || sibling == nil || !open && typeContainsTypeParams(sibling) {
		return nil, false
	}

	return sibling, true
}

// constraintBeyondProxy reports whether typeParam's constraint is a generic interface that takes the parameter beside others, as
// `[T Pairing[T, K], K any]` does. go2cs-gen writes a proxy for an interface of one parameter, over itself; such a T takes a
// shape witness, which names every argument.
func constraintBeyondProxy(typeParam *types.TypeParam) bool {
	constraint, ok := types.Unalias(typeParam.Constraint()).(*types.Named)

	return ok && constraint.TypeArgs().Len() > 1
}

// constraintProxyFor is the (type parameter, type argument) core shared by every instantiation
// form. A generic NAMED TYPE reaches it through constraintProxyArg; a generic FUNCTION reaches it
// through constraintProxySigArg — Go's `benchmarkScalarMult[P nistPoint[P]]` called with
// `*P224Point` needs exactly the same proxy `nistCurve[Point nistPoint[Point]]` does, because the
// C# constraint `where P : nistPoint<P>` is nominal either way and the box cannot satisfy it.
func (v *Visitor) constraintProxyFor(typeParam *types.TypeParam, typeArg types.Type) (string, bool) {
	if typeParam == nil || typeArg == nil {
		return "", false
	}

	// The nominal-constraint gate shares this exact (type parameter, type argument) core: every
	// instantiation form routes through here, so recording it here covers both.
	if !v.routeProbe {
		v.recordNominalProductionConstraint(typeParam, typeArg)
	}

	// The argument must be a pointer to a named type — a value type arg satisfies its constraint
	// nominally (or widens), only the boxed pointer needs the proxy. The one case where a VALUE
	// argument does not satisfy it nominally — a production type closed in a referenced assembly
	// under the white-box reference model — has no proxy answer at all and is handled by the
	// model-selection gate recorded just above.
	ptr, ok := types.Unalias(typeArg).(*types.Pointer)

	if !ok {
		if !v.routeProbe {
			v.recordClosedConstraintImplementation(typeParam, typeArg)
		}

		return "", false
	}

	elemNamed, ok := types.Unalias(ptr.Elem()).(*types.Named)

	if !ok {
		return "", false
	}

	// The constraint must be an INSTANTIATED generic method-set interface (nistPoint[Point]);
	// a plain non-generic method-set interface (go/ast's Node) widens to itself instead. An inline
	// constraint naming its own parameter is read through its lift's named view (inlineConstraintNamed).
	constraint, resolved := v.effectiveConstraint(typeParam)
	constraintNamed, ok := constraint.(*types.Named)

	if !ok || constraintNamed.TypeArgs() == nil || constraintNamed.TypeArgs().Len() == 0 {
		return "", false
	}

	iface, ok := constraintNamed.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || !(iface.IsMethodSet() || isMethodSetWithPointerNamedUnion(iface)) || constraintBeyondProxy(typeParam) {
		return "", false
	}

	// Self-referential: one of the constraint's type arguments IS the type parameter itself.
	selfReferential := false

	for j := 0; j < constraintNamed.TypeArgs().Len(); j++ {
		if tp, ok := constraintNamed.TypeArgs().At(j).(*types.TypeParam); ok && tp == typeParam {
			selfReferential = true
			break
		}
	}

	if !selfReferential {
		return "", false
	}

	// The pre-pass asks only whether the self-referential route applies. Naming the proxy needs the lifted element
	// name, and the foreign branch reads and caches the interface package's published records, neither of which a
	// probe has (a probe with zero options cached an empty record set, and walked a nil package set to a panic).
	if v.routeProbe {
		return "", true
	}

	interfaceOrigin := constraintNamed.Origin()

	// Proxy name element-simple + PointerPrefix + interface-simple — MUST match
	// ImplementGenerator's `elementType.Name + PointerPrefix + interfaceDef.Name`.
	proxyName := v.proxyElementName(elemNamed) + PointerPrefix + interfaceOrigin.Obj().Name()

	// A FOREIGN constraint interface: the package that declares it OWNS the proxy (foreignConstraintProxy: its concrete
	// proxy when it published one for this element, else its generic proxy, which this package binds). A concrete one is
	// recorded wherever the owner closes the constraint over the element, and ImplementGenerator makes that proxy public
	// when both sides are, so a consumer names THE OWNER'S proxy through the interface package's C# qualifier and records
	// no concrete proxy of its own. A second record
	// here would mint a second class of the same simple name in this assembly, which the owner's signatures do not accept:
	// crypto/ecdsa passing crypto/internal/fips140/ecdsa's `P224()` result to its own generics was CS1503 x16, and the
	// record itself spelled the interface by its Go import path, a parse error (RED 8, COORD a4eb648a6 g2a/g2b). The
	// qualifier is the interface's C# spelling, resolved by getScopeCheckedTypeName: the file-local alias (`ecdsa.`) only when
	// this file imports the interface's package, else the fully-qualified C# name -- a consumer can reach a foreign constraint
	// through a THIRD package without importing the interface's own, and an unimported alias names nothing (CS0246). A
	// fully-qualified name that still carries the Go import path goes through convertToCSFullTypeName, so it never reaches C#.
	// No resolvable qualifier declines, leaving the box: an honest CS0310 rather than a proxy name that exists nowhere.
	if interfaceOrigin.Obj().Pkg() != v.pkg {
		qualified := v.getScopeCheckedTypeName(interfaceOrigin)

		if v.qualifiedProxies {
			qualified = convertToCSFullTypeName(v.getFullyQualifiedTypeName(interfaceOrigin, false))
		}

		if idx := strings.Index(qualified, "["); idx >= 0 {
			qualified = qualified[:idx]
		}

		if strings.Contains(qualified, "/") {
			qualified = convertToCSFullTypeName(qualified)
		}

		// The separator is an ASCII dot for a package-qualified C# name — but an imported TYPE ALIAS
		// spells it with TypeAliasDot (`ecdhꓸCurve`), because a C# identifier cannot carry a `.`:
		// getAliasedTypeName mints the alias form as ReplaceAll(name, ".", TypeAliasDot), so such a
		// qualifier holds NO ascii dot at all. Splitting on the ascii dot alone therefore finds -1 and
		// declines — and declines SILENTLY, which is the half that matters: the site drops to the box
		// with no diagnostic, leaving the reader of the emitted C# an unexplained CS0310.
		//
		// Take whichever separator appears LAST and carry its WIDTH with it. TypeAliasDot is THREE
		// bytes in UTF-8, so the `+1` advance that is correct for an ascii dot would slice mid-rune
		// here and hand back a corrupt qualifier that still compiles. Same alias-aware pairing
		// convCallExpr.go already uses (`Contains(name, ".") || Contains(name, TypeAliasDot)`).
		sep, dot := ".", strings.LastIndex(qualified, ".")

		if aliasDot := strings.LastIndex(qualified, TypeAliasDot); aliasDot > dot {
			sep, dot = TypeAliasDot, aliasDot
		}

		// The decline WARNS rather than falling silent, and the warning is scoped to THIS path on a
		// measurement rather than a preference: over crypto/ecdh, crypto/ecdsa and both fips140
		// siblings the shape declines above fire 210 and 10 times ("this is not the shape"), while this
		// one fires ZERO — so warning on those would flood stderr, and warning here costs nothing and
		// names a case the reader would otherwise have to diagnose from a bare CS0310.
		if dot <= 0 {
			v.showWarning("@constraintProxyFor - foreign constraint `%s` has no resolvable qualifier; the proxy is declined and the box is left in place (emission may not compile)", qualified)
			return "", false
		}

		return v.foreignConstraintProxy(interfaceOrigin, elemNamed, proxyName, qualified[:dot+len(sep)], sep == TypeAliasDot)
	}

	// Register the (element, interface) pair so package_info emits the ConstraintProxy record.
	// The interface name drops its type-parameter DECLARATION (`point[T any]` → `point`): the
	// record's `GoImplement<element, point<element>>` closes it over the element placeholder.
	// A CROSS-PACKAGE element renders to its C# full type name (nistec.P224Point →
	// `crypto.@internal.nistec_package.P224Point`, resolving the slash path); a SAME-PACKAGE
	// element stays BARE (convertToCSFullTypeName would root-qualify it to the wrong `go.p224`,
	// exactly as it would the local interface name below).
	// A GENERIC element is recorded by its definition, and its proxy is generic over its parameters (genericElementProxy.go).
	elementFullName, elementArgs := v.proxyElementRecord(elemNamed)
	proxyName += elementArgs

	interfaceFullName := v.getFullyQualifiedTypeName(interfaceOrigin, false)

	// Strip the type-parameter DECLARATION only. The interface is LOCAL by construction here (a foreign one returned
	// above without a record), so getFullyQualifiedTypeName yields its bare C# name (`nistPoint`), and it must NOT go
	// through convertToCSFullTypeName (which would root-qualify the bare local name to the wrong `go.nistPoint`).
	// qualifyLocalTypeRef handles final qualification at emission.
	if idx := strings.Index(interfaceFullName, "["); idx >= 0 {
		interfaceFullName = interfaceFullName[:idx]
	}

	// The record's interface argument is a placeholder, and the element serves — unless the interface
	// constrains its OWN type parameter by itself (Go 1.26, `type GraphNode[N GraphNode[N]] interface`).
	// Its C# declaration then carries `where N : GraphNode<N>`, which C# enforces on the attribute's
	// type arguments too, and the element (a struct the proxy wraps) satisfies nothing: CS0315 on the
	// record. The proxy implements the interface over itself, so it satisfies that bound by
	// construction; the generator reads only the interface's open definition, so either serves it.
	placeholder := elementFullName

	if interfaceConstrainsItself(interfaceOrigin) {
		placeholder = proxyName
	}

	// A lift not named yet: the proxy name above carries the deferred marker, which the barrier
	// resolves in the emitted source, and the record replays after it under the real name.
	if !resolved {
		v.deferConstraintRecord(typeParam, func() { v.constraintProxyFor(typeParam, typeArg) })
		return proxyName, true
	}

	packageLock.Lock()
	constraintProxies[elementFullName+"|"+interfaceFullName] = [3]string{elementFullName, interfaceFullName, placeholder}
	packageLock.Unlock()
	v.recordProxyPromotions(elementFullName, elemNamed, interfaceOrigin)

	return proxyName, true
}

// interfaceConstrainsItself reports whether a generic interface constrains one of its own type
// parameters by an instantiation of ITSELF — `type Adder[A Adder[A]] interface`, legal from Go 1.26
// (before it, "invalid recursive type").
func interfaceConstrainsItself(origin *types.Named) bool {
	for i := range origin.TypeParams().Len() {
		if constraint, ok := types.Unalias(origin.TypeParams().At(i).Constraint()).(*types.Named); ok && constraint.Origin() == origin {
			return true
		}
	}

	return false
}

// qualifiedConstraintProxyArg is constraintProxyArg for a name that has to hold outside the file (getFullyQualifiedTypeName):
// the `a.` a file's own using directive gives another package means nothing in package_info.cs and in the generated files,
// where the record of `var _ a.I[*S] = &S{}` named the interface `go.lib.a_package.I<a.жI<S>>` (CS0246).
func (v *Visitor) qualifiedConstraintProxyArg(named *types.Named, i int) (string, bool) {
	outer := v.qualifiedProxies
	v.qualifiedProxies = true

	defer func() { v.qualifiedProxies = outer }()

	return v.constraintProxyArg(named, i)
}

// namedHasConstraintProxy reports whether any type argument of the instantiated generic `named`
// resolves to a self-referential constraint proxy (see constraintProxyArg) — used to re-render a
// composite-literal type through the resolved type so its type arguments match the proxy the
// pointer adapter wraps, rather than the box that convExpr's AST walk would emit.
func (v *Visitor) namedHasConstraintProxy(named *types.Named) bool {
	if named == nil || named.TypeArgs() == nil {
		return false
	}

	for i := 0; i < named.TypeArgs().Len(); i++ {
		if _, ok := v.constraintProxyArg(named, i); ok {
			return true
		}
	}

	return false
}

// proxiedTypeInstantiation renders a WRITTEN generic type instantiation (`lib.Ord2[*elem.Node]`, an IndexExpr or
// IndexListExpr in a type position) through the resolved type when a type argument takes a constraint proxy, so it
// names exactly the type a declaration of the same Go type names: `lib.Ord2<lib.жLesser<elem.Node>>`. The AST walk
// rendered the box (`lib.Ord2<ж<elem.Node>>`), which satisfies no constraint and is another type (CS0311 at a type
// assertion or a conversion). Gated to the proxy case, as the composite-literal re-render is, so nothing else changes.
func (v *Visitor) proxiedTypeInstantiation(instantiation ast.Expr) (string, bool) {
	if tv, ok := v.info.Types[instantiation]; ok && tv.IsType() {
		// `box[int]` of a type declared in a generic function takes the function's arguments as well, which no index
		// expression writes.
		if named, ok := types.Unalias(tv.Type).(*types.Named); ok && (v.namedRendersResolved(named) || len(v.localGenericOuterParams(named)) > 0) {
			return convertToCSTypeName(v.getAliasQualifiedTypeName(named, false)), true
		}
	}

	return "", false
}

// signatureTypeParams resolves the declared type-parameter list of the generic FUNCTION `funIdent`
// names, or nil when it names something that is not a generic function.
func (v *Visitor) signatureTypeParams(funIdent *ast.Ident) *types.TypeParamList {
	if funIdent == nil {
		return nil
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok {
		return nil
	}

	return sig.TypeParams()
}

// bindsBoxAt reports whether position i of the generic FUNCTION funIdent names takes a pointer type argument as its box,
// with no proxy: a shape-witness position (shapeWitness.go), and one whose clause is elided (`keep[T Lesser[T]](a, b T)
// []T`, which calls no method of T), where the function's []T is then the caller's own slice type.
func (v *Visitor) bindsBoxAt(funIdent *ast.Ident, i int, typeArg types.Type) bool {
	object := v.info.ObjectOf(funIdent)

	if shapeWitnessed(object, i) {
		return true
	}

	if _, isPointer := types.Unalias(typeArg).(*types.Pointer); !isPointer {
		return false
	}

	fn, ok := object.(*types.Func)

	return ok && !v.methodSetConstraintNeeded(fn.Origin(), i)
}

// constraintProxySigArg is constraintProxyArg for a generic FUNCTION instantiation: the same
// self-referential-constraint test against the CALLEE's declared type parameters and the resolved
// type arguments go/types recorded in info.Instances.
func (v *Visitor) constraintProxySigArg(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (string, bool) {
	typeParams := v.signatureTypeParams(funIdent)

	if typeParams == nil || i >= typeParams.Len() || typeArgs == nil || i >= typeArgs.Len() {
		return "", false
	}

	// A shape-witness position binds the type argument itself (shapeWitness.go).
	if shapeWitnessed(v.info.ObjectOf(funIdent), i) {
		return "", false
	}

	if fn, ok := v.info.ObjectOf(funIdent).(*types.Func); ok {
		v.recordValueConstraintImplementation(typeParams.At(i), typeArgs.At(i), fn, i)
	}

	v.recordInstantiatedConstraint(typeParams, typeArgs, i)

	if v.bindsBoxAt(funIdent, i, typeArgs.At(i)) {
		return "", false
	}

	if proxyName, ok := v.constraintProxyFor(typeParams.At(i), typeArgs.At(i)); ok {
		return proxyName, true
	}

	// A NON-self-referential method-set constraint takes the same proxy with no self parameter, at a generic FUNCTION
	// call only (nonSelfConstraintProxy.go).
	return v.nonSelfConstraintProxyFor(funIdent, typeParams, typeArgs, i)
}

// funcResultProjection reports whether type-parameter position `k` of the generic FUNCTION
// `funIdent` names is instantiated by a POINTER whose box cannot satisfy the emitted constraint,
// in the one reach the delegate projection can carry: the type parameter appears in the callee's
// signature ONLY as the sole result of niladic func parameters. crypto/internal/fips140's
// `hmac.New[H fips140.Hash](h func() H, key []byte)` called as `hmac.New(sha256.New, key)` is
// the shape — `New<ж<sha256.Digest>>` against `where H : fips140.Hash` is CS0311, because the
// box does not implement the interface, its generated pointer adapter does. The type argument
// becomes the constraint and each such argument is widened through the adapter (`widen<ж<Digest>,
// Hash>(sha256.New, elemᴛ0 => new sha256_DigestжHash(elemᴛ0))`) — the delegate twin of the
// slice-element projection go/ast's walkList already takes.
//
// The type argument may also be a DECLARED INTERFACE that satisfies the constraint by method set
// but does not nominally derive from it (RED 4): crypto/hkdf's `hkdf.Extract(fh, …)` with `fh :=
// fips140hash.UnwrapNew(h)`, a `func() hash.Hash`, against `Extract[H fips140.Hash]` — `hash.Hash`
// and `fips140.Hash` are SIBLINGS (identical method sets, no embedding edge), so `Extract<hash.Hash>`
// is CS0311 exactly as the box was. The converter emits Go interface embedding as C# interface
// inheritance, so "nominally derives" is "the constraint is the argument or sits in its transitive
// embedding closure"; either declines. Otherwise the wrap is the INTERFACE adapter the generator
// already mints for the pair (`new hash_HashᴠHash(elemᴛ0)`), chosen by convertToInterfaceType.
//
// Returns the type argument (a pointer or an interface) and the INSTANTIATED constraint. A
// self-referential constraint is the constraint proxy's (see constraintProxyFor) and declines here;
// a constraint parameterized by a SIBLING type parameter is instantiated over the call's own type
// arguments. Any other reach of the type parameter declines — a bare `H` parameter or a result
// mentioning `H` would each observe the substituted interface where Go has the argument's own type.
//
// ⚠ This is the LOCAL test. The sibling-constraint rule — another type parameter's constraint naming
// this one — moved to funcResultProjection below when it was relaxed on 2026-09-20, because whether
// it refuses now depends on whether that sibling ALSO projects, which this function cannot ask
// without recursing. Call funcResultProjection unless you ARE the sibling test.
func (v *Visitor) funcResultProjectionLocal(funIdent *ast.Ident, typeArgs *types.TypeList, k int) (types.Type, types.Type, types.Type, bool) {
	if funIdent == nil || typeArgs == nil {
		return nil, nil, nil, false
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil, nil, nil, false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.TypeParams() == nil || k >= sig.TypeParams().Len() || k >= typeArgs.Len() {
		return nil, nil, nil, false
	}

	typeParams := sig.TypeParams()
	typeParam := typeParams.At(k)

	arg := typeArgs.At(k)

	if !funcResultProjectableArg(arg) {
		return nil, nil, nil, false
	}

	constraint := typeParam.Constraint()

	if iface, ok := constraint.Underlying().(*types.Interface); !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil, nil, nil, false
	}

	// With no C# clause on the type parameter the argument itself binds, and is what Go's %T and reflection name.
	if !v.methodSetConstraintNeeded(funcObj.Origin(), k) {
		return nil, nil, nil, false
	}

	// The form the GO-level Implements test is asked about: the constraint closed over the call's own
	// TYPE ARGUMENTS. It diverges from `constraint` only when a sibling's projection is substituted
	// below, and the two must not be confused — see the note at the second Instantiate.
	checkConstraint := constraint

	// A parameterized constraint: decline the self-referential one, instantiate the rest over
	// the call's type arguments (a sibling parameter's argument, or a concrete type).
	if constraintNamed, ok := constraint.(*types.Named); ok && constraintNamed.TypeArgs().Len() > 0 {
		args := make([]types.Type, constraintNamed.TypeArgs().Len())
		checkArgs := make([]types.Type, constraintNamed.TypeArgs().Len())

		for j := range args {
			arg := constraintNamed.TypeArgs().At(j)
			rawArg := arg

			if tp, ok := arg.(*types.TypeParam); ok {
				if tp == typeParam {
					return nil, nil, nil, false
				}

				if index := tp.Index(); index < typeParams.Len() && typeParams.At(index) == tp && index < typeArgs.Len() {
					arg = typeArgs.At(index)
					rawArg = typeArgs.At(index)

					// ⚠ If that sibling ALSO projects, close over its PROJECTION rather than its
					// box. Closing over the box is the half-state crypto/mlkem emitted:
					// `decapsulationKey<ж<EncapsulationKey768>>` names the very box the projection
					// exists to avoid, and C# then fails the nominal bound exactly as before.
					if projected, ok := v.siblingProjectedConstraint(funIdent, typeArgs, index); ok {
						arg = projected
					} else if funcResultProjectableArg(arg) && v.methodSetConstraintNeeded(funcObj.Origin(), index) {
						// ⚠ THE HALF-STATE, refused: the sibling's argument is the shape a
						// projection would carry (a boxed pointer or an interface) and it did NOT
						// project, so closing over it would name the box inside this constraint —
						// `decapsulationKey<ж<EncapsulationKey768>>`, which fails the nominal bound
						// exactly as the unprojected argument did. A refusal leaves the row failing
						// to compile; a box-closed constraint would compile against the wrong bound.
						// A sibling whose argument is concrete (`keyed[int]`) is not this case and
						// closes over the concrete type as it always has, and so does one with no C# clause, which
						// binds its box.
						return nil, nil, nil, false
					}
				}
			}

			for m := range typeParams.Len() {
				if typeMentionsTypeParam(arg, typeParams.At(m), map[types.Type]bool{}) {
					return nil, nil, nil, false
				}
			}

			args[j] = arg
			checkArgs[j] = rawArg
		}

		instantiated, err := types.Instantiate(nil, constraintNamed.Origin(), args, false)

		if err != nil {
			return nil, nil, nil, false
		}

		// ⚠ TWO instantiations, and the distinction is load-bearing.
		//
		// `checked` closes over the call's own TYPE ARGUMENTS, which is what Go says the constraint
		// is; `constraint` closes over the sibling's PROJECTION, which is what C# must render.
		// Testing Implements against the PROJECTED form asks the wrong question and refuses a valid
		// row: `*digest` implements `keyedNamed[*digest]` because its method is `encapKey() *digest`,
		// and it does NOT implement `keyedNamed[named]` — no Go type does, since Go has no return
		// covariance. Substituting first and testing second made mlkem's `D` refuse locally, which
		// then made `E` refuse through the sibling rule, which is how the whole pair went dark.
		checked, err := types.Instantiate(nil, constraintNamed.Origin(), checkArgs, false)

		if err != nil {
			return nil, nil, nil, false
		}

		constraint = instantiated
		checkConstraint = checked
	}

	iface, ok := checkConstraint.Underlying().(*types.Interface)

	if !ok || !types.Satisfies(arg, iface) || interfaceNominallyDerives(arg, checkConstraint) {
		return nil, nil, nil, false
	}

	if !reachedAsFuncResultOnly(sig, typeParam) {
		return nil, nil, nil, false
	}

	return arg, constraint, checkConstraint, true
}

// reachedAsFuncResultOnly is the reach of the delegate projection: every parameter of sig that mentions typeParam is a
// func that returns it (funcReturnsTypeParam), at least one does, and no result mentions it.
func reachedAsFuncResultOnly(sig *types.Signature, typeParam *types.TypeParam) bool {
	reached := false

	for j := range sig.Params().Len() {
		paramType := sig.Params().At(j).Type()

		if !typeMentionsTypeParam(paramType, typeParam, map[types.Type]bool{}) {
			continue
		}

		if sig.Variadic() && j == sig.Params().Len()-1 {
			return false
		}

		if !funcReturnsTypeParam(paramType, typeParam) {
			return false
		}

		reached = true
	}

	return reached && !typeMentionsTypeParam(sig.Results(), typeParam, map[types.Type]bool{})
}

// siblingProjectedConstraint reports the constraint a sibling type parameter PROJECTS to, for use as
// the closed-over form when another constraint names it.
//
// ⚠ BOUNDED TO AN UNPARAMETERIZED SIBLING CONSTRAINT, and the bound is what makes this safe rather
// than merely convenient: funcResultProjectionLocal's own parameterized-constraint block is what
// calls this, so a sibling whose constraint were ALSO parameterized could ask the question back and
// recurse without limit (`A f[B]`, `B g[A]`). A sibling with no type arguments cannot reach that
// block, so the call is one level deep by construction rather than by a visited set.
//
// crypto/mlkem is exactly this shape — `D decapsulationKey[E]` over `E encapsulationKey`, and
// `encapsulationKey` takes no type arguments. A deeper chain keeps the box here, and the outer
// parameter then refuses through the half-state rule in funcResultProjection, which is the safe
// direction: a refusal is a row that still fails to compile, where a wrong closure is a row that
// compiles against the wrong bound.
func (v *Visitor) siblingProjectedConstraint(funIdent *ast.Ident, typeArgs *types.TypeList, index int) (types.Type, bool) {
	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil, false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.TypeParams() == nil || index >= sig.TypeParams().Len() {
		return nil, false
	}

	if named, ok := sig.TypeParams().At(index).Constraint().(*types.Named); ok && named.TypeArgs().Len() > 0 {
		return nil, false
	}

	_, constraint, _, ok := v.funcResultProjectionLocal(funIdent, typeArgs, index)

	if !ok {
		return nil, false
	}

	return constraint, true
}

// funcResultProjection reports whether type argument `k` projects, applying the SIBLING-CONSTRAINT
// rule on top of the local test above.
//
// The rule used to refuse outright whenever ANOTHER type parameter's constraint MENTIONED this one:
// projecting `E` while `D decapsulationKey[E]` kept its box would leave D's constraint closed over
// the very box the projection exists to avoid. That refusal was right about the HALF-STATE and wrong
// as a verdict — crypto/mlkem is exactly two such parameters and BOTH project, so the coherent state
// was available and simply never reached (CS0311 ×4 at the version tip, measured).
//
// ⚠ Relaxed 2026-09-20: a type parameter MAY project when every constraint that mentions it ALSO
// projects, and that constraint is then closed over the mentioning parameter's PROJECTED form. If any
// mentioning sibling does NOT project, this one still refuses — the half-state is the red, and
// `siblingCall` pins it.
//
// The sibling test calls the LOCAL form, never this one, so the check is one level deep and cannot
// recurse: two parameters that mention each other each ask whether the other projects LOCALLY, and
// neither asks the question back.
func (v *Visitor) funcResultProjectionChecked(funIdent *ast.Ident, typeArgs *types.TypeList, k int) (types.Type, types.Type, types.Type, bool) {
	// A WITNESSED position renders as the type argument itself beside its witness, never as the constraint, so it
	// projects through no entry point: the call's type arguments (renderedTypeArgs) and its widened arguments must
	// agree, or a `func() (T, error)` argument is widened to the constraint while the callee takes it at T (CS0407).
	if shapeWitnessed(v.info.ObjectOf(funIdent), k) {
		return nil, nil, nil, false
	}

	arg, constraint, checkConstraint, ok := v.funcResultProjectionLocal(funIdent, typeArgs, k)

	if !ok {
		return nil, nil, nil, false
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil, nil, nil, false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.TypeParams() == nil || k >= sig.TypeParams().Len() {
		return nil, nil, nil, false
	}

	typeParams := sig.TypeParams()
	typeParam := typeParams.At(k)

	for m := range typeParams.Len() {
		if m == k || !typeMentionsTypeParam(typeParams.At(m).Constraint(), typeParam, map[types.Type]bool{}) {
			continue
		}

		if _, _, _, siblingProjects := v.funcResultProjectionLocal(funIdent, typeArgs, m); !siblingProjects {
			return nil, nil, nil, false
		}
	}

	return arg, constraint, checkConstraint, true
}

// funcResultProjectionArg maps argument `i` of a generic FUNCTION call onto funcResultProjection:
// the parameter must be a `func() H` whose type parameter's position projects.
func (v *Visitor) funcResultProjectionArgChecked(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (types.Type, types.Type, types.Type, bool) {
	typeParams := v.signatureTypeParams(funIdent)

	if typeParams == nil {
		return nil, nil, nil, false
	}

	sig := v.info.ObjectOf(funIdent).(*types.Func).Type().(*types.Signature)

	if i >= sig.Params().Len() || (sig.Variadic() && i == sig.Params().Len()-1) {
		return nil, nil, nil, false
	}

	paramSig, ok := sig.Params().At(i).Type().Underlying().(*types.Signature)

	if !ok {
		return nil, nil, nil, false
	}

	// Which of the call's type parameters this func parameter projects through (funcReturnsTypeParam). With two of them,
	// `func() (A, B)`, the first one that projects answers here, and funcResultTupleWidening converts both.
	for k := range typeParams.Len() {
		if !funcReturnsTypeParam(paramSig, typeParams.At(k)) {
			continue
		}

		if arg, constraint, checkConstraint, ok := v.funcResultProjectionChecked(funIdent, typeArgs, k); ok {
			return arg, constraint, checkConstraint, true
		}
	}

	return nil, nil, nil, false
}

// funcResultWidening is the argument a func-typed parameter `i` takes where its result projects through the pointer
// adapter (funcResultProjectionArgChecked): `source`, the caller's delegate, widened per invocation. source is the
// argument's rendering. A call passes its argument marker; a func value (nonSelfConstraintProxyFuncValue.go) passes its
// lambda parameter, so the two make the same conversion.
func (v *Visitor) funcResultWidening(funIdent *ast.Ident, typeArgs *types.TypeList, i int, source string) (string, bool) {
	ptr, constraint, checkConstraint, ok := v.funcResultProjectionArgChecked(funIdent, typeArgs, i)

	if !ok {
		return "", false
	}

	elemVar := fmt.Sprintf("elem%s%d", TempVarMarker, i)
	wrapped := v.convertToProjectedInterfaceType(constraint, checkConstraint, ptr, elemVar)

	if !isAdapterWrap(wrapped, elemVar) {
		return "", false
	}

	// The func's own parameter and result types, with the call's type arguments in them.
	paramSig, isFunc := v.instantiatedFuncParameter(funIdent, i)

	if !isFunc {
		return "", false
	}

	ptrName, constraintName := v.getCSharpTypeName(ptr), v.getCSharpTypeName(constraint)
	params, results := paramSig.Params(), paramSig.Results()

	// The Go CONSTRUCTOR idiom, `func() (T, error)` and `func(A) (T, error)`, has helpers of its own that pass the error
	// through. The niladic one is no overload of `widen`: `Func<T>` with `T=(X, error)` and `Func<(T, error)>` with `T=X`
	// are the same closed type (crypto/mlkem's `generateKey func() (D, error)`, CS0407).
	if results.Len() == 2 && types.Identical(results.At(1).Type(), types.Universe.Lookup("error").Type()) && !paramSig.Variadic() {
		switch params.Len() {
		case 0:
			return fmt.Sprintf("builtin.widenResult<%s, %s>(%s, %s => %s)", ptrName, constraintName, source, elemVar, wrapped), true
		case 1:
			return fmt.Sprintf("builtin.widen<%s, %s, %s>(%s, %s => %s)", v.getCSharpTypeName(params.At(0).Type()),
				ptrName, constraintName, source, elemVar, wrapped), true
		}
	}

	// Every other func converts its whole result, a tuple where there are several, through golib's helper for its number
	// of parameters.
	typeArgNames := make([]string, 0, params.Len()+2)

	for p := range params.Len() {
		paramType := params.At(p).Type()

		if paramSig.Variadic() && p == params.Len()-1 {
			paramType = paramType.Underlying().(*types.Slice).Elem()
		}

		typeArgNames = append(typeArgNames, v.getCSharpTypeName(paramType))
	}

	if results.Len() > 1 {
		ptrName, constraintName, wrapped = v.funcResultTupleWidening(funIdent, typeArgs, i, results, elemVar)
	}

	helper := "widenResult"

	if paramSig.Variadic() {
		helper = "widenVariadicResult"
	} else if params.Len() == 0 {
		helper = "widen"
	}

	return fmt.Sprintf("builtin.%s<%s>(%s, %s => %s)", helper, strings.Join(append(typeArgNames, ptrName, constraintName), ", "),
		source, elemVar, wrapped), true
}

// funcResultTupleWidening gives, for a func parameter with several results, the C# type of its results before and after the
// conversion and the conversion of the tuple `tuple`. Each result that is a projected type parameter goes through its
// adapter, the others pass through.
func (v *Visitor) funcResultTupleWidening(funIdent *ast.Ident, typeArgs *types.TypeList, i int, results *types.Tuple, tuple string) (from, to, conversion string) {
	declared := v.info.ObjectOf(funIdent).(*types.Func).Type().(*types.Signature).Params().At(i).Type().Underlying().(*types.Signature).Results()
	fromNames, toNames, items := make([]string, results.Len()), make([]string, results.Len()), make([]string, results.Len())

	for r := range results.Len() {
		fromNames[r] = v.getCSharpTypeName(results.At(r).Type())
		toNames[r], items[r] = fromNames[r], fmt.Sprintf("%s.Item%d", tuple, r+1)

		typeParam, isTypeParam := types.Unalias(declared.At(r).Type()).(*types.TypeParam)

		if !isTypeParam {
			continue
		}

		if ptr, constraint, checkConstraint, ok := v.funcResultProjectionChecked(funIdent, typeArgs, typeParam.Index()); ok {
			toNames[r] = v.getCSharpTypeName(constraint)
			items[r] = v.convertToProjectedInterfaceType(constraint, checkConstraint, ptr, items[r])
		}
	}

	return "(" + strings.Join(fromNames, ", ") + ")", "(" + strings.Join(toNames, ", ") + ")", "(" + strings.Join(items, ", ") + ")"
}

// instantiatedFuncParameter is the signature of the func that parameter `i` of a generic function takes at this call.
func (v *Visitor) instantiatedFuncParameter(funIdent *ast.Ident, i int) (*types.Signature, bool) {
	instance, ok := v.info.Instances[funIdent].Type.(*types.Signature)

	if !ok || i >= instance.Params().Len() {
		return nil, false
	}

	signature, ok := instance.Params().At(i).Type().Underlying().(*types.Signature)

	return signature, ok
}

// funcResultProjection is funcResultProjectionChecked with the CHECKED constraint dropped — the form
// every caller that only RENDERS or DECIDES takes, and the one the negative controls exercise.
//
// The checked form exists for the single caller that must ask a SATISFACTION question of the
// constraint as GO closed it rather than as C# renders it (convertToProjectedInterfaceType). Keeping
// that caller on its own entry point is what stops the projected form leaking into a types.Implements
// test somewhere else: this seat's first cut asked exactly that question of the projected form and
// refused a valid row, because Go has no return covariance.
func (v *Visitor) funcResultProjection(funIdent *ast.Ident, typeArgs *types.TypeList, k int) (types.Type, types.Type, bool) {
	arg, constraint, _, ok := v.funcResultProjectionChecked(funIdent, typeArgs, k)

	return arg, constraint, ok
}

// funcResultProjectionArg is funcResultProjectionArgChecked with the CHECKED constraint dropped; see
// funcResultProjection for why the two entry points are kept apart.
func (v *Visitor) funcResultProjectionArg(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (types.Type, types.Type, bool) {
	arg, constraint, _, ok := v.funcResultProjectionArgChecked(funIdent, typeArgs, i)

	return arg, constraint, ok
}

// funcReturnsTypeParam reports whether `typ` is a func type of which a result IS `tp`, whatever the func's parameters and
// its other results are: `func() T`, the constructor idiom `func(args…) (T, error)`, `func() (T, T)`.
//
// A result that only MENTIONS tp is refused, `func() ([]T, error)`: a slice of the box is not the box, and the element
// projection is a different mechanism with its own wrapping. So is a parameter that mentions it, `func(T) T`: the callee
// passes the interface there, and the caller's func takes the box.
func funcReturnsTypeParam(typ types.Type, tp *types.TypeParam) bool {
	sig, ok := typ.Underlying().(*types.Signature)

	if !ok || typeMentionsTypeParam(sig.Params(), tp, map[types.Type]bool{}) {
		return false
	}

	found := false

	for r := range sig.Results().Len() {
		resultType := sig.Results().At(r).Type()

		if result, isParam := types.Unalias(resultType).(*types.TypeParam); isParam && result == tp {
			found = true
		} else if typeMentionsTypeParam(resultType, tp, map[types.Type]bool{}) {
			return false
		}
	}

	return found
}

// funcResultProjectableArg reports whether a type argument is a kind funcResultProjection can carry:
// a POINTER to a named type (its box needs the pointer adapter, RED 3) or a DECLARED interface with
// methods (a sibling of the constraint needs the interface adapter, RED 4). An anonymous interface
// has no generated adapter class, and an empty one satisfies no method-set constraint.
func funcResultProjectableArg(arg types.Type) bool {
	switch t := types.Unalias(arg).(type) {
	case *types.Pointer:
		_, ok := types.Unalias(t.Elem()).(*types.Named)
		return ok
	case *types.Named:
		iface, ok := t.Underlying().(*types.Interface)
		return ok && iface.NumMethods() > 0
	}

	return false
}

// interfaceNominallyDerives reports whether an INTERFACE type argument already satisfies `constraint`
// nominally in the emitted C#: it IS the constraint, or the constraint sits in its transitive
// embedding closure (Go interface embedding is emitted as C# interface inheritance). A pointer argument
// never derives nominally — its box implements nothing — so it reports false.
func interfaceNominallyDerives(arg, constraint types.Type) bool {
	named, ok := types.Unalias(arg).(*types.Named)

	if !ok {
		return false
	}

	if _, isIface := named.Underlying().(*types.Interface); !isIface {
		return false
	}

	seen := map[types.Type]bool{}
	pending := []types.Type{named}

	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]

		if types.Identical(current, constraint) {
			return true
		}

		if seen[current] {
			continue
		}

		seen[current] = true

		if iface, ok := types.Unalias(current).Underlying().(*types.Interface); ok {
			for i := range iface.NumEmbeddeds() {
				if embedded, ok := types.Unalias(iface.EmbeddedType(i)).(*types.Named); ok {
					pending = append(pending, embedded)
				}
			}
		}
	}

	return false
}

// typeMentionsTypeParam reports whether `typ` uses `target` anywhere in its structure. Used to
// decide which FUNC-typed parameters of a constraint-proxy instantiation carry the proxy at a
// delegate boundary (see constraintProxyLambdaParams). The `seen` set terminates the recursion on
// a self-referential named type (`type node[T any] struct { next *node[T] }`).
func typeMentionsTypeParam(typ types.Type, target *types.TypeParam, seen map[types.Type]bool) bool {
	if typ == nil || target == nil {
		return false
	}

	if seen[typ] {
		return false
	}

	seen[typ] = true

	switch t := types.Unalias(typ).(type) {
	case *types.TypeParam:
		return t == target
	case *types.Pointer:
		return typeMentionsTypeParam(t.Elem(), target, seen)
	case *types.Slice:
		return typeMentionsTypeParam(t.Elem(), target, seen)
	case *types.Array:
		return typeMentionsTypeParam(t.Elem(), target, seen)
	case *types.Chan:
		return typeMentionsTypeParam(t.Elem(), target, seen)
	case *types.Map:
		return typeMentionsTypeParam(t.Key(), target, seen) || typeMentionsTypeParam(t.Elem(), target, seen)
	case *types.Tuple:
		for i := range t.Len() {
			if typeMentionsTypeParam(t.At(i).Type(), target, seen) {
				return true
			}
		}
	case *types.Signature:
		return typeMentionsTypeParam(t.Params(), target, seen) || typeMentionsTypeParam(t.Results(), target, seen)
	case *types.Named:
		if args := t.TypeArgs(); args != nil {
			for i := range args.Len() {
				if typeMentionsTypeParam(args.At(i), target, seen) {
					return true
				}
			}
		}
	}

	return false
}

// constraintProxyLambdaParams reports the lambda parameter list to re-wrap argument `i` of a
// generic FUNCTION call with, when that parameter is FUNC-typed and its signature mentions a
// PROXIED type parameter. C# renders such a delegate over the proxy (`Func<P224PointжnistPoint>`
// for Go's `newPoint func() P`), and a method-group conversion cannot apply the user-defined
// ж↔proxy conversion the proxy return needs — CS0407 on
// `testEquivalents(t, nistec.NewP224Point, …)`. The lambda re-wrap moves the conversion into the
// body, where it is an ordinary implicit conversion. Same remedy convCompositeLit already applies
// to a proxied struct's FUNC field initializer.
func (v *Visitor) constraintProxyLambdaParams(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (string, bool) {
	typeParams := v.signatureTypeParams(funIdent)

	if typeParams == nil || typeArgs == nil {
		return "", false
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return "", false
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Params() == nil || i >= sig.Params().Len() {
		return "", false
	}

	paramSig, ok := sig.Params().At(i).Type().Underlying().(*types.Signature)

	if !ok {
		return "", false
	}

	proxied := false

	for p := 0; p < typeParams.Len() && p < typeArgs.Len(); p++ {
		if _, ok := v.callTypeArgProxy(funIdent, typeParams, typeArgs, p); !ok {
			continue
		}

		if typeMentionsTypeParam(paramSig, typeParams.At(p), map[types.Type]bool{}) {
			proxied = true
			break
		}
	}

	if !proxied {
		return "", false
	}

	params := make([]string, paramSig.Params().Len())

	for p := range params {
		params[p] = fmt.Sprintf("%sp%d", ShadowVarMarker, p)
	}

	return strings.Join(params, ", "), true
}

// callTypeArgProxy is the constraint proxy type argument position `p` of a generic FUNCTION call renders as: the
// self-referential proxy, or the non-self one (nonSelfConstraintProxy.go). A func-typed parameter that mentions either
// renders its delegate over the proxy, so both take the lambda re-wrap below and the literal's proxy parameters.
func (v *Visitor) callTypeArgProxy(funIdent *ast.Ident, typeParams *types.TypeParamList, typeArgs *types.TypeList, p int) (string, bool) {
	if v.bindsBoxAt(funIdent, p, typeArgs.At(p)) {
		return "", false
	}

	if proxyName, ok := v.constraintProxyFor(typeParams.At(p), typeArgs.At(p)); ok {
		return proxyName, true
	}

	return v.nonSelfConstraintProxyFor(funIdent, typeParams, typeArgs, p)
}

// constraintProxyLitTypes reports, for a FUNC-LITERAL argument at position `i` of a generic
// FUNCTION call, the constraint-proxy C# type each of the literal's own parameters must be DECLARED
// as — keyed by parameter index, empty when none.
//
// The sibling constraintProxyLambdaParams above handles a METHOD-GROUP argument at such a position
// by re-wrapping it as a parameter-inferred lambda. A func LITERAL cannot take that remedy: it
// already IS the lambda and it renders its own parameter list from the Go signature, so at
// `T = ImplжConstrained` a `func(t T, mode int)` parameter emits `(ж<Impl> t, nint mode) => …`
// against a delegate that requires `Action<ImplжConstrained, nint>`. C# applies no user-defined
// conversion at a parameter DECLARATION — that is the whole of CS1678 + CS1661, one pair per call
// site, and 48 of net/http's 81 body diagnostics: its `run[T TBRun[T]](t T, f func(t T, mode
// testMode), opts ...any)` is called this way throughout the suite.
//
// The remedy is the same one the method-group case uses and the one convCompositeLit applies to a
// proxied struct's func field — MOVE THE CONVERSION to a position where C# performs it. Here the
// parameter is DECLARED at the proxy type under a synthesized name and the literal's body opens with
// `ж<Impl> t = Δp0;`, an ordinary implicit conversion through the operator the proxy already
// declares. Everything after that line is unchanged: the body still sees the Go name at its natural
// type, so no member access, capture, or nested literal inside it renders differently. Declaring the
// parameter at the proxy and letting the body use it directly would NOT work — the proxy's
// forwarders are explicit interface implementations, reachable through a type parameter's constraint
// but not by member lookup on the concrete proxy type.
//
// Restricted to a parameter whose type IS the proxied type parameter exactly. A type that merely
// MENTIONS it (`[]T`, `map[K]T`, `func(T)`) is deliberately excluded: `slice<ImplжConstrained>` and
// `slice<ж<Impl>>` are distinct generic instantiations with no conversion between them, so there is
// no single assignment that could stand in the prologue, and a wrong guess would trade a clear
// CS1678 for a wrong one. Such a shape does not occur in the corpus or in net/http; when one appears
// it needs its own decision, not an extension of this one.
//
// A RESULT that is the proxied type parameter (`func(T) T`, `func(T) (T, error)`) answers in results: a literal that
// states its result type states the proxy there (CS8934), and its return statements convert.
func (v *Visitor) constraintProxyLitTypes(funIdent *ast.Ident, typeArgs *types.TypeList, i int) (params, results map[int]string) {
	typeParams := v.signatureTypeParams(funIdent)

	if typeParams == nil || typeArgs == nil {
		return nil, nil
	}

	funcObj, ok := v.info.ObjectOf(funIdent).(*types.Func)

	if !ok {
		return nil, nil
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Params() == nil || i >= sig.Params().Len() {
		return nil, nil
	}

	paramSig, ok := sig.Params().At(i).Type().Underlying().(*types.Signature)

	if !ok {
		return nil, nil
	}

	proxyOf := map[*types.TypeParam]string{}

	for p := 0; p < typeParams.Len() && p < typeArgs.Len(); p++ {
		if proxyName, ok := v.callTypeArgProxy(funIdent, typeParams, typeArgs, p); ok {
			proxyOf[typeParams.At(p)] = proxyName
		}
	}

	if len(proxyOf) == 0 {
		return nil, nil
	}

	proxied := func(tuple *types.Tuple) map[int]string {
		names := map[int]string{}

		for p := range tuple.Len() {
			if typeParam, ok := types.Unalias(tuple.At(p).Type()).(*types.TypeParam); ok {
				if proxyName, ok := proxyOf[typeParam]; ok {
					names[p] = proxyName
				}
			}
		}

		return names
	}

	return proxied(paramSig.Params()), proxied(paramSig.Results())
}

// proxiedResultSignature is the C# result type a func literal states where the results in proxied, by index, are constraint
// proxies (constraintProxyLitTypes).
func (v *Visitor) proxiedResultSignature(results *types.Tuple, proxied map[int]string) string {
	names := make([]string, results.Len())

	for r := range results.Len() {
		if proxyName, ok := proxied[r]; ok {
			names[r] = proxyName
		} else {
			names[r] = v.getCSharpTypeName(results.At(r).Type())
		}
	}

	if len(names) == 1 {
		return names[0]
	}

	return "(" + strings.Join(names, ", ") + ")"
}

// writtenInstantiationNeedsConstraint reports whether a call whose callee WRITES its type arguments, `lib.Walk[*item](xs)`,
// names a pointer the callee reaches only inside []T parameters (sliceOnlyConstraintTypeArg) or as a func parameter's
// result (funcResultProjection), where the argument is projected to the constraint: the written box fails the
// emitted clause (CS0311), so the call renders its arguments from renderedTypeArgs, as the inferred call binds them. An
// inferred call keeps C#'s inference over the widened argument and is not asked.
func (v *Visitor) writtenInstantiationNeedsConstraint(callExpr *ast.CallExpr, funIdent *ast.Ident, typeArgs *types.TypeList) bool {
	switch ast.Unparen(callExpr.Fun).(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
	default:
		return false
	}

	if typeArgs == nil {
		return false
	}

	for i := range typeArgs.Len() {
		if _, ok := v.sliceOnlyConstraintTypeArg(funIdent, typeArgs, i); ok {
			return true
		}

		if _, _, ok := v.funcResultProjection(funIdent, typeArgs, i); ok {
			return true
		}
	}

	return false
}

// callNeedsConstraintProxy reports whether any type argument of a generic FUNCTION instantiation
// resolves to a self-referential constraint proxy. Such a call must render its type arguments
// EXPLICITLY even where Go inferred them from an ordinary value argument: C# would otherwise infer
// the box `ж<P224Point>` from the argument's own type and reject it against `where P : nistPoint<P>`
// (CS0311) — `benchmarkScalarMult(b, nistec.NewP224Point().SetGenerator(), 28)`.
func (v *Visitor) callNeedsConstraintProxy(funIdent *ast.Ident, typeArgs *types.TypeList) bool {
	if typeArgs == nil {
		return false
	}

	for i := 0; i < typeArgs.Len(); i++ {
		if _, ok := v.constraintProxySigArg(funIdent, typeArgs, i); ok {
			return true
		}
	}

	return false
}

// isPredeclaredComparable reports whether t is Go's built-in `comparable` — the universe-scope
// pseudo-interface, identified by having no package rather than by spelling alone, so a package's own
// `type comparable interface{…}` is never mistaken for it.
// isEmptyMethodSet reports whether t, seen through any alias, is an interface with no methods and no type set:
// `any`, `interface{}`, or a name for either. Embedded in an interface it contributes nothing, and it has no C#
// base to name: `any` is object, which no interface inherits (CS0527). Before the alias arm in
// typeIsTypeConstraint, an embedded `any` was read as a type-set term and kept only as a comment.
func isEmptyMethodSet(t types.Type) bool {
	iface, ok := types.Unalias(t).Underlying().(*types.Interface)

	return ok && iface.NumMethods() == 0 && iface.IsMethodSet()
}

func isPredeclaredComparable(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return false
	}

	obj := named.Obj()

	return obj != nil && obj.Pkg() == nil && obj.Name() == "comparable"
}

// isPredeclaredError reports whether a type is Go's predeclared error, the one interface with methods that no package
// declares.
func isPredeclaredError(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() == nil && named.Obj().Name() == "error"
}

// interfaceNeedsConstructible reports whether the declaration of a generic type needs `new()` on its index'th
// parameter, whose constraint is a union of value types C# has no word for. A struct's or a func type's does, as
// before. An interface's does only where it gives the parameter to a type whose own declaration has the clause, in a
// method's signature or as an interface it embeds.
func (v *Visitor) interfaceNeedsConstructible(named *types.Named, index int) bool {
	return namedNeedsConstructible(named.Origin(), index, map[*types.Named]bool{})
}

func namedNeedsConstructible(named *types.Named, index int, seen map[*types.Named]bool) bool {
	iface, ok := named.Underlying().(*types.Interface)

	if !ok {
		return true
	}

	if seen[named] {
		return false
	}

	seen[named] = true
	typeParam := named.TypeParams().At(index)
	var needs func(typ types.Type) bool

	needs = func(typ types.Type) bool {
		switch t := types.Unalias(typ).(type) {
		case *types.Named:
			for i := range t.TypeArgs().Len() {
				arg := t.TypeArgs().At(i)

				if arg == types.Type(typeParam) && namedNeedsConstructible(t.Origin(), i, seen) || needs(arg) {
					return true
				}
			}
		case *types.Pointer:
			return needs(t.Elem())
		case *types.Slice:
			return needs(t.Elem())
		case *types.Array:
			return needs(t.Elem())
		case *types.Chan:
			return needs(t.Elem())
		case *types.Map:
			return needs(t.Key()) || needs(t.Elem())
		case *types.Signature:
			for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
				for i := range tuple.Len() {
					if needs(tuple.At(i).Type()) {
						return true
					}
				}
			}
		}

		return false
	}

	for i := range iface.NumExplicitMethods() {
		if needs(iface.ExplicitMethod(i).Type()) {
			return true
		}
	}

	for i := range iface.NumEmbeddeds() {
		if needs(iface.EmbeddedType(i)) {
			return true
		}
	}

	return false
}

// isMethodSetWithPointerNamedUnion reports whether iface is a method set PLUS embedded unions whose
// every term is a pointer to a NAMED type, with no tilde and nothing else embedded — Go 1.24's
// crypto/internal/fips140 `Point[P]` constraints (ecdh, ecdsa), which open with
// `*nistec.P224Point | *nistec.P256Point | *nistec.P384Point | *nistec.P521Point` beside the method
// list crypto/elliptic's `nistPoint[T]` carries alone.
//
// The union restricts nothing a C# type can observe: visitInterfaceType emits it as a comment line
// and the partial interface as a pure method set, so a proxy implementing that interface is exactly
// the nistPoint proxy. IsMethodSet() answering false over the union was refusing on a Go-side property
// the emission had already dropped (RED 8, C2 sizing 0d6cd77a2, COORD 7bc9d58d4 candidate (a)).
//
// Deliberately narrow: an approximate term (`~*T`), a non-pointer term, a pointer to an unnamed type,
// or any embedded interface keeps the method-set refusal.
//
// Func types beside the methods are such terms too (interfaceTermsAreFuncs): C# says `Delegate` for them on the type parameter, and
// the interface says the methods.
func isMethodSetWithPointerNamedUnion(iface *types.Interface) bool {
	if iface == nil || iface.NumMethods() == 0 || iface.NumEmbeddeds() == 0 {
		return false
	}

	if interfaceTermsAreFuncs(iface) {
		return true
	}

	for i := range iface.NumEmbeddeds() {
		union, ok := iface.EmbeddedType(i).(*types.Union)

		if !ok {
			return false
		}

		for j := range union.Len() {
			term := union.Term(j)

			if term.Tilde() {
				return false
			}

			ptr, ok := types.Unalias(term.Type()).(*types.Pointer)

			if !ok {
				return false
			}

			if _, ok := types.Unalias(ptr.Elem()).(*types.Named); !ok {
				return false
			}
		}
	}

	return true
}

// constraintWithoutMethods is what the type terms of iface, a constraint that has methods beside them, say alone:
// `interface{ ~int64 }` for `interface{ ~int64; String() string }`, and Kinds for `interface{ Num[T]; Kinds }`. It is nil for
// a constraint with no type term, `comparable` included, and for one with a pointer term.
func constraintWithoutMethods(iface *types.Interface) types.Type {
	if iface.NumMethods() == 0 || interfaceHasPointerTerm(iface, 0) {
		return nil
	}

	var terms []types.Type

	for embedded := range iface.EmbeddedTypes() {
		inner, ok := embedded.Underlying().(*types.Interface)

		switch {
		case isPredeclaredComparable(embedded):
		case !ok:
			terms = append(terms, embedded)
		case inner.NumMethods() > 0:
			if without := constraintWithoutMethods(inner); without != nil {
				terms = append(terms, without)
			}
		case !isMethodSetBeyondComparable(inner):
			terms = append(terms, embedded)
		}
	}

	if len(terms) == 0 {
		return nil
	}

	if _, ok := terms[0].Underlying().(*types.Interface); ok && len(terms) == 1 {
		return terms[0]
	}

	return types.NewInterfaceType(nil, terms).Complete()
}

// isMethodSetBeyondComparable reports whether iface is a pure METHOD SET once an embedded
// `comparable` is discounted.
//
// Go's built-in `comparable` admits every ==-able type and no C# constraint can express that set, so
// the bare-constraint arm above emits nothing for it beyond `new()` — golib's `comparable<T>` CRTP is
// implemented by NOTHING. An interface that EMBEDS it inherits the same fact and must be treated the
// same way, but it was not: `type netipTypeCmp interface { comparable; netipType }` (net/netip's
// fuzz_test.go) made `IsMethodSet()` answer false, so the constraint took the generic CRTP form
// `where P : netipTypeCmp<P>` while visitInterfaceType had emitted the interface arity-0 — CS0308,
// the non-generic type cannot be used with type arguments. The two sides must agree, and the
// method-set side is the one that is expressible. The same holds one level down: an interface that
// embeds such a constraint (`type Keyed2 interface{ Keyed; Extra() int }`) carries its comparable.
//
// Every OTHER embedded type still has to be a method set: an interface mixing `comparable` with a
// real type-term union (`comparable; ~int | ~string`) restricts its type set in a way the arity-0
// form does not describe, and keeps the existing generic treatment.
func isMethodSetBeyondComparable(iface *types.Interface) bool {
	if iface == nil {
		return false
	}

	if iface.IsMethodSet() {
		return true
	}

	sawComparable := false

	for i := range iface.NumEmbeddeds() {
		embedded := iface.EmbeddedType(i)

		if isPredeclaredComparable(embedded) {
			sawComparable = true
			continue
		}

		embeddedIface, ok := embedded.Underlying().(*types.Interface)

		if !ok || !isMethodSetBeyondComparable(embeddedIface) {
			return false
		}

		// An embedded constraint that is not a pure method set carries comparable itself (`type Keyed2
		// interface{ Keyed; Extra() int }` with Keyed embedding comparable), so this interface does too.
		if !embeddedIface.IsMethodSet() {
			sawComparable = true
		}
	}

	return sawComparable
}

// typeParamPointerTerms reports whether every term of the type parameter's type set is a plain (non-tilde)
// POINTER type and the constraint carries no methods: `*ast.Node | *ast.Symbol | *checker.Type`, or a generic
// TYPE's single `[P *T]` core, which only a function's parameter list erases. Every type argument is then a ж<T>
// box, and a nil pointer reaches the parameter either as C# null (a zero value) or as the typed-nil box (a nil
// in a composite literal), so `x == nil` must ask golib's nilness rule (GoReflect.IsNilGoValue): the operator
// form has nothing to bind on an unconstrained T (CS8761), and a reference test alone misses the typed-nil box.
// Catalogue C4, EXPERIMENT-ts-readiness-2026-11-07.md; guarded by tests/Behavioral/PointerUnionNilCompare.
func typeParamPointerTerms(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	return ok && iface.NumMethods() == 0 && interfacePointerTermsOnly(iface, false, 0)
}

// typeParamNilablePointerTerms is typeParamPointerTerms with approximate terms admitted: every term of the type set
// is a pointer, `~*int` and `~*int | ~*string` included. A defined pointer type (`type IntPtr *int`) is then a type
// argument too, so the parameter is never erased to the pointer, and `p == nil` has no operator to bind (CS8761); the
// nil comparison asks golib's nilness rule, which answers a ж<T> box and a defined pointer type alike.
func typeParamNilablePointerTerms(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	return ok && iface.NumMethods() == 0 && interfacePointerTermsOnly(iface, true, 0)
}

// interfacePointerTermsOnly is typeParamPointerTerms' walk: every embedded element is a pointer, a union of
// pointers (approximate ones only when allowTilde), or a nested interface of the same kind, and there is at least one
// term. An embedded element that adds no term is skipped: `comparable`, directly or through a named interface, and
// `any`. Every pointer is comparable, so it leaves the type set as it is (`interface{ ~*int; comparable }`).
func interfacePointerTermsOnly(iface *types.Interface, allowTilde bool, depth int) bool {
	if depth > 8 || iface.NumEmbeddeds() == 0 {
		return false
	}

	terms := false

	for i := range iface.NumEmbeddeds() {
		if embeddedAddsNoTerm(iface.EmbeddedType(i), 0) {
			continue
		}

		terms = true

		switch embedded := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			for j := range embedded.Len() {
				term := embedded.Term(j)

				if _, isPointer := types.Unalias(term.Type()).(*types.Pointer); term.Tilde() && !allowTilde || !isPointer {
					return false
				}
			}
		case *types.Pointer:
		default:
			nested, ok := embedded.Underlying().(*types.Interface)

			if !ok || nested.NumMethods() != 0 || !interfacePointerTermsOnly(nested, allowTilde, depth+1) {
				return false
			}
		}
	}

	return terms
}

// isConstraintOnlyInterface reports whether t, seen through any alias, is an interface only a constraint can name: the
// predeclared `comparable`, or an interface with a type set beyond its methods (a type term, or an embedded
// comparable). Go allows no value of such a type, and C# declares it generic in the implementing type (`Number<ΔT>`)
// or not at all, so no `global using` can name it: `global using CmpAlias = go.comparable;` was CS0305.
func isConstraintOnlyInterface(t types.Type) bool {
	if isPredeclaredComparable(t) {
		return true
	}

	iface, ok := types.Unalias(t).Underlying().(*types.Interface)

	return ok && !iface.IsMethodSet()
}

// constraintDeclaredTarget answers the interface a constraint names when it names it through a declaration C# does
// not carry: an alias (`type CmpAlias = comparable`, `type NumAlias = Number`) or a defined type over an interface
// (`type Cmp2 Cmp`) whose target is constraint-only (isConstraintOnlyInterface). Such a declaration emits no
// `global using` (visitTypeSpec), so the constraint is decided and spelled by its target. Any other constraint is
// answered as it is.
func constraintDeclaredTarget(constraint types.Type) types.Type {
	target := types.Unalias(interfaceAliasTarget(constraint))

	if target != constraint && isConstraintOnlyInterface(target) {
		return target
	}

	return constraint
}

// embeddedAddsNoTerm reports whether an element embedded in a constraint narrows its type set by no term: the
// predeclared `comparable`, or an interface without methods whose own elements are all of that kind (`any`,
// `interface{ comparable }`, a named interface over either).
func embeddedAddsNoTerm(embedded types.Type, depth int) bool {
	if isPredeclaredComparable(embedded) {
		return true
	}

	iface, ok := types.Unalias(embedded).Underlying().(*types.Interface)

	if !ok || depth > 8 || iface.NumMethods() != 0 {
		return false
	}

	for i := range iface.NumEmbeddeds() {
		if !embeddedAddsNoTerm(iface.EmbeddedType(i), depth+1) {
			return false
		}
	}

	return true
}

// typeParamCorePointer returns the core type of a type parameter whose type set is all pointers with ONE underlying
// pointer type and whose constraint carries no methods: `[P ~*T]`, `[P *T | NamedPtr]` with `type NamedPtr *T`. Go
// converts such a P to and from that pointer and dereferences it (ICorePointer). A set whose terms have different
// underlying pointers (`*int | *string`) has no core type, and Go allows none of those operations on it.
func typeParamCorePointer(tp *types.TypeParam) (*types.Pointer, bool) {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)

	if !ok || iface.NumMethods() != 0 {
		return nil, false
	}

	var core *types.Pointer

	if !interfaceCorePointerTerms(iface, 0, &core) || core == nil {
		return nil, false
	}

	return core, true
}

// arrayCore answers a type's array: its underlying array, or the core array of a type parameter, `A` with `[A ~[2]T]`.
func arrayCore(t types.Type) (*types.Array, bool) {
	if t == nil {
		return nil, false
	}

	return pointerArrayCore(types.NewPointer(t))
}

// isTypeParamArray reports whether t is a type parameter whose core type is an array, `A` with `[A ~[2]T]`. Such a
// value is inherently heap-allocated to the escape analysis (its underlying type is the constraint interface), yet an
// element's address, `&a[i]` or a field chain under one, points INTO the value's own storage exactly as it does for a
// concrete array, so the value needs its box for that address as a concrete array does.
func isTypeParamArray(t types.Type) bool {
	if _, isTypeParam := types.Unalias(t).(*types.TypeParam); !isTypeParam {
		return false
	}

	_, ok := arrayCore(t)
	return ok
}

// arrayTermsCore is the array of a type parameter whose type set holds arrays of one element type and several lengths,
// `[4]byte | [8]byte`, or slices beside arrays, `[]int | [5]int`. Go gives such a parameter no core type, but it indexes one
// and takes an element's address, and its value may be an array, so it is an array wherever a copy or an address is taken.
// A slice keeps Go's meaning there: golib's copy of a slice is its header, and its element's address points into its
// storage. The length of the array answered is one term's only: read its element, never its length.
func arrayTermsCore(typeParam *types.TypeParam) (*types.Array, bool) {
	terms := typeParamTermTypes(typeParam)

	if _, ok := arrayTermsElem(terms); !ok {
		return nil, false
	}

	for _, term := range terms {
		if array, ok := term.Underlying().(*types.Array); ok {
			return array, true
		}
	}

	return nil, false
}

// pointerArrayCore answers the array a pointer points to: its element's underlying array, or the core array of a type
// parameter element, `*A` with `[A ~[2]T]`, which Go indexes and addresses through the pointer as it does `*[2]T`.
func pointerArrayCore(pointer *types.Pointer) (*types.Array, bool) {
	if typeParam, ok := types.Unalias(pointer.Elem()).(*types.TypeParam); ok {
		iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

		if !ok {
			return nil, false
		}

		var core types.Type

		if !interfaceCoreTerms(iface, 0, &core, func(t types.Type) bool { _, ok := t.(*types.Array); return ok }) || core == nil {
			return arrayTermsCore(typeParam)
		}

		return core.(*types.Array), true
	}

	array, ok := pointer.Elem().Underlying().(*types.Array)

	return array, ok
}

// interfaceCoreTerms is pointerArrayCore's walk, typeParamCorePointer's for any kind: every term of every embedded
// element has an underlying type of the kind, identical to the first one found.
func interfaceCoreTerms(iface *types.Interface, depth int, core *types.Type, kind func(types.Type) bool) bool {
	if depth > 8 || iface.NumEmbeddeds() == 0 {
		return false
	}

	same := func(t types.Type) bool {
		underlying := t.Underlying()

		if !kind(underlying) {
			return false
		}

		if *core == nil {
			*core = underlying
		}

		return types.Identical(*core, underlying)
	}

	for i := range iface.NumEmbeddeds() {
		if embeddedAddsNoTerm(iface.EmbeddedType(i), 0) {
			continue
		}

		switch embedded := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			for j := range embedded.Len() {
				if !same(embedded.Term(j).Type()) {
					return false
				}
			}
		default:
			if nested, ok := embedded.Underlying().(*types.Interface); ok {
				if !interfaceCoreTerms(nested, depth+1, core, kind) {
					return false
				}
			} else if !same(embedded) {
				return false
			}
		}
	}

	return true
}

// interfaceCorePointerTerms is typeParamCorePointer's walk: every term of every embedded element, a nested interface's
// included, has a pointer underlying type identical to the first one found.
func interfaceCorePointerTerms(iface *types.Interface, depth int, core **types.Pointer) bool {
	if depth > 8 || iface.NumEmbeddeds() == 0 {
		return false
	}

	same := func(t types.Type) bool {
		pointer, ok := t.Underlying().(*types.Pointer)

		if !ok {
			return false
		}

		if *core == nil {
			*core = pointer
		}

		return types.Identical(*core, pointer)
	}

	for i := range iface.NumEmbeddeds() {
		// An element that adds no term (`any`, `comparable`, a methodless interface with no terms) leaves the set as
		// it is.
		if embeddedAddsNoTerm(iface.EmbeddedType(i), 0) {
			continue
		}

		switch embedded := types.Unalias(iface.EmbeddedType(i)).(type) {
		case *types.Union:
			for j := range embedded.Len() {
				if !same(embedded.Term(j).Type()) {
					return false
				}
			}
		default:
			if nested, ok := embedded.Underlying().(*types.Interface); ok {
				if nested.NumMethods() != 0 || !interfaceCorePointerTerms(nested, depth+1, core) {
					return false
				}
			} else if !same(embedded) {
				return false
			}
		}
	}

	return true
}

// pointerMethodCoreBox renders an erased pointer-method parameter's box, `ж<T>`.
func (v *Visitor) pointerMethodCoreBox(pointer *types.Pointer) string {
	return fmt.Sprintf("%s<%s>", PointerPrefix, convertToCSTypeName(v.getAliasQualifiedTypeName(pointer.Elem(), false)))
}

// isGenericConstraintNamed reports whether a constraint is an instantiated generic interface, `equaler[T]` or the named
// view of an inline constraint whose lift takes type parameters (`oneSelf_T<T>`).
func isGenericConstraintNamed(constraint types.Type) bool {
	named, ok := types.Unalias(constraint).(*types.Named)
	return ok && named.TypeArgs().Len() > 0
}
