// GoFuncConversionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

#nullable enable

using System;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go's conversion between a type parameter constrained to a func type and that func type, <see cref="GoFuncConversion"/>.
/// </summary>
[TestClass]
public class GoFuncConversionTests
{
    private delegate nint Step(nint value);

    private sealed class Pair(Func<nint, nint> plain) : GoFuncPair
    {
        public override Delegate Plain => plain;
        public override Delegate Twin => plain;
        public nint Invoke(nint value) => plain(value);
    }

    private static nint Twice(nint value) => value * 2;

    private static F Same<F>(Func<nint, nint> f) where F : Delegate => GoFuncConversion.As<F>(f)!;

    [TestMethod]
    public void AValueOfTheTargetTypeIsItself()
    {
        Func<nint, nint> f = v => v + 1;
        Assert.AreSame(f, Same<Func<nint, nint>>(f));
    }

    // Two packages each lift the unnamed struct of one Go signature: a delegate over one is none over the other.
    [TestMethod]
    public void TwoLiftsOfOneSignatureAreRefusedInAPanic()
    {
        Func<(nint, nint), nint> f = v => v.Item1;

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => GoFuncConversion.As<Step>(f)).Message, "two packages each have a C# type");
    }

    [TestMethod]
    public void NilStaysNil()
    {
        Assert.IsNull(GoFuncConversion.As<Step>(null));
        Assert.IsNull(Same<Step>(null!));
    }

    [TestMethod]
    public void AnotherDelegateTypeKeepsTheMethodAndTheTarget()
    {
        nint add = 5;
        Func<nint, nint> closure = v => v + add;
        Step step = Same<Step>(closure);

        Assert.AreEqual(7, step(2));
        Assert.AreEqual(closure.Method, step.Method);
        Assert.AreSame(closure.Target, step.Target);

        Step group = Same<Step>(Twice);
        Assert.AreEqual(6, group(3));
        Assert.AreEqual(4, GoFuncConversion.As<Func<nint, nint>>(group)!(2));
    }

    [TestMethod]
    public void APairStaysAPair()
    {
        Func<nint, nint> plain = Twice;
        Pair pair = new(plain);
        Step step = Same<Step>(pair.Invoke);

        Assert.AreEqual(8, step(4));
        Assert.AreSame(pair, step.Target);
        Assert.AreSame(plain, GoFuncPair.Underlying(step));
    }
}
