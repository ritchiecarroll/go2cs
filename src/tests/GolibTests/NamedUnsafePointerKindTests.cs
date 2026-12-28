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
using P = GolibTests.NamedUnsafePointerKindTests.kind_package.P;

namespace GolibTests;

/// <summary>
/// <c>type P unsafe.Pointer</c> is a generated struct over the pointer, and its Go kind is UnsafePointer. These hold the
/// golib paths that read the kind and that no Go program shows by its output: the reference floor, a system call's nil
/// check, and the panic text. The row NamedUnsafePointerReflect holds what reflect and fmt say.
/// </summary>
[TestClass]
public unsafe class NamedUnsafePointerKindTests
{
    // Inside a package class, where a converted type is: a panic reads such a type as Go's.
    public static class kind_package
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
    public void OneReadWholeOverGoStorageOfAnotherTypeIsRefusedByName()
    {
        // The words are 0, so that a missing floor reads nil and not a made-up reference.
        ж<array<uint32>> source = builtin.Ꮡ(new array<uint32>(16));
        ж<P> view = source.Reinterpret<array<uint32>, P>();

        Assert.IsInstanceOfType(view, typeof(NativeBox<P>), "precondition: the address route, or this arm measures another route");

        PanicException read = Assert.ThrowsException<PanicException>(() => { P value = view.Value; GC.KeepAlive(value.Value); });
        StringAssert.Contains(read.Message, "holds managed references");

        Assert.ThrowsException<PanicException>(() => view.Value = new P(@unsafe.Pointer.FromBox(Ꮡ(1))));
        GC.KeepAlive(source);
    }

    [TestMethod]
    public void OneReadByValueOutOfNativeMemoryIsRefused()
    {
        nuint memory = (nuint)NativeMemory.AllocZeroed(64);

        try
        {
            Assert.ThrowsException<PanicException>(() => { P value = new NativeBox<P>(memory).GoValue(); GC.KeepAlive(value.Value); });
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

    // Go's (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(box)) + offset)).
    private static ж<@unsafe.Pointer> PointerAt<T>(ж<T> box, nuint offset) => (ж<@unsafe.Pointer>)(uintptr)((nuint)(uintptr)box + offset);

    // Native AOT cannot build a field accessor at run time: reading the pointer inside a P that way ended the program.
    [TestMethod]
    public void ThePointerInsideIsReadThroughTheCompiledView()
    {
        ж<int> one = Ꮡ(1), two = Ꮡ(2);
        ж<P> box = new StandardBox<P>(new P(@unsafe.Pointer.FromBox(one)));

        ж<@unsafe.Pointer> inside = PointerAt(box, 0);

        Assert.AreSame(box, ((IReinterpretView)inside).ReinterpretRoot, "the view the conversion of a known *P builds, not an emitted accessor's");
        Assert.IsTrue(inside.Value == @unsafe.Pointer.FromBox(one));

        inside.Value = @unsafe.Pointer.FromBox(two);
        Assert.IsTrue(box.Value.Value == @unsafe.Pointer.FromBox(two), "a store through it is a store in the P");
        Assert.AreEqual((nuint)(uintptr)box, (nuint)(uintptr)inside, "one Go address, one number");
    }

    [TestMethod]
    public void ThePointerInsideAFieldIsReadThroughTheCompiledView()
    {
        ж<WithP> box = new StandardBox<WithP>(new WithP());
        ж<@unsafe.Pointer> inside = PointerAt(box, 8);

        Assert.IsNotNull(((IReinterpretView)inside).ReinterpretRoot, "a view over the field's box");

        inside.Value = @unsafe.Pointer.FromBox(Ꮡ(3));
        Assert.IsTrue(box.Value.Word.Value == inside.Value);
        Assert.IsTrue(inside == PointerAt(box, 8), "the same field, the same pointer");
        Assert.ThrowsException<PanicException>(() => PointerAt(box, 12).Value, "an offset inside the pointer names no pointer");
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

    // The callee of a call whose pointer fields are followed: it answers WithP's word at its Go offset.
    private static nuint ReadWord(int state, ReadOnlySpan<nuint> args) => Unsafe.ReadUnaligned<nuint>((byte*)args[0] + 8);

    // The int that WithP's word points to, which it also sets.
    private static nuint ReadPointee(int state, ReadOnlySpan<nuint> args)
    {
        nint* pointee = *(nint**)((byte*)args[0] + 8);
        nint value = *pointee;
        *pointee = value + 1;
        return (nuint)value;
    }

    [TestMethod]
    public void TheDeepFormCrossesANilOneAsZeroAndANonNilOneAsItsPointeesAddress()
    {
        ref WithP record = ref heap(new WithP(), out ж<WithP> box);
        record.N = 3;

        nuint token = (nuint)(uintptr)box;
        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken(token), "the fixture must reach the funnel as a token");
        Assert.AreEqual((nuint)0, NativeStructMarshal.CallDeep<int, nuint>([token], 0, &ReadWord), "a nil P is 0");

        ж<nint> pointee = Ꮡ((nint)41);
        P word = new(@unsafe.Pointer.FromBox(pointee));
        record.Word = word;

        Assert.AreEqual((nuint)41, NativeStructMarshal.CallDeep<int, nuint>([token], 0, &ReadPointee));
        Assert.AreEqual((nint)42, pointee.Value, "the callee's store reaches the variable");
        Assert.AreEqual(word, record.Word, "the field keeps its pointer");
    }

    [TestMethod]
    public void AWordOfACStructDecodesToOneOverTheSameAddress()
    {
        System.Reflection.MethodInfo decode = typeof(ManagedPointerTokens).Assembly.GetType("go.golib.CgoPointerWords", throwOnError: true)!
            .GetMethod("DecodeWord", System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.NonPublic)!;

        nuint word = 0x10000;
        object at = System.Reflection.Pointer.Box(&word, typeof(byte*));

        object? decoded = decode.Invoke(null, [typeof(P), at, false]);

        Assert.IsInstanceOfType(decoded, typeof(P));
        Assert.AreEqual(word, (nuint)(uintptr)((P)decoded!).Value);

        word = 0;
        Assert.IsNull(decode.Invoke(null, [typeof(P), at, false]), "0 is nil");
    }
}
