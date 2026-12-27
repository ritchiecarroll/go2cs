// CallbackPointerRefusalTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// syscall.NewCallback makes the Go pointer of a *T or unsafe.Pointer parameter from the word that Windows passes (issue J416;
// row WindowsNewCallback). It cannot make a pointer to an array, whose length the type does not carry, nor a value of another
// type that holds a .NET reference, and refuses each by name where NewCallback is called. It once handed the callback the
// word as if it were the reference.
[TestClass]
public class CallbackPointerRefusalTests
{
    public struct Around
    {
        public ж<uint> P;
    }

    private static string Refusal(Delegate callback)
    {
        // The windows flavour of the library alone declares it.
        MethodInfo? newCallback = typeof(syscall_package).GetMethod("NewCallback", BindingFlags.Public | BindingFlags.Static);

        if (!OperatingSystem.IsWindows() || newCallback is null)
        {
            Assert.Inconclusive("syscall.NewCallback is windows only");
            return "";
        }

        PanicException refused = Assert.ThrowsException<PanicException>(() =>
            newCallback.Invoke(null, BindingFlags.DoNotWrapExceptions, null, [callback], null));

        return refused.Message;
    }

    [TestMethod]
    public void APointerToAnArrayIsRefusedByName() =>
        StringAssert.Contains(Refusal((ж<array<byte>> _) => (uintptr)0), "go2cs cannot pass a parameter of type go.ж`1[go.array`1[System.Byte]]");

    [TestMethod]
    public void AStructAroundAPointerIsRefusedByName() =>
        StringAssert.Contains(Refusal((uintptr _, Around _) => (uintptr)0), "declare the parameter as uintptr, and convert it with unsafe.Pointer");

    [TestMethod]
    public void AResultThatHoldsAReferenceIsRefusedByName() =>
        StringAssert.Contains(Refusal((uintptr _) => default(Around)), "go2cs cannot pass a result of type");
}
