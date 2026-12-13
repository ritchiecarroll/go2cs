// FuncResultDimsPinTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

// R-FUNCRESULT-DIMS pins (COORD ruling 2026-12-09T08:46Z: no cut before .5, every disclosed shape pinned). C# spells
// every Go [N]T as the one array<T>, so a func type's array result carries its length only beside the type. A func
// VALUE carries it (a declaration's /*[N]*/ record, a lambda's [return: GoSigDims]); a func TYPE reached without a
// value (a type argument, a nil func, a struct field, a container element, a nested result, a MakeFunc result built
// with Zero) does not, and reflect refuses the length by name. The same holds for an unnamed func type's PARAMETERS.
// KnownIssues names these shapes ("Reflection refuses the length of a func type's array result without a func
// value"), one arm per shape; these arms turn red when a cure lands, and the entry retires with them. The cure
// ([return: GoSigDims] on the delegate declaration, read through Invoke.ReturnParameter) is queued after .5 with the
// array<T, N> work.
[TestClass]
public class FuncResultDimsPinTests
{
    // The converter's emission of `type FR func() [3]int`: the delegate declaration carries no result dims.
    public delegate array<nint> FR();

    // The converter's emission of a struct holding the func type in a field and in each container (lengths all 3).
    public struct Holder
    {
        public Func<array<nint>> F;
        public slice<Func<array<nint>>> FS;
        public map<@string, Func<array<nint>>> FM;
        public ж<Func<array<nint>>> FP;
    }

    private const string UnknownIntLength =
        "runtime error: the length of [?]int is not known (the length of [?]int is not carried for an unnamed array type argument)";

    private static void AssertRefusesByName(Func<nint> read, string what)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(() => read(), $"{what} answered instead of refusing");
        Assert.AreEqual(UnknownIntLength, panic.Message, what);
    }

    private static Func<array<nint>> StampedValue() =>
        [return: GoSigDims("func()([3])")] array<nint> () => new nint[] { 1, 2, 3 }.array(3);

    // The refusal pins, one per disclosed no-value route: each must refuse by name, never answer a plausible 0.
    [TestMethod]
    public void ADefinedFuncTypeArgumentRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<FR>().Out(0).Len(), "TypeFor[FR]().Out(0).Len()");
    }

    [TestMethod]
    public void AnUnnamedFuncTypeArgumentRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Func<array<nint>>>().Out(0).Len(), "TypeFor[func() [3]int]().Out(0).Len()");
    }

    [TestMethod]
    public void ANilFuncValueRefusesItsResultLengthByName()
    {
        Func<array<nint>>? g = default;

        AssertRefusesByName(() => reflect.TypeOf(g.OrTypedNilFunc()).Out(0).Len(), "TypeOf(nil func() [3]int).Out(0).Len()");
    }

    [TestMethod]
    public void AFuncTypedStructFieldRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Holder>().Field(0).Type.Out(0).Len(), "TypeFor[Holder]().Field(0).Type.Out(0).Len()");
    }

    [TestMethod]
    public void ASliceElementFuncTypeRefusesItsResultLengthByName()
    {
        slice<Func<array<nint>>> s = default;

        AssertRefusesByName(() => reflect.TypeOf(s).Elem().Out(0).Len(), "TypeOf(nil []func() [3]int).Elem().Out(0).Len()");
    }

    [TestMethod]
    public void AMapElementFuncTypeRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Holder>().Field(2).Type.Elem().Out(0).Len(), "TypeFor[Holder]().Field(2).Type.Elem().Out(0).Len()");
    }

    [TestMethod]
    public void APointerElementFuncTypeRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Holder>().Field(3).Type.Elem().Out(0).Len(), "TypeFor[Holder]().Field(3).Type.Elem().Out(0).Len()");
    }

    [TestMethod]
    public void ANestedFuncResultRefusesItsResultLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Func<Func<array<nint>>>>().Out(0).Out(0).Len(), "TypeFor[func() func() [3]int]().Out(0).Out(0).Len()");
    }

    [TestMethod]
    public void AMakeFuncResultBuiltWithZeroRefusesItsLengthByName()
    {
        reflect.Type t = reflect.TypeFor<FR>();
        reflect.Value mf = reflect.MakeFunc(t, (slice<reflect.Value> _) => new slice<reflect.Value>(new[] { reflect.Zero(t.Out(0)) }));

        AssertRefusesByName(() => mf.Interface()._ᶠ<FR>()().Length, "MakeFunc(TypeFor[FR](), fn returning Zero(t.Out(0)))() result length");
    }

    // The same root on the parameter side: an unnamed func type with no value loses its parameter's length too.
    [TestMethod]
    public void AnUnnamedFuncTypesArrayParameterWithNoValueRefusesItsLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<Action<array<nint>>>().In(0).Len(), "TypeFor[func([3]int)]().In(0).Len()");
    }

    // The control: the value route carries the result's length, through a lambda's return stamp as the converter writes it.
    [TestMethod]
    public void AFuncValueCarriesItsArrayResultsLength()
    {
        Assert.AreEqual((nint)3, reflect.TypeOf(StampedValue()).Out(0).Len(), "TypeOf(f).Out(0).Len()");
    }

    // The spelling pins, the one SILENT shape: the name of an unnamed func type prints its array result with no length,
    // from the type (a type argument, a struct field) where Go prints func() [3]int; from a value it now prints Go's. P2-DIMS-FOLLOWON 3b (20d027bbff) renames a
    // length-less array [?]T, so at its tip these arms read "func() [?]int" (measured): whichever of the two lands
    // second updates these expected texts. 3b landed second, with E2's restack onto T33: they read [?] now.
    [TestMethod]
    public void AnUnnamedFuncTypeArgumentsNamePrintsItsArrayResultWithoutALength()
    {
        Assert.AreEqual("func() [?]int", (string)reflect.TypeFor<Func<array<nint>>>().String(), "TypeFor[func() [3]int]().String()");
    }

    // A func VALUE's name carries its result length since i9 FUNC-SIG-STRING (rtype.String passes the carried
    // func cargo to the speller): these two arms turned red at the T33 union, as designed, and now guard Go's spelling.
    [TestMethod]
    public void AFuncValuesTypeNamePrintsItsArrayResultWithItsLength()
    {
        Assert.AreEqual("func() [3]int", (string)reflect.TypeOf(StampedValue()).String(), "TypeOf(f).String()");
    }

    [TestMethod]
    public void AFuncValuesPercentTPrintsItsArrayResultWithItsLength()
    {
        Assert.AreEqual("func() [3]int", (string)go.fmt_package.Sprintf("%T", StampedValue()), "%T of a func value");
    }

    [TestMethod]
    public void AFuncTypedStructFieldsNamePrintsItsArrayResultWithoutALength()
    {
        Assert.AreEqual("func() [?]int", (string)reflect.TypeFor<Holder>().Field(0).Type.String(), "TypeFor[Holder]().Field(0).Type.String()");
    }
}
