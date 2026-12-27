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

    private static MethodInfo NewCallback()
    {
        // The windows flavour of the library alone declares it.
        MethodInfo? newCallback = typeof(syscall_package).GetMethod("NewCallback", BindingFlags.Public | BindingFlags.Static);

        if (!OperatingSystem.IsWindows() || newCallback is null)
        {
            Assert.Inconclusive("syscall.NewCallback is windows only");
            throw new InvalidOperationException();
        }

        return newCallback;
    }

    private static string Refusal(Delegate callback)
    {
        MethodInfo newCallback = NewCallback();

        PanicException refused = Assert.ThrowsException<PanicException>(() =>
            newCallback.Invoke(null, BindingFlags.DoNotWrapExceptions, null, [callback], null));

        return refused.Message;
    }

    // A func that no call site shows go2cs-gen, as in a package built with an older one: the reflective path.
    [TestMethod]
    public unsafe void APointerParameterIsMadeWithoutARegistration()
    {
        Func<ж<ulong>, ж<ulong>, ж<ulong>> second = (first, none) => none == nil && first.Value == 7 ? first : none;
        nuint code = ((uintptr)NewCallback().Invoke(null, [second])!).Value;
        ulong* memory = (ulong*)System.Runtime.InteropServices.NativeMemory.Alloc(8);

        try
        {
            *memory = 7;
            Assert.AreEqual((nuint)memory, ((delegate* unmanaged<nuint, nuint, nuint>)code)((nuint)memory, 0));
            *memory = 8;
            Assert.AreEqual((nuint)0, ((delegate* unmanaged<nuint, nuint, nuint>)code)((nuint)memory, 0));
        }
        finally
        {
            System.Runtime.InteropServices.NativeMemory.Free(memory);
        }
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
