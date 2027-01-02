// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.go;

using iter = iter_package;
using System.Collections.Generic;

partial class types_package {

// This file defines go1.23 iterator methods for a variety of data
// types. They are not mirrored to cmd/compile/internal/types2, as
// there is no point doing so until the bootstrap compiler it at least
// go1.23; therefore go1.23-style range statements should not be used
// in code common to types and types2, though clients of go/types are
// free to use them.

// Methods returns a go1.23 iterator over all the methods of an
// interface, ordered by Id.
//
// Example: for m := range t.Methods() { ... }
internal static iter.Seq<ж<Func>> Methods⁔(/*this*/ ж<Interface> Ꮡt) {
    return iter.Iterator(Methods_func1);
    [GoFunc("(*Interface).Methods.func1")] IEnumerable<ж<Func>> Methods_func1() {
        foreach (var i in range(Ꮡt.NumMethods())) {
            yield return Ꮡt.Method(i);
        }
    }
}

// ExplicitMethods returns a go1.23 iterator over the explicit methods of
// an interface, ordered by Id.
//
// Example: for m := range t.ExplicitMethods() { ... }
internal static iter.Seq<ж<Func>> ExplicitMethods⁔(/*this*/ ж<Interface> Ꮡt) {
    return iter.Iterator(ExplicitMethods_func1);
    [GoFunc("(*Interface).ExplicitMethods.func1")] IEnumerable<ж<Func>> ExplicitMethods_func1() {
        foreach (var i in range(Ꮡt.NumExplicitMethods())) {
            yield return Ꮡt.ExplicitMethod(i);
        }
    }
}

// EmbeddedTypes returns a go1.23 iterator over the types embedded within an interface.
//
// Example: for e := range t.EmbeddedTypes() { ... }
internal static iter.Seq<Type> EmbeddedTypes⁔(/*this*/ ж<Interface> Ꮡt) {
    return iter.Iterator(EmbeddedTypes_func1);
    [GoFunc("(*Interface).EmbeddedTypes.func1")] IEnumerable<Type> EmbeddedTypes_func1() {
        foreach (var i in range(Ꮡt.NumEmbeddeds())) {
            yield return Ꮡt.EmbeddedType(i);
        }
    }
}

// Methods returns a go1.23 iterator over the declared methods of a named type.
//
// Example: for m := range t.Methods() { ... }
internal static iter.Seq<ж<Func>> Methods⁔(/*this*/ ж<Named> Ꮡt) {
    return iter.Iterator(Methods_func1);
    [GoFunc("(*Named).Methods.func1")] IEnumerable<ж<Func>> Methods_func1() {
        foreach (var i in range(Ꮡt.NumMethods())) {
            yield return Ꮡt.Method(i);
        }
    }
}

// Children returns a go1.23 iterator over the child scopes nested within scope s.
//
// Example: for child := range scope.Children() { ... }
internal static iter.Seq<ж<Scope>> Children⁔(/*this*/ ж<Scope> Ꮡs) {
    return iter.Iterator(Children_func1);
    [GoFunc("(*Scope).Children.func1")] IEnumerable<ж<Scope>> Children_func1() {
        foreach (var i in range(Ꮡs.NumChildren())) {
            yield return Ꮡs.Child(i);
        }
    }
}

// Fields returns a go1.23 iterator over the fields of a struct type.
//
// Example: for field := range s.Fields() { ... }
internal static iter.Seq<ж<Var>> Fields⁔(/*this*/ ж<Struct> Ꮡs) {
    return iter.Iterator(Fields_func1);
    [GoFunc("(*Struct).Fields.func1")] IEnumerable<ж<Var>> Fields_func1() {
        foreach (var i in range(Ꮡs.NumFields())) {
            yield return Ꮡs.Field(i);
        }
    }
}

// Variables returns a go1.23 iterator over the variables of a tuple type.
//
// Example: for v := range tuple.Variables() { ... }
internal static iter.Seq<ж<Var>> Variables⁔(/*this*/ ж<Tuple> Ꮡt) {
    return iter.Iterator(Variables_func1);
    [GoFunc("(*Tuple).Variables.func1")] IEnumerable<ж<Var>> Variables_func1() {
        foreach (var i in range(Ꮡt.Len())) {
            yield return Ꮡt.At(i);
        }
    }
}

// Methods returns a go1.23 iterator over the methods of a method set.
//
// Example: for method := range s.Methods() { ... }
internal static iter.Seq<ж<Selection>> Methods⁔(/*this*/ ж<MethodSet> Ꮡs) {
    return iter.Iterator(Methods_func1);
    [GoFunc("(*MethodSet).Methods.func1")] IEnumerable<ж<Selection>> Methods_func1() {
        foreach (var i in range(Ꮡs.Len())) {
            yield return Ꮡs.At(i);
        }
    }
}

// Terms returns a go1.23 iterator over the terms of a union.
//
// Example: for term := range union.Terms() { ... }
internal static iter.Seq<ж<Term>> Terms⁔(/*this*/ ж<Union> Ꮡu) {
    return iter.Iterator(Terms_func1);
    [GoFunc("(*Union).Terms.func1")] IEnumerable<ж<Term>> Terms_func1() {
        foreach (var i in range(Ꮡu.Len())) {
            yield return Ꮡu.Term(i);
        }
    }
}

// TypeParams returns a go1.23 iterator over a list of type parameters.
//
// Example: for tparam := range l.TypeParams() { ... }
internal static iter.Seq<ж<TypeParam>> TypeParams⁔(/*this*/ ж<TypeParamList> Ꮡl) {
    return iter.Iterator(TypeParams_func1);
    [GoFunc("(*TypeParamList).TypeParams.func1")] IEnumerable<ж<TypeParam>> TypeParams_func1() {
        foreach (var i in range(Ꮡl.Len())) {
            yield return Ꮡl.At(i);
        }
    }
}

// Types returns a go1.23 iterator over the elements of a list of types.
//
// Example: for t := range l.Types() { ... }
internal static iter.Seq<Type> Types⁔(/*this*/ ж<TypeList> Ꮡl) {
    return iter.Iterator(Types_func1);
    [GoFunc("(*TypeList).Types.func1")] IEnumerable<Type> Types_func1() {
        foreach (var i in range(Ꮡl.Len())) {
            yield return Ꮡl.At(i);
        }
    }
}

} // end types_package
