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
// value (TypeFor, a nil func, a struct field, a container element, a nested result) does not, and reflect refuses the
// length by name. The same holds for an unnamed func type's PARAMETERS. KnownIssues names these shapes ("A func type's
// array result reports length 0 through reflect"); these arms turn red when a cure lands, and the entry retires with
// them. The cure ([return: GoSigDims] on the delegate declaration, read through Invoke.ReturnParameter) is queued
// after .5 with the array<T, N> work.
[TestClass]
public class FuncResultDimsPinTests
{
    // The converter's emission of `type FR func() [3]int`: the delegate declaration carries no result dims.
    public delegate array<nint> FR();

    private const string UnknownIntLength =
        "runtime error: the length of [?]int is not known (the length of [?]int is not carried for an unnamed array type argument)";

    private static void AssertRefusesByName(Func<nint> read, string what)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(() => read(), $"{what} answered instead of refusing");
        Assert.AreEqual(UnknownIntLength, panic.Message, what);
    }

    // The refusal pin: a no-value route must refuse by name, never answer a plausible 0.
    [TestMethod]
    public void AFuncTypesArrayResultWithNoValueRefusesItsLengthByName()
    {
        AssertRefusesByName(() => reflect.TypeFor<FR>().Out(0).Len(), "TypeFor[FR]().Out(0).Len()");
        AssertRefusesByName(() => reflect.TypeFor<Func<array<nint>>>().Out(0).Len(), "TypeFor[func() [3]int]().Out(0).Len()");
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
        Func<array<nint>> f = [return: GoSigDims("func()([3])")] array<nint> () => new nint[] { 1, 2, 3 }.array(3);

        Assert.AreEqual((nint)3, reflect.TypeOf(f).Out(0).Len(), "TypeOf(f).Out(0).Len()");
    }

    // The spelling pin, the one SILENT shape: the name of an unnamed func type prints its array result with no length,
    // from a value as from the type, where Go prints func() [3]int. P2-DIMS-FOLLOWON 3b (20d027bbff) renames a
    // length-less array [?]T, so at its tip this arm reads "func() [?]int": whichever of the two lands second updates
    // this expected text.
    [TestMethod]
    public void AnUnnamedFuncTypesNamePrintsItsArrayResultWithoutALength()
    {
        Func<array<nint>> f = [return: GoSigDims("func()([3])")] array<nint> () => new nint[] { 1, 2, 3 }.array(3);

        Assert.AreEqual("func() []int", (string)reflect.TypeFor<Func<array<nint>>>().String(), "TypeFor[func() [3]int]().String()");
        Assert.AreEqual("func() []int", (string)reflect.TypeOf(f).String(), "TypeOf(f).String()");
        Assert.AreEqual("func() []int", (string)go.fmt_package.Sprintf("%T", f), "%T of a func value");
    }
}
