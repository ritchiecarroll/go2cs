// TrimmedAssertionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// What x.(T) answers where trimming took what golib reads of T: a panic that names the type, never false or true.
// Behavioral AssertKeptMembers is the published program in which nothing may be missing.
[TestClass]
public class TrimmedAssertionTests
{
    [GoInterfaceShell(typeof(ProbeShell<>), typeof(ProbeObjectShell), nameof(Launch))]
    public interface Launcher { nint Launch(); }

    public sealed class ProbeShell<T>;

    public sealed class ProbeObjectShell;

    public struct Plain { public nint N; }

    // A constraint proxy as trimming leaves it: the class is there and its constructor is not.
    public sealed class TrimmedProxy : IжAdapter
    {
        private TrimmedProxy() { }

        public object? Box => null;
    }

    [TestMethod]
    public void AnInterfaceThatLostAMethodPanicsByName()
    {
        TypeExtensions.MethodsWithheldForTest = typeof(Launcher);

        try
        {
            PanicException panic = Assert.ThrowsException<PanicException>(() => typeof(Plain).StructurallyImplements(typeof(Launcher)));
            StringAssert.Contains(panic.Message, "method Launch of interface");
            StringAssert.Contains(panic.Message, nameof(Launcher));
        }
        finally
        {
            TypeExtensions.MethodsWithheldForTest = null;
        }

        Assert.IsFalse(typeof(Plain).StructurallyImplements(typeof(Launcher)), "with its method there, the answer is the method set's");
    }

    [TestMethod]
    public void AProxyThatLostItsConstructorPanicsByName()
    {
        object pointer = builtin.Ꮡ(new Plain { N = 1 });

        PanicException panic = Assert.ThrowsException<PanicException>(() => pointer._<TrimmedProxy>(ᐧ));
        StringAssert.Contains(panic.Message, nameof(TrimmedProxy));
        StringAssert.Contains(panic.Message, "removed by trimming");

        object? none = null;
        (_, bool ok) = none!._<TrimmedProxy>(ᐧ);
        Assert.IsFalse(ok, "a nil interface is no T whatever was trimmed");
    }
}
