// NamedArrayIdentityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;
using reflect = go.reflect_package;

namespace GolibTests;

// A container of a NAMED array (`[]quad`, `type quad [4]int32`) is one Go type, but its descriptor cargo arrives in two
// spellings: a value or a builder (SliceOf, PointerTo, MapOf, ChanOf) hands quad's own length down as dims ([4]), while
// TypeFor and a typed nil carry none. abi.synthType interns on the dims, so the two spellings were two descriptors and
// TypeOf(x) == TypeOf(y) answered false for one type. A named element answers its own length from its own marker when
// Elem() builds it, so synthType drops every dims position past the first named element: one spelling per Go type.
//
// GenQuad (SizedArrayNamedElementTests.cs) is the go2cs-gen shape of `type quad [4]int32`.
[TestClass]
public class NamedArrayIdentityTests
{
    [TestMethod]
    public void ASliceOfANamedArrayIsOneDescriptor()
    {
        Assert.AreSame(abi.synthType(typeof(slice<GenQuad>), null), abi.synthType(typeof(slice<GenQuad>), [4]),
            "[]quad with and without quad's own dims");
    }

    [TestMethod]
    public void APointerToANamedArrayIsOneDescriptor()
    {
        Assert.AreSame(abi.synthType(typeof(ж<GenQuad>), null), abi.synthType(typeof(ж<GenQuad>), [4]),
            "*quad with and without quad's own dims");
    }

    [TestMethod]
    public void AChannelOfANamedArrayIsOneDescriptor()
    {
        Assert.AreSame(abi.synthType(typeof(channel<GenQuad>), null), abi.synthType(typeof(channel<GenQuad>), [4]),
            "chan quad with and without quad's own dims");
    }

    [TestMethod]
    public void AMapOfANamedArrayIsOneDescriptor()
    {
        Assert.AreSame(abi.synthType(typeof(map<@string, GenQuad>), null), abi.synthType(typeof(map<@string, GenQuad>), [4]),
            "map[string]quad with and without quad's own dims");
    }

    [TestMethod]
    public void AMapKeyedByAnArrayOfANamedArrayIsOneDescriptor()
    {
        // map[[2]quad]int: the key's 2 is the key type's own, its 4 is quad's.
        ж<abi.Type> withQuad = abi.synthType(typeof(map<array<GenQuad>, nint>), null, null, GoChanDir.Unstamped, [2, 4]);
        ж<abi.Type> without = abi.synthType(typeof(map<array<GenQuad>, nint>), null, null, GoChanDir.Unstamped, [2]);

        Assert.AreSame(without, withQuad, "map[[2]quad]int with and without quad's own dims in the key");
        CollectionAssert.AreEqual(new nint[] { 2 }, withQuad.Value.keyDims, "the key keeps its own length");
    }

    [TestMethod]
    public void AnArrayOfANamedArrayKeepsItsOwnLength()
    {
        ж<abi.Type> withQuad = abi.synthType(typeof(array<GenQuad>), [2, 4]);

        Assert.AreSame(abi.synthType(typeof(array<GenQuad>), [2]), withQuad, "[2]quad with and without quad's own dims");
        CollectionAssert.AreEqual(new nint[] { 2 }, withQuad.Value.arrayDims, "[2]quad keeps its 2");
    }

    [TestMethod]
    public void ANamedArrayBelowUnnamedLevelsIsOneDescriptor()
    {
        // [][3][2]quad: the slice passes its element's dims down unshifted, and both unnamed levels are kept.
        ж<abi.Type> withQuad = abi.synthType(typeof(slice<array<array<GenQuad>>>), [3, 2, 4]);

        Assert.AreSame(abi.synthType(typeof(slice<array<array<GenQuad>>>), [3, 2]), withQuad);
        CollectionAssert.AreEqual(new nint[] { 3, 2 }, withQuad.Value.arrayDims);
    }

    [TestMethod]
    public void AFuncParameterOfANamedArrayIsOneDescriptor()
    {
        Assert.AreSame(abi.synthType(typeof(Action<slice<GenQuad>>), null, null),
            abi.synthType(typeof(Action<slice<GenQuad>>), null, [[4]]), "func([]quad) with and without quad's own dims");
        Assert.AreSame(abi.synthType(typeof(Action<GenQuad>), null, null),
            abi.synthType(typeof(Action<GenQuad>), null, [[4]]), "func(quad) with and without quad's own dims");
    }

    [TestMethod]
    public void UnnamedArrayLevelsKeepEveryDim()
    {
        // Nothing named anywhere: [2][3]int and *[2][3]int spell every length themselves.
        CollectionAssert.AreEqual(new nint[] { 2, 3 }, abi.synthType(typeof(array<array<nint>>), [2, 3]).Value.arrayDims);
        CollectionAssert.AreEqual(new nint[] { 2, 3 }, abi.synthType(typeof(ж<array<array<nint>>>), [2, 3]).Value.arrayDims);
    }

    [TestMethod]
    public void TheBuildersMeetTheTypeOnlyRoutes()
    {
        reflect.Type quad = reflect.TypeFor<GenQuad>();

        Assert.AreSame(reflect.TypeFor<slice<GenQuad>>(), reflect.SliceOf(quad), "SliceOf(quad) == TypeFor[[]quad]");
        Assert.AreSame(reflect.TypeFor<ж<GenQuad>>(), reflect.PointerTo(quad), "PointerTo(quad) == TypeFor[*quad]");
        Assert.AreSame(reflect.TypeFor<map<@string, GenQuad>>(), reflect.MapOf(reflect.TypeFor<@string>(), quad),
            "MapOf(string, quad) == TypeFor[map[string]quad]");
        Assert.AreSame(reflect.TypeFor<channel<GenQuad>>(), reflect.ChanOf(reflect.BothDir, quad), "ChanOf(quad) == TypeFor[chan quad]");
        Assert.AreEqual((nint)4, reflect.SliceOf(quad).Elem().Len(), "Elem() of SliceOf(quad) answers quad's length");
    }

    [TestMethod]
    public void AnArrayOfANamedArraySizesFromTheNamedDeclaration()
    {
        // StructOf sizes an array field from the field type's own dims, which are [2] once quad's 4 is dropped.
        Assert.IsTrue(GoReflect.TryGoSizeOf(typeof(array<GenQuad>), [2], out nuint size), "[2]quad sized from [2]");
        Assert.AreEqual((nuint)32, size, "2 x quad (4 x int32)");
        Assert.AreEqual((nint)32, (nint)reflect.ArrayOf(2, reflect.TypeFor<GenQuad>()).Size(), "ArrayOf(2, quad).Size()");
    }

    // A converter-lifted `struct{ F int }`, mirrored exactly as the converter emits one.
    [GoType("dyn")]
#pragma warning disable CS0649
    private struct DynF
    {
        public nint F;
    }
#pragma warning restore CS0649

    [TestMethod]
    public void StructOfReturnsTheProgramsOwnStructType()
    {
        // R-STRUCTOF-EQ: Go's StructOf answers the binary's own type when the program declares a struct with the same
        // fields (reflect's TestStructOf, "check that type already in binary is found", and TestStructOfAnonymous). The
        // converter lifts `struct{ F int }` to a [GoType("dyn")] value type, so StructOf([F int]) must BE that type: ==
        // holds, a value StructOf builds asserts to it, and its zero value has it as its dynamic type.
        reflect.Type minted = reflect.StructOf(slice<reflect.StructField>([new reflect.StructField { Name = "F", Type = reflect.TypeFor<nint>() }]));
        reflect.Type declared = reflect.TypeOf(new DynF());

        Assert.IsTrue(builtin.AreEqual(minted, declared), "StructOf([F int]) == TypeOf(struct{ F int }{}) (Go: true)");
        Assert.IsInstanceOfType(reflect.New(minted).Elem().Interface(), typeof(DynF), "New(StructOf([F int])).Elem().Interface().(struct{ F int })");
        Assert.IsTrue(builtin.AreEqual(reflect.TypeOf(reflect.Zero(minted).Interface()), declared), "TypeOf(Zero(StructOf([F int])).Interface()) == TypeOf(struct{ F int }{})");
        Assert.IsTrue(minted.AssignableTo(declared) && declared.AssignableTo(minted), "assignable both ways");
    }

    [TestMethod]
    public void StructOfMintsAShapeTheProgramDoesNotDeclare()
    {
        // Control: no lift in the loaded assemblies has a field named like this, so StructOf mints, and the mint is
        // interned, so a second call answers the same type.
        string name = "Unlifted" + Guid.NewGuid().ToString("N");
        reflect.Type first = reflect.StructOf(slice<reflect.StructField>([new reflect.StructField { Name = name, Type = reflect.TypeFor<nint>() }]));
        reflect.Type again = reflect.StructOf(slice<reflect.StructField>([new reflect.StructField { Name = name, Type = reflect.TypeFor<nint>() }]));

        Assert.IsTrue(builtin.AreEqual(first, again), "one shape, one type");
        Assert.IsFalse(builtin.AreEqual(first, reflect.TypeOf(new DynF())), "a different field name is a different type");
        Assert.IsTrue(reflect.New(first).Elem().Interface().GetType().Assembly.IsDynamic, "a shape the program does not declare is minted");
    }
}
