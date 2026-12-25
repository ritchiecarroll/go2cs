// DeepPanicTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Threading;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

// A panic that leaves a recursion passes a deferring function at each level, as go/parser's bailout does from its nesting limit,
// and keeps the frames it has passed for a recovery handler (PanicException.ExtendSite). What that costs must grow with the
// depth and not with its square: a copy of the whole list at each level made Go's TestParseDepthLimit, a hundred thousand
// levels, run for an hour where it takes seconds.
[TestClass]
public class DeepPanicTests
{
    private static void Nothing() { }

    // func level(n int) { defer nothing(); if n == 0 { panic("bottom") }; level(n - 1) }, as the converter writes it.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Level(int n)
    {
        GoFrame ᒐ = default; try {
            defer(Nothing, ref ᒐ);

            if (n == 0)
                throw panic("bottom");

            Level(n - 1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); }
    }

    // What one panic from the given depth, recovered above the recursion, allocates on its thread.
    private static long AllocatedByAPanicFrom(int depth)
    {
        long bytes = 0;
        object? recovered = null;

        Thread thread = new(() =>
        {
            long before = GC.GetAllocatedBytesForCurrentThread();
            Top(depth, ref recovered);
            bytes = GC.GetAllocatedBytesForCurrentThread() - before;
        }, 256 * 1024 * 1024);

        thread.Start();
        thread.Join();

        Assert.AreEqual("bottom", $"{recovered}");
        return bytes;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Top(int depth, ref object? recovered)
    {
        object? seen = null;
        Recovering(depth, () => seen = recover());
        recovered = seen;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Recovering(int depth, Action handler)
    {
        GoFrame ᒐ = default; try {
            defer(handler, ref ᒐ);
            Level(depth);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); }
    }

    [TestMethod]
    public void WhatADeepPanicAllocatesGrowsWithItsDepthAndNotWithTheSquare()
    {
        AllocatedByAPanicFrom(100);

        long small = AllocatedByAPanicFrom(1_000), large = AllocatedByAPanicFrom(8_000);

        // Eight times the depth: about eight times as much. With the square it was over fifty times.
        Assert.IsTrue(large < 14 * small, $"a panic from 1,000 levels allocates {small:N0} bytes and one from 8,000 levels {large:N0}, {(double)large / small:N1} times as much");
    }
}
