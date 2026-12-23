// DefinedContainerDimsTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;
using reflect = go.reflect_package;
using SigDims = go.golib.GoSigDims;

namespace GolibTests;

// R-NADIM-ELEM's golib half. A defined container's array lengths are TYPE-level cargo: the converter stamps a defined
// slice, map or channel's element dims as [GoArrayDims] (go2cs-gen re-emits the dims comment), a defined map's key
// dims as [GoMapKeyDims], and the dims of a defined func's signature on its delegate's own Invoke. synthType reads the
// key and signature stamps when no cargo arrives, so a TypeFor or nil route and a value route are one descriptor. And
// reflect.MakeSlice sizes an UNNAMED array element from the descriptor, as Zero and New already size theirs.
// The ReflectDefinedContainerDims and ReflectDefinedFuncResultDims behavioral rows are the end-to-end proof.
[TestClass]
public class DefinedContainerDimsTests
{
    // `type F func([3]int)`, as the converter emits it.
    public delegate void DefinedFunc([GoArrayDims(3)] array<nint> _);

    // `type R func() [2]int` and `type P func(f func([2]int) int)`, as the converter emits them.
    [return: GoSigDims("func()([2])")]
    public delegate array<nint> DefinedResult();

    public delegate void DefinedFuncParam([GoSigDims("func([2])")] Func<array<nint>, nint> f);

    // `type G[T any] func(T) (T, [2]int)`, as the converter emits it.
    [return: GoSigDims("func()(,[2])")]
    public delegate (T, array<nint>) GenericFunc<T>(T _);

    // `type S struct { G3 G[[3]int]; G4 G[[4]int] }`.
    public struct GenericFuncFields
    {
        public GenericFunc<array<nint>> G3;
        public GenericFunc<array<nint>> G4;
    }

    [GoMapKeyDims(2)]
    private struct KeyStamped;

    private struct Unstamped;

    [TestMethod]
    public void ADefinedFuncTypeAnswersItsParameterDimsFromItsOwnInvoke()
    {
        nint[]?[]? dims = GoReflect.DelegateTypeDims(typeof(DefinedFunc)).paramDims;

        Assert.IsNotNull(dims, "the delegate's Invoke carries [GoArrayDims(3)]");
        CollectionAssert.AreEqual(new nint[] { 3 }, dims![0]);
        Assert.AreEqual((nint)3, reflect.TypeFor<DefinedFunc>().In(0).Len(), "TypeFor[F]().In(0).Len()");
    }

    [TestMethod]
    public void ADefinedFuncTypeIsOneDescriptorWithAndWithoutValueCargo()
    {
        Assert.AreSame(abi.synthType(typeof(DefinedFunc), null, null), abi.synthType(typeof(DefinedFunc), null, [[3]]),
            "F from TypeFor (no cargo) and from a value (its target method's [3])");
    }

    // A value states its results' lengths on its method. Without them on the declaration, reflect had a second type R:
    // a struct field of type R was not the type of the value stored in it.
    [TestMethod]
    public void ADefinedFuncTypesResultLengthsAreOneDescriptorWithAndWithoutAValue()
    {
        DefinedResult stated = [return: GoSigDims("func()([2])")] () => new nint[] { 1, 2 }.array(2);
        DefinedResult unstated = () => new nint[] { 1, 2 }.array(2);

        Assert.AreEqual((nint)2, reflect.TypeFor<DefinedResult>().Out(0).Len(), "TypeFor[R]().Out(0).Len()");
        Assert.IsTrue(builtin.AreEqual(reflect.TypeFor<DefinedResult>(), reflect.TypeOf(stated)), "TypeFor[R]() == TypeOf(r)");
        Assert.IsTrue(builtin.AreEqual(reflect.TypeFor<DefinedResult>(), reflect.TypeOf(unstated)), "a value whose method states nothing");
    }

    [TestMethod]
    public void ADefinedFuncTypesFuncParameterLengthsAreOneDescriptorWithAndWithoutAValue()
    {
        DefinedFuncParam value = ([GoSigDims("func([2])")] Func<array<nint>, nint> f) => { };

        Assert.AreEqual((nint)2, reflect.TypeFor<DefinedFuncParam>().In(0).In(0).Len(), "TypeFor[P]().In(0).In(0).Len()");
        Assert.IsTrue(builtin.AreEqual(reflect.TypeFor<DefinedFuncParam>(), reflect.TypeOf(value)), "TypeFor[P]() == TypeOf(p)");
    }

    // `type P[T any] func(T) (T, [2]int)` over `[3]int`: only the value knows the 3, and the declaration knows the 2.
    [TestMethod]
    public void ADeclarationAndAValueCompleteEachOthersSignature()
    {
        SigDims declared = SigDims.Parse("func(,func([2],))(,[2],[4])");
        SigDims value = SigDims.Parse("func(,func(,[5]))([3],,[4][6])");

        Assert.AreEqual("func(,func([2],[5]))([3],[2],[4][6])", SigDims.Union(declared, value)!.Text);
        Assert.AreEqual("func(,func([2],[5]))([3],[2],[4][6])", SigDims.Union(value, declared)!.Text);
        Assert.AreSame(declared, SigDims.Union(declared, null), "no value");
        Assert.AreSame(value, SigDims.Union(null, value), "no declaration");
        Assert.AreSame(declared, SigDims.Union(declared, SigDims.Parse(declared.Text)), "one text");
        Assert.IsNull(SigDims.Union(null, null));
    }

    // `type N func([3]int, [2]int)` over a generic function `func f[T any](T, [2]int)`: its method knows only the 2.
    [TestMethod]
    public void ADeclarationAndAValueCompleteEachOthersParameters()
    {
        nint[]?[] declared = [[3], [2]];
        nint[]?[] value = [null, [2]];

        Assert.AreSame(declared, SigDims.UnionDims(value, declared), "the declaration says all that the value does");
        Assert.AreSame(declared, SigDims.UnionDims(declared, value));
        Assert.AreSame(declared, SigDims.UnionDims(null, declared), "no value");
        Assert.IsNull(SigDims.UnionDims(null, null));

        nint[]?[] joined = SigDims.UnionDims([null, [2]], [[4, 6]])!;
        CollectionAssert.AreEqual(new nint[] { 4, 6 }, joined[0]);
        CollectionAssert.AreEqual(new nint[] { 2 }, joined[1]);
        Assert.AreSame(abi.synthType(typeof(DefinedFunc), null, null), abi.synthType(typeof(DefinedFunc), null, [null]), "a value that states no length");
    }

    // PIN, known issue "Reflection refuses the length of a func type's array result without a func value": G[[3]int]
    // and G[[4]int] are one C# type, and no route without a value knows the length of the type argument. A cure turns
    // the last three lines red.
    [TestMethod]
    public void AGenericFuncTypeOverAnArrayIsKnownOnlyByItsValues()
    {
        GenericFunc<array<nint>> value = [return: GoSigDims("func()([3],[2])")] ([GoArrayDims(3)] array<nint> a) => (a, new nint[] { 1, 2 }.array(2));

        Assert.AreEqual((nint)3, reflect.TypeOf(value).Out(0).Len(), "TypeOf(g).Out(0).Len()");
        Assert.IsFalse(builtin.AreEqual(reflect.TypeFor<GenericFunc<array<nint>>>(), reflect.TypeOf(value)), "TypeFor[G[[3]int]]() == TypeOf(g), true in Go");
        reflect.Type fields = reflect.TypeFor<GenericFuncFields>();
        Assert.IsFalse(builtin.AreEqual(fields.Field(0).Type, reflect.TypeOf(value)), "TypeFor[S]().Field(0).Type == TypeOf(g), true in Go");
        Assert.IsTrue(builtin.AreEqual(fields.Field(0).Type, fields.Field(1).Type), "the types of G3 and G4 are equal, false in Go");
    }

    [TestMethod]
    public void AnUnstampedDelegateTypeCarriesNoDims()
    {
        Assert.AreEqual((null, null), GoReflect.DelegateTypeDims(typeof(Func<array<nint>, bool>)), "Func<> declares nothing");
        Assert.AreEqual((null, null), GoReflect.DelegateTypeDims(typeof(Action)), "no parameters");
        Assert.AreEqual((null, null), GoReflect.DelegateTypeDims(typeof(string)), "not a delegate");
    }

    [TestMethod]
    public void AKeyStampOnATypeIsReadBack()
    {
        CollectionAssert.AreEqual(new nint[] { 2 }, GoReflect.TypeStampedKeyDims(typeof(KeyStamped)), "[GoMapKeyDims(2)] on the type");
        Assert.IsNull(GoReflect.TypeStampedKeyDims(typeof(Unstamped)));
    }

    [TestMethod]
    public void MakeSliceSizesAnUnnamedArrayElementUpToCap()
    {
        reflect.Type typ = reflect.SliceOf(reflect.ArrayOf(3, reflect.TypeFor<nint>()));
        reflect.Value made = reflect.MakeSlice(typ, 2, 3);

        Assert.AreEqual((nint)3, made.Index(0).Len(), "MakeSlice([][3]int, 2, 3).Index(0).Len()");
        Assert.AreEqual((nint)3, made.Slice(0, 3).Index(2).Len(), "a slot past len, within cap, is a zeroed [3]int too");
        Assert.IsTrue(builtin.AreEqual(typ, made.Type()), "the made slice keeps the descriptor's dims: made.Type() == typ");

        made.Index(1).Index(2).SetInt(7);
        Assert.AreEqual(7L, made.Index(1).Index(2).Int());
        Assert.AreEqual(0L, made.Index(0).Index(2).Int(), "each element has its own storage");
    }

    [TestMethod]
    public void MakeSliceOfANamedArrayElementIsUnchanged()
    {
        reflect.Value made = reflect.MakeSlice(reflect.SliceOf(reflect.TypeFor<GenQuad>()), 1, 1);

        Assert.AreEqual((nint)4, made.Index(0).Len(), "quad sizes its own backing");
    }
}
