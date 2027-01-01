// ArraySliceFrameTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics;
using System.Reflection;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// What a function that slices an array takes from the stack. The JIT inlined the way of an array over raw memory beside
/// the ordinary one, and 256 bytes a call, where the release before took 112, overflowed the stack that Go's
/// TestBigStackCallbackSyscall leaves (Windows, and only where gcc is). A recursion here says how far apart two of its calls
/// lie, so the number is seen where nothing overflows. The arms read 144 to 176 bytes on windows/amd64 and
/// 112 to 128 on linux/amd64.
/// </summary>
[TestClass]
public class ArraySliceFrameTests
{
    private const int Depth = 64;
    private const int MostBytes = 208;

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Use<T>(slice<T> _) { }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static unsafe nuint Whole(int depth)
    {
        int here;
        array<byte> buf = new(256);
        Use(buf[..]);
        return depth == 0 ? (nuint)(&here) : Whole(depth - 1);
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static unsafe nuint Part(int depth, nint low, nint high)
    {
        int here;
        array<nint> buf = new(16);
        Use(buf.slice(low, high));
        return depth == 0 ? (nuint)(&here) : Part(depth - 1, low, high);
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static unsafe nuint Strings(int depth)
    {
        int here;
        array<@string> buf = new(4);
        Use(buf[1..3]);
        return depth == 0 ? (nuint)(&here) : Strings(depth - 1);
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static unsafe nuint Compared(int depth, array<byte> a, array<byte> b)
    {
        int here;

        if (a != b)
            return 0;

        return depth == 0 ? (nuint)(&here) : Compared(depth - 1, a, b);
    }

    [TestMethod]
    public void AFunctionThatSlicesAnArrayHasASmallFrame()
    {
        foreach (Assembly assembly in new[] { typeof(ArraySliceFrameTests).Assembly, typeof(array<>).Assembly })
        {
            if (assembly.GetCustomAttribute<DebuggableAttribute>() is { IsJITOptimizerDisabled: true })
                Assert.Inconclusive($"{assembly.GetName().Name} is built without optimization: its frames say nothing");
        }

        array<byte> a = new(64), b = new(64);

        Check("buf[..]", Whole);
        Check("buf.slice(low, high)", depth => Part(depth, 2, 5));
        Check("buf[1..3] of strings", Strings);
        Check("a == b", depth => Compared(depth, a, b));
    }

    private static void Check(string what, Func<int, nuint> recurse)
    {
        recurse(0);
        nuint bytes = (recurse(0) - recurse(Depth)) / Depth;
        Console.WriteLine($"{what}: {bytes} bytes a call");
        Assert.IsTrue(bytes is > 0 and <= MostBytes, $"{what}: {bytes} bytes a call, and at most {MostBytes} are expected");
    }
}
