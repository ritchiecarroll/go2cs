// SharedPinTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// `uintptr(unsafe.Pointer(&amp;b[0]))` in a loop (issue 167): a new pointer to an element that a live, registered pointer holds
/// still shares that one's pin and registers nothing. The number has to answer while any of them lives, the array has to be
/// free once none does, and neither the table nor what it keeps beside an address may grow.
/// </summary>
[TestClass]
public class SharedPinTests
{
    private static PinnedBuffer? PinOf(object box) => ((IHeldPin)box).HeldPin;

    [TestMethod]
    public void ASecondPointerToTheElementSharesThePin()
    {
        slice<byte> b = new(64);
        ж<byte> first = Ꮡ(b, 8), second = Ꮡ(b, 8), other = Ꮡ(b, 9);
        uintptr number = (uintptr)first;

        Assert.AreEqual(number, (uintptr)second);
        Assert.AreEqual(number, (uintptr)second, "asked again");
        Assert.AreSame(PinOf(first), PinOf(second));

        Assert.AreEqual((nuint)number + 1, (nuint)(uintptr)other);
        Assert.AreNotSame(PinOf(first), PinOf(other), "another element has a pin of its own");
    }

    [TestMethod]
    public void TheNumberAnswersWhileAnyPointerThatSharesThePinLives()
    {
        slice<byte> b = new(64);
        b[3] = 7;
        (ж<byte> kept, uintptr number) = Shared(b);

        for (int i = 0; i < 3; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
            _ = new byte[1 << 16];
        }

        Assert.AreEqual(number, (uintptr)Ꮡ(b, 3), "the array has not moved");

        ж<byte> back = (ж<byte>)number;
        Assert.IsTrue(back == kept, "the number is the pointer, though the one that registered it is gone");
        back.Value = 9;
        Assert.AreEqual((byte)9, b[3]);
        GC.KeepAlive(kept);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static (ж<byte>, uintptr) Shared(slice<byte> b)
    {
        ж<byte> registered = Ꮡ(b, 3), later = Ꮡ(b, 3);
        uintptr number = (uintptr)registered;
        Assert.AreEqual(number, (uintptr)later);
        return (later, number);
    }

    [TestMethod]
    public void NoPinOutlivesItsArray()
    {
        WeakReference[] arrays = Loops(32);

        for (int i = 0; i < 5; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }

        int alive = 0;

        foreach (WeakReference array in arrays)
            alive += array.IsAlive ? 1 : 0;

        Assert.IsTrue(alive <= 1, $"{alive} of {arrays.Length} arrays are still held after every pointer to them is gone");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference[] Loops(int count)
    {
        WeakReference[] arrays = new WeakReference[count];

        for (int n = 0; n < count; n++)
        {
            byte[] array = new byte[4096];
            slice<byte> b = new(array);
            arrays[n] = new WeakReference(array);

            for (int i = 0; i < 1000; i++)
                _ = (uintptr)Ꮡ(b, 0);
        }

        return arrays;
    }

    [TestMethod]
    public void ALoopOverOneElementGrowsNothing()
    {
        slice<byte> b = new(4096);
        ж<byte> held = Ꮡ(b, 0);
        nuint address = (nuint)(uintptr)held;
        int before = ManagedPointerTokens.TableCount;

        for (int i = 0; i < 200_000; i++)
            _ = (uintptr)Ꮡ(b, 0);

        // Other tests register beside this one, in the hundreds.
        Assert.IsTrue(ManagedPointerTokens.TableCount - before < 50_000, "the table grew with the loop");
        Assert.AreEqual(1, RegistrantsAt(address), "what is kept beside the address grew with the loop");
        GC.KeepAlive(held);
    }

    private static int RegistrantsAt(nuint address)
    {
        HashSet<object> seen = new(ReferenceEqualityComparer.Instance);
        ManagedPointerTokens.ResolveWhere(address, box => { seen.Add(box); return null; });
        return seen.Count;
    }

    [TestMethod]
    public void WhatIsNotedOnOnePointersPinIsNotNotedOnAnothers()
    {
        slice<byte> b = new(16);
        ж<byte> first = Ꮡ(b, 0), second = Ꮡ(b, 0);
        uintptr number = (uintptr)first;
        Assert.AreEqual(number, (uintptr)second);

        ((IHeldStorage)first).NamedByNumber = true;
        Assert.IsTrue(((IHeldStorage)first).NamedByNumber);
        Assert.IsFalse(((IHeldStorage)second).NamedByNumber, "a pointer that shared the pin before");

        ж<byte> third = Ꮡ(b, 0);
        Assert.AreEqual(number, (uintptr)third);
        Assert.IsFalse(((IHeldStorage)third).NamedByNumber, "a pointer made after");
        Assert.AreEqual(number, (uintptr)first);
        Assert.IsTrue(((ж<byte>)number) == first);
    }

    [TestMethod]
    public void PointersFromManyThreadsShareAndLetGo()
    {
        slice<byte> b = new(64);
        nuint address = (nuint)(uintptr)Ꮡ(b, 0);
        ж<byte> anchor = Ꮡ(b, 0);
        Assert.AreEqual(address, (nuint)(uintptr)anchor);
        int wrong = 0;
        Thread[] threads = new Thread[8];

        for (int t = 0; t < threads.Length; t++)
        {
            threads[t] = new Thread(() =>
            {
                for (int i = 0; i < 20_000; i++)
                {
                    ж<byte> p = Ꮡ(b, i & 7);
                    nuint number = (nuint)(uintptr)p;

                    if (number != address + (nuint)(i & 7) || (ж<byte>)(uintptr)number != p)
                        Interlocked.Increment(ref wrong);

                    if (i % 5000 == 0)
                        GC.Collect(0);
                }
            });

            threads[t].Start();
        }

        foreach (Thread thread in threads)
            thread.Join();

        Assert.AreEqual(0, wrong);
        GC.KeepAlive(anchor);
    }
}
