// RunTimeStorageViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;
using GoTypeExtensions = go.golib.TypeExtensions;
using P = GolibTests.NamedUnsafePointerKindTests.kind_package.P;

namespace GolibTests;

/// <summary>
/// reflect.NewAt(t, unsafe.Pointer(&amp;x)) and reflect's Value.Convert between pointer types take a pair of pointee types
/// known only at run time. The JIT closes the cast's method over the pair. Native AOT has no code for a pair of value
/// types that no compiled conversion names, and the program ended with exit status 2, so there the destination's own
/// compiled view answers (GoTypeOps.IStorageViews). Every pair here is asked through both and must answer alike.
/// </summary>
[TestClass]
public unsafe class RunTimeStorageViewTests
{
    [GoType("num:nint")]
    public struct MyInt
    {
        public nint m_value;
    }

    [GoType]
    public struct Point
    {
        public nint X;
        public nint Y;
    }

    [GoType]
    public struct Vec
    {
        public nint A;
        public nint B;
    }

    [GoType]
    public struct Named
    {
        public @string Name;
        public nint N;
    }

    [GoType]
    public struct Label
    {
        public @string Text;
        public nint Count;
    }

    // The answers of both doors for box read as *TDst: the JIT's, then the one a Native AOT program takes.
    private static (ж<TDst>? Jit, ж<TDst>? Aot) Both<TDst>(object box, bool view)
    {
        return (Ask(), WithoutDynamicCode(Ask));

        ж<TDst>? Ask() => (view
            ? GoReflect.TryConvertPointer(box, typeof(ж<TDst>), out object? result)
            : GoReflect.TryConvertTypedPointer(box, typeof(ж<TDst>), out result)) ? (ж<TDst>)result! : null;
    }

    private static T WithoutDynamicCode<T>(Func<T> body)
    {
        GoTypeExtensions.DynamicCodeSupportedOverride = false;

        try
        {
            return body();
        }
        finally
        {
            GoTypeExtensions.DynamicCodeSupportedOverride = null;
        }
    }

    // One storage and one pointer: a store through one answer is read through the other and through the source.
    private static void AnswerAlike<T, TDst>(ж<T> box, TDst stored, Func<T, bool> arrived)
    {
        foreach (bool view in new[] { true, false })
        {
            T before = box.Value;
            (ж<TDst>? jit, ж<TDst>? aot) = Both<TDst>(box, view);

            Assert.IsNotNull(jit, $"{typeof(T).Name} as {typeof(TDst).Name}, view {view}: the premise, the JIT converts the pair");
            Assert.IsNotNull(aot, $"{typeof(T).Name} as {typeof(TDst).Name}, view {view}");
            Assert.IsTrue(jit == aot, "one Go pointer");
            Assert.AreEqual((nuint)(uintptr)jit, (nuint)(uintptr)aot, "one number");

            aot.Value = stored;
            Assert.IsTrue(arrived(box.Value), "the store landed in the source");
            Assert.AreEqual(stored, jit.Value);

            (ж<T>? jitBack, ж<T>? aotBack) = Both<T>(aot, view);

            // Go converts *int32 to *int64 only through unsafe.Pointer, which the view door is.
            bool converts = view || System.Runtime.CompilerServices.Unsafe.SizeOf<T>() == System.Runtime.CompilerServices.Unsafe.SizeOf<TDst>();
            Assert.AreEqual(converts, jitBack == box, "converted back, the pointer it came from");
            Assert.AreEqual(converts, aotBack == box);
            Assert.AreEqual(jitBack is null, aotBack is null);

            box.Value = before;
        }
    }

    [TestMethod]
    public void EveryPairOfOneStorageAnswersAsTheClosedCastDoes()
    {
        AnswerAlike(new StandardBox<nint>(5), new MyInt { m_value = 9 }, static n => n == 9);
        AnswerAlike(new StandardBox<MyInt>(new MyInt { m_value = 5 }), (nint)9, static n => n.m_value == 9);
        AnswerAlike(new StandardBox<double>(1.5), 7UL, static d => BitConverter.DoubleToUInt64Bits(d) == 7);
        AnswerAlike(new StandardBox<Point>(new Point { X = 1, Y = 2 }), new Vec { A = 3, B = 4 }, static p => p is { X: 3, Y: 4 });
        AnswerAlike(new StandardBox<Named>(new Named { Name = "a", N = 1 }), new Label { Text = "b", Count = 2 }, static n => n.Name == "b" && n.N == 2);

        ж<nint> one = Ꮡ((nint)1), two = Ꮡ((nint)2);
        AnswerAlike(new StandardBox<@unsafe.Pointer>(@unsafe.Pointer.FromBox(two)), new P(@unsafe.Pointer.FromBox(one)), p => p == @unsafe.Pointer.FromBox(one));
        AnswerAlike(new StandardBox<P>(default(P)), @unsafe.Pointer.FromBox(one), p => p.Value == @unsafe.Pointer.FromBox(one));
    }

    [TestMethod]
    public void AnElementAndASmallerTypeAnswerAsTheClosedCastDoes()
    {
        slice<nint> s = new([1, 2, 3]);
        AnswerAlike(Ꮡ(s, 1), new MyInt { m_value = 9 }, static n => n == 9);
        Assert.AreEqual(2, s[1]);

        // The low half of an int64, as on every little-endian target.
        AnswerAlike(new StandardBox<long>(0x1_0000_0002), 7, static n => (int)n == 7);
    }

    [TestMethod]
    public void NativeMemoryAnswersAsTheClosedCastDoes()
    {
        long* memory = (long*)System.Runtime.InteropServices.NativeMemory.AllocZeroed(16);

        try
        {
            ж<long> box = new NativeBox<long>((nuint)memory);
            (ж<ulong>? jit, ж<ulong>? aot) = Both<ulong>(box, view: true);

            Assert.IsTrue(jit is { IsNative: true } && aot is { IsNative: true } && jit == aot);
            aot.Value = 12;
            Assert.AreEqual(12, memory[0]);
        }
        finally
        {
            System.Runtime.InteropServices.NativeMemory.Free(memory);
        }
    }

    // No generated table and no accessor: only hand-written code declares such a struct.
    private struct HandWritten
    {
        public nint X;
    }

    [TestMethod]
    public void AFieldWithNoCompiledAccessorIsRefusedByName()
    {
        ж<HandWritten> box = new StandardBox<HandWritten>(new HandWritten { X = 3 });
        GoReflect.GoFieldInfo field = GoReflect.GoFields(typeof(HandWritten))[0];

        PanicException refused = WithoutDynamicCode(() => Assert.ThrowsException<PanicException>(() => GoReflect.FieldAliasBox(box, field)));
        StringAssert.Contains(refused.Message, "the field X of ");
        Assert.AreEqual(3, ((ж<nint>)GoReflect.FieldAliasBox(box, field)).Value);
    }

    [TestMethod]
    public void APairWithoutOneStorageIsRefusedByBoth()
    {
        foreach (bool view in new[] { true, false })
        {
            Assert.AreEqual((null, null), Both<long>(new StandardBox<int>(1), view), "past the end of an int32");
            Assert.AreEqual((null, null), Both<nint>(new StandardBox<Named>(default(Named)), view), "a string's first word is a reference here");
            Assert.AreEqual((null, null), Both<Named>(new StandardBox<Point>(default(Point)), view), "numbers read as a string");
        }
    }
}
