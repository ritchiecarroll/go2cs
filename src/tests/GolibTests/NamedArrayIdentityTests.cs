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
}
