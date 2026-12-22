// NamedUnsafePointerKindTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>type P unsafe.Pointer</c> is a generated struct over the pointer, and its Go kind is UnsafePointer. These hold the
/// golib paths that read the kind and that no Go program shows by its output: the reference floor, a system call's nil
/// check, and the panic text. The row NamedUnsafePointerReflect holds what reflect and fmt say.
/// </summary>
[TestClass]
public unsafe class NamedUnsafePointerKindTests
{
    // go2cs-gen's shape for `type P unsafe.Pointer`.
    [GoType("global::go.unsafe_package.Pointer")]
    public readonly struct P(@unsafe.Pointer value)
    {
        private readonly @unsafe.Pointer m_value = value;

        public @unsafe.Pointer Value => m_value;

        public static bool operator ==(P value, NilType _) => value.m_value == nil;

        public static bool operator !=(P value, NilType nilValue) => !(value == nilValue);

        public override bool Equals(object? obj) => obj is P other && other.m_value == m_value;

        public override int GetHashCode() => m_value is null ? 0 : m_value.GetHashCode();
    }

    // The same storage under a struct type: `type S struct{ U unsafe.Pointer }`.
    [GoType]
    public struct S
    {
        public @unsafe.Pointer U;
    }

    // A reference-bearing struct with a P field, as a system call's argument.
    public struct WithP
    {
        public uint N;
        public P Word;
        public array<byte> Name;

        public WithP() => Name = new array<byte>(4);
    }

    [TestMethod]
    public void ItsKindIsUnsafePointerAndAStructOverOneIsAStruct()
    {
        Assert.AreEqual(GoReflect.UnsafePointer, GoReflect.KindOf(typeof(P)));
        Assert.AreEqual(GoReflect.UnsafePointer, GoReflect.KindOf(typeof(@unsafe.Pointer)));
        Assert.AreEqual(GoReflect.Struct, GoReflect.KindOf(typeof(S)));
        Assert.IsInstanceOfType(GoReflect.ZeroValueOf(typeof(P)), typeof(P), "a slot of P holds a P, nil or not");
    }

    [TestMethod]
    public void AReadOfOneOutOfNativeMemoryIsRefusedByName()
    {
        // The word is 0, so that a missing floor reads null and not a made-up reference.
        nuint memory = (nuint)NativeMemory.AllocZeroed(64);

        try
        {
            PanicException panic = Assert.ThrowsException<PanicException>(() => { P read = new NativeBox<P>(memory).Value; GC.KeepAlive(read.Value); });

            StringAssert.Contains(panic.Message, "a managed reference where Go stores words");
        }
        finally
        {
            NativeMemory.Free((void*)memory);
        }
    }

    [TestMethod]
    public void ItsPanicTextIsTheTypeAndTheWord()
    {
        string name = GoReflect.GoTypeName(typeof(P));

        Assert.AreEqual($"({name}) 0x0", PanicException.PanicText(new P(nil)));
        Assert.AreEqual($"({name}) 0x0", PanicException.PanicText(default(P)));

        string text = PanicException.PanicText(new P(@unsafe.Pointer.FromBox(Ꮡ(1))));

        StringAssert.StartsWith(text, $"({name}) 0x");
        Assert.AreNotEqual($"({name}) 0x0", text);
    }

    private static nuint s_received;

    // Reads WithP's word at its Go offset (8) and answers it, so 0 says the nil P crossed as 0.
    [UnmanagedCallersOnly(CallConvs = [typeof(CallConvCdecl)])]
    private static nuint FakeRead(nuint record)
    {
        s_received = record;

        return ManagedPointerTokens.IsTaggedToken(record) ? 1 : Unsafe.ReadUnaligned<nuint>((byte*)record + 8);
    }

    private static readonly int* s_errno = (int*)NativeMemory.AllocZeroed(sizeof(int));

    [UnmanagedCallersOnly(CallConvs = [typeof(CallConvCdecl)])]
    private static int* NoErrno() => s_errno;

    [TestMethod]
    public void ANilOneInASystemCallsRecordCrossesAsZeroAndANonNilOneIsNotGuessedAt()
    {
        delegate* unmanaged[Cdecl]<nuint, nuint> fake = &FakeRead;
        delegate* unmanaged[Cdecl]<int*> errno = &NoErrno;

        ref WithP record = ref heap(new WithP(), out ж<WithP> box);
        record.N = 3;

        nuint token = (nuint)(uintptr)box;
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken(token), "the fixture must reach the funnel as a token");

        nuint r = GoLibcCall.Call((nint)fake, [token], GoLibcErrnoRule.Int32MinusOne, (nint)errno, out _);

        Assert.IsFalse(ManagedPointerTokens.IsTaggedToken(s_received), "a record whose only pointer word is a nil P crosses");
        Assert.AreEqual((nuint)0, r, "and the callee reads the nil P as 0");

        record.Word = new P(@unsafe.Pointer.FromBox(Ꮡ(1)));
        GoLibcCall.Call((nint)fake, [token], GoLibcErrnoRule.Int32MinusOne, (nint)errno, out _);

        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken(s_received), "a non-nil P has no native image, so the token stays, as for unsafe.Pointer");
    }

    [TestMethod]
    public void AWordOfACStructDecodesToOneOverTheSameAddress()
    {
        nuint word = 0x10000;

        object? decoded = CgoPointerWords.DecodeWord(typeof(P), (byte*)&word, overGoMemory: false);

        Assert.IsInstanceOfType(decoded, typeof(P));
        Assert.AreEqual(word, (nuint)(uintptr)((P)decoded!).Value);

        word = 0;
        Assert.IsNull(CgoPointerWords.DecodeWord(typeof(P), (byte*)&word, overGoMemory: false), "0 is nil");
    }
}
