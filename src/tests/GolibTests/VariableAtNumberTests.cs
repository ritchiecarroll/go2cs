// VariableAtNumberTests.cs - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Go's <c>*(*T)(unsafe.Pointer(n))</c>, n a uintptr, is <c>unsafe.Pointer.At&lt;T&gt;(n)</c>: a ref to the variable at that
/// address. Over C memory it makes no object, and everywhere it is the variable that the conversions written out name, or
/// their panic.
/// </summary>
[TestClass]
public class VariableAtNumberTests
{
    private const int Runs = 1000;

    private struct Plain
    {
        public byte Flags;
        public int Count;
        public double Size;
    }

    private struct Named
    {
        public @string Name;
        public int Count;
    }

    private static ref T Written<T>(uintptr number) => ref @unsafe.Pointer.To<T>((@unsafe.Pointer)number).Value;

    private static unsafe uintptr CMemory(nuint bytes) => (uintptr)(nuint)NativeMemory.AllocZeroed(bytes);

    private static unsafe void Free(uintptr memory) => NativeMemory.Free((void*)memory.Value);

    [TestMethod]
    public void OverCMemoryItIsTheVariableThere()
    {
        uintptr memory = CMemory(64);

        try
        {
            @unsafe.Pointer.At<int>(memory) = 7;
            @unsafe.Pointer.At<int>(memory)++;
            Assert.AreEqual(8, Written<int>(memory));

            @unsafe.Pointer.At<Plain>(memory + 16).Count = 3;
            @unsafe.Pointer.At<Plain>(memory + 16).Size = 1.5;
            Assert.AreEqual(3, Written<Plain>(memory + 16).Count);
            Assert.AreEqual(1.5, Written<double>(memory + 24));

            Written<int>(memory + 20) = 9;
            Assert.AreEqual(9, @unsafe.Pointer.At<Plain>(memory + 16).Count);
            Assert.IsTrue(Unsafe.AreSame(ref @unsafe.Pointer.At<Plain>(memory), ref Written<Plain>(memory)));
        }
        finally
        {
            Free(memory);
        }
    }

    [TestMethod]
    public void OverCMemoryItMakesNoObject()
    {
        uintptr memory = CMemory(64);

        try
        {
            // An earlier test of this process can have registered an address on each side of this block. Then At asks the table, as it may.
            if (!ManagedPointerTokens.IsNeverRegistered((nuint)memory.Value))
                Assert.Inconclusive("the block lies between two addresses that this process registered");

            Assert.AreEqual(Runs + 64, Sum(memory, Runs + 64));
            @unsafe.Pointer.At<Plain>(memory).Count = 0;

            long before = GC.GetAllocatedBytesForCurrentThread();
            int sum = Sum(memory, Runs);
            long bytes = GC.GetAllocatedBytesForCurrentThread() - before;

            Assert.AreEqual(Runs, sum);
            Assert.AreEqual(0L, bytes, $"{Runs} stores and reads of C memory allocated {bytes} bytes");
        }
        finally
        {
            Free(memory);
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        static int Sum(uintptr memory, int runs)
        {
            for (int i = 0; i < runs; i++)
                @unsafe.Pointer.At<Plain>(memory).Count += 1;

            return @unsafe.Pointer.At<Plain>(memory).Count;
        }
    }

    [TestMethod]
    public void OverAGoVariableItIsTheVariable()
    {
        slice<int> values = new int[] { 1, 2, 3, 4 };
        uintptr number = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(values, 1));

        @unsafe.Pointer.At<int>(number) = 20;
        @unsafe.Pointer.At<int>(number + 8) += 40;

        Assert.AreEqual(20, values[1]);
        Assert.AreEqual(44, values[3]);

        // A struct that holds a reference has no address, and its number leads back to it.
        ж<Named> named = Ꮡ(new Named { Name = "a", Count = 1 });
        uintptr token = (uintptr)@unsafe.Pointer.FromPinnedBox(named);

        @unsafe.Pointer.At<Named>(token).Count = 5;
        Assert.AreEqual(5, named.Value.Count);
        Assert.AreEqual((@string)"a", @unsafe.Pointer.At<Named>(token).Name);
    }

    [TestMethod]
    public void WhereTheConversionsPanicItPanicsAlike()
    {
        ж<Named> named = Ꮡ(new Named { Name = "a", Count = 1 });
        uintptr token = (uintptr)@unsafe.Pointer.FromPinnedBox(named);
        uintptr memory = CMemory(64);

        try
        {
            AssertSamePanic<int>(0);
            AssertSamePanic<Plain>(0);
            AssertSamePanic<Named>(0);
            AssertSamePanic<Plain>(token);
            AssertSamePanic<Named>(memory);
            AssertSamePanic<@string>(memory);
            AssertSamePanic<slice<int>>(memory);
        }
        finally
        {
            Free(memory);
        }

        GC.KeepAlive(named);
    }

    private static void AssertSamePanic<T>(uintptr number)
    {
        string written = Answer(() => { T _ = Written<T>(number); });

        Assert.AreNotEqual("", written, $"{typeof(T)} at {number} was to panic");
        Assert.AreEqual(written, Answer(() => { T _ = @unsafe.Pointer.At<T>(number); }));
    }

    private static string Answer(Action read)
    {
        try
        {
            read();
            return "";
        }
        catch (Exception e)
        {
            return $"{e.GetType().Name}: {e.Message}";
        }
    }
}
