// SizedAssertionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

#nullable enable

using System;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// An assertion that states array lengths: <c>x._&lt;array&lt;nint&gt;&gt;(4)</c>. The AssertExactType behavioral row holds the
/// answers Go gives. These tests hold what that row cannot: the values that show no length and so agree with any, the
/// interface adapters, and each overload's binding.
/// </summary>
[TestClass]
public class SizedAssertionTests
{
    private static object Three() => new array<nint>(new nint[] { 1, 2, 3 });

    [TestMethod]
    public void EveryFormAnswersByLength()
    {
        object three = Three();

        Assert.AreEqual((nint)3, three._<array<nint>>(3).Length);
        Assert.IsTrue(three._<array<nint>>(ᐧ, 3).Item2);
        Assert.IsTrue(three._<array<nint>>(out _, 3));
        Assert.IsFalse(three._<array<nint>>(ᐧ, 4).Item2);
        Assert.IsFalse(three._<array<nint>>(out _, 4));

        PanicException failure = Assert.ThrowsException<PanicException>(() => { _ = three._<array<nint>>(4); });
        StringAssert.Contains(failure.Message, "[4]int");
    }

    [TestMethod]
    public void AFailureLeavesTheZeroOfTheAssertedLength()
    {
        Assert.AreEqual((nint)4, Three()._<array<nint>>(ᐧ, 4).Item1.Length);

        Three()._<array<array<nint>>>(out array<array<nint>> grid, 2, 5);
        Assert.AreEqual((nint)2, grid.Length);
        Assert.AreEqual((nint)5, grid[1].Length);

        ((object?)null)!._<array<bool>>(out array<bool> none, 2);
        Assert.AreEqual((nint)2, none.Length);
    }

    // `v.(T)` passes its companion's lengths, and none for a type argument that is no array.
    [TestMethod]
    public void NoLengthsIsThePlainAssertion()
    {
        nint[] dims = [];

        Assert.AreEqual((nint)5, ((object)(nint)5)._<nint>(dims));
        Assert.IsFalse(((object)(nint)5)._<@string>(ᐧ, dims).Item2);
        Assert.IsTrue(new funcAssertError()._<error>(ᐧ, dims).Item2);
        Assert.IsTrue(Three()._<array<nint>>(ᐧ, new nint[] { 3 }).Item2);
        Assert.IsFalse(Three()._<array<nint>>(ᐧ, new nint[] { 2 }).Item2);
    }

    // `v.(T)` in a generic function that also takes an unnamed array: T is a defined type with an array inside, and its
    // companion states no lengths. The failure is a runtime error that names the type.
    [TestMethod]
    public void AFailureWithoutLengthsNamesADefinedTypeThatHoldsAnArray()
    {
        nint[] none = [];
        object five = (nint)5;

        foreach (Action assertion in new Action[]
                 {
                     () => five._<sizedAssertRows>(none),
                     () => five._<object, sizedAssertRows>(none),
                     () => five._<sizedAssertRows>(none, none),
                     () => five._<object, sizedAssertRows>(none, none)
                 })
        {
            PanicException failure = Assert.ThrowsException<PanicException>(assertion);
            StringAssert.Contains(failure.Message, "interface conversion: interface {} is int, not ");
            StringAssert.Contains(failure.Message, "sizedAssertRows");
        }
    }

    [TestMethod]
    public void AnInterfaceAdapterIsUnwrapped()
    {
        object wrapped = new funcAssertInterfaceAdapter(Three());

        Assert.IsTrue(wrapped._<array<nint>>(ᐧ, 3).Item2);
        Assert.IsFalse(wrapped._<array<nint>>(ᐧ, 4).Item2);
    }

    // Refusing one of these would fail an assertion Go accepts, so an unknown length agrees. KnownIssues.md states the limit.
    [TestMethod]
    public void AValueThatShowsNoLengthAgrees()
    {
        object empty = new array<nint>[] { }.slice();
        Assert.IsTrue(empty._<slice<array<nint>>>(ᐧ, 2).Item2);
        Assert.IsTrue(empty._<slice<array<nint>>>(ᐧ, 3).Item2);

        object recorded = GoReflect.WithElemDims(new array<nint>[] { }.slice(), 3);
        Assert.IsFalse(recorded._<slice<array<nint>>>(ᐧ, 2).Item2);
        Assert.IsTrue(recorded._<slice<array<nint>>>(ᐧ, 3).Item2);
    }

    // What a receive from a closed `chan [3]int` boxes: an array nobody gave a length. It takes the asserted one.
    [TestMethod]
    public void AnArrayNoSiteSizedAgreesAndTakesTheAssertedLength()
    {
        object unsized = default(array<nint>);
        (array<nint> value, bool ok) = unsized._<array<nint>>(ᐧ, 3);
        Assert.IsTrue(ok);
        Assert.AreEqual((nint)3, value.Length);
        Assert.AreEqual((nint)3, unsized._<array<nint>>(3).Length);

        object copied = default(array<nint>).Clone();
        Assert.AreEqual((nint)3, copied._<array<nint>>(3).Length);

        object holding = new array<nint>[] { default, default }.slice();
        Assert.IsTrue(holding._<slice<array<nint>>>(ᐧ, 3).Item2);

        // A real [0]int in a slice, or one recorded for an empty slice, is not a [3]int
        object zeros = new array<nint>[] { new(0) }.slice();
        Assert.IsFalse(zeros._<slice<array<nint>>>(ᐧ, 3).Item2);
        object none = GoReflect.WithElemDims(new slice<array<nint>>(0), 0);
        Assert.IsFalse(none._<slice<array<nint>>>(ᐧ, 3).Item2);

        object zeroLength = new array<nint>(0);
        Assert.IsFalse(zeroLength._<array<nint>>(ᐧ, 3).Item2);
    }

    [TestMethod]
    public void AMapStatesItsKeyLengthsApart()
    {
        object map = GoReflect.WithMapKeyDims(new map<array<nint>, bool>(), 2);

        Assert.IsTrue(map._<map<array<nint>, bool>>(ᐧ, keyDims: [2]).Item2);
        Assert.IsFalse(map._<map<array<nint>, bool>>(ᐧ, keyDims: [3]).Item2);
        Assert.IsTrue(map._<map<array<nint>, bool>>(out _, keyDims: [2]));
        Assert.IsFalse(map._<map<array<nint>, bool>>(out _, keyDims: [3]));
    }

    // .NET takes a Func<error> for a Func<object>, and an Action<object> for an Action<error>, by variance. Two Go func
    // types are the same type or not.
    [TestMethod]
    public void ADelegateOfARelatedSignatureIsAnotherFuncType()
    {
        object result = new Func<error>(() => new funcAssertError());
        object parameter = new Action<object>(_ => { });

        Assert.IsTrue(result is Func<object>, "the control: .NET's own answer");
        Assert.IsTrue(parameter is Action<error>, "the control: .NET's own answer");

        Assert.IsFalse(result._ᶠ<Func<object>>(ᐧ).Item2);
        Assert.IsTrue(result._ᶠ<Func<error>>(ᐧ).Item2);
        Assert.IsFalse(result._<Func<object>>(ᐧ).Item2);
        Assert.IsTrue(result._<Func<error>>(ᐧ).Item2);

        Assert.IsFalse(parameter._ᶠ<Action<error>>(ᐧ).Item2);
        Assert.IsTrue(parameter._ᶠ<Action<object>>(ᐧ).Item2);
        Assert.IsFalse(parameter._<Action<error>>(ᐧ).Item2);
        Assert.IsTrue(parameter._<Action<object>>(ᐧ).Item2);
    }
}

// `type sizedAssertRows [][3]int` as the converter writes it: the length is stamped on the type.
[GoType("[]array<nint>"), GoArrayDims(3)]
internal partial struct sizedAssertRows;
