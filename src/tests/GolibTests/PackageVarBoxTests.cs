// PackageVarBoxTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

// `&http.DefaultServeMux`: a pointer to another package's variable that its own package keeps in a plain static field.
[TestClass]
public class PackageVarBoxTests
{
    private static ж<nint> s_pointer = null!;
    private static object? s_interface;
    private static nint s_number;

    [TestMethod]
    public void WritesReachTheVariable()
    {
        ж<nint> held = Ꮡ((nint)7);
        ж<ж<nint>> p = Ꮡ(static () => ref s_pointer, "test/pkg.Writes");

        s_pointer = null!;
        Assert.IsTrue(p.ValueSlot is null, "a nil pointer variable reads nil through its address");
        Assert.IsTrue(p != nil, "the variable has an address while it holds nil");

        p.ValueSlot = held;
        Assert.AreSame(held, s_pointer);

        s_pointer = Ꮡ((nint)8);
        Assert.AreEqual(8, p.Value.Value, "the pointer reads what the package stored later");
    }

    [TestMethod]
    public void OneVariableIsOnePointer()
    {
        ж<object?> p = Ꮡ(static () => ref s_interface, "test/pkg.One");
        ж<object?> q = Ꮡ(static () => ref s_interface, "test/pkg.One");
        ж<object?> other = Ꮡ(static () => ref s_interface, "test/pkg.Other");

        Assert.IsTrue(p == q);
        Assert.AreEqual(p.GetHashCode(), q.GetHashCode());
        Assert.AreEqual(p.PointerOrderToken, q.PointerOrderToken);
        Assert.IsFalse(p == other);
        Assert.IsFalse(p == Ꮡ(s_interface), "a heap box is another variable");
        Assert.IsTrue(PackageLevelStorage.Holds(p));
    }

    [TestMethod]
    public void ANumberAndAnUnsafePointerRoundTrip()
    {
        ж<nint> p = Ꮡ(static () => ref s_number, "test/pkg.Number");

        p.Value = 3;
        Assert.AreEqual(3, s_number);

        nuint token = (nuint)(uintptr)p;
        Assert.AreNotEqual((nuint)0, token);
        Assert.AreEqual(token, (nuint)(uintptr)Ꮡ(static () => ref s_number, "test/pkg.Number"));
        Assert.IsTrue(p == (ж<nint>)(uintptr)p, "the number converts back to the pointer");
    }
}
