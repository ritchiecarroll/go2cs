// NativeMemoryFastPathTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using syscall = go.syscall_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

// A CONVERTED C LIBRARY'S MEMORY PAYS FOR NO GO VALUE'S BOOKKEEPING (2026-12-22). modernc.org/libc reads and writes memory
// from mmap as `*(*T)(unsafe.Pointer(p))` and `(*T)(unsafe.Pointer(p)).f`, with p a uintptr. Two short cuts serve it, and
// each may only be taken where it cannot change the answer:
//
//   THE SPAN. A number outside every address golib ever registered is in no table, so the conversion does not look. The
//   span has to cover an address BEFORE the table holds it, on every thread.
//
//   THE LAYOUT. A field once found to lie where Go lays it is read at its C# slot from then on, with no offset lookup. Any
//   other field keeps the lookup, and either way each field is Go's bytes and no other byte is touched.
[TestClass]
public unsafe class NativeMemoryFastPathTests
{
    // A Go value's own address is inside the span, and its number still answers its own box.
    [TestMethod]
    public void AGoValuesAddressIsNeverTakenForUnregistered()
    {
        List<ж<long>> held = [];

        for (int i = 0; i < 1000; i++)
        {
            ж<long> box = builtin.Ꮡ((long)i);
            uintptr number = box;
            held.Add(box);

            Assert.IsFalse(ManagedPointerTokens.IsNeverRegistered((nuint)number.Value), "a registered address reads as never registered");
            Assert.AreSame(box, (ж<long>)number, "the number does not answer its own box");
        }

        GC.KeepAlive(held);
    }

    // The order, watched from another thread: each address is one below the span's low end, so each entry widens it, and the
    // moment the table shows the entry the span must already cover it. With CoverAddress moved after the table's TryAdd this
    // reads uncovered entries (the planted wrong order; the counts are in the commit that added this test).
    [TestMethod]
    public void TheSpanCoversAnAddressBeforeTheTableHoldsIt()
    {
        if (Environment.ProcessorCount < 2)
            Assert.Inconclusive("one processor: no second thread can watch the order");

        const int Entries = 50_000;
        const nuint Top = 0x4000_0000;

        object box = new();
        int uncovered = 0;
        using ManualResetEventSlim watching = new();

        Task watcher = Task.Run(() =>
        {
            watching.Set();

            for (int i = 0; i < Entries; i++)
            {
                nuint address = Top - (nuint)i * 8;

                while (!ManagedPointerTokens.HasEntryAt(address))
                    Thread.SpinWait(1);

                if (ManagedPointerTokens.IsNeverRegistered(address))
                    uncovered++;
            }
        });

        watching.Wait();

        // The box answers for none of these numbers, so no conversion ever takes it for one of them.
        for (int i = 0; i < Entries; i++)
            ManagedPointerTokens.Register(Top - (nuint)i * 8, box);

        Assert.IsTrue(watcher.Wait(TimeSpan.FromMinutes(2)), "the watcher did not see every entry");
        Assert.AreEqual(0, uncovered, "entries the table held while the span did not cover them");
        GC.KeepAlive(box);
    }

    // Read and written at Go's bytes the first time and every time after, and the short cut is taken exactly where the C#
    // slot is Go's offset (the last argument).
    [TestMethod]
    public void EveryFieldIsReadAndWrittenAtItsGoOffset()
    {
        byte* memory = (byte*)NativeMemory.AllocZeroed(64);

        try
        {
            uintptr p = (uintptr)(nuint)memory;

            Check<FastSmallBeforeBig, sbyte>(p, FastSmallBeforeBig.Ꮡa, 0, (sbyte)-3, true);
            Check<FastSmallBeforeBig, long>(p, FastSmallBeforeBig.Ꮡb, 8, -7_000_000_000L, true);
            Check<FastSmallBeforeBig, short>(p, FastSmallBeforeBig.Ꮡc, 16, (short)-9, true);
            Check<FastSmallBeforeBig, double>(p, FastSmallBeforeBig.Ꮡd, 24, 1.5, true);

            Check<FastNested, int>(p, FastNested.Ꮡa, 0, 5, true);
            Check<FastNested, byte>(p, FastNested.Ꮡz, 24, (byte)6, true);
            Check<FastNested, FastInner>(p, FastNested.Ꮡheld, 8, new FastInner { x = 1, y = 2 }, true);
            ((ж<FastNested>)p).field<FastInner>(FastNested.Ꮡheld).y = 77;
            Assert.AreEqual(77UL, *(ulong*)(memory + 16), "the inner struct's y is not written at Go offset 16");

            Check<FastTrailingEmpty, long>(p, FastTrailingEmpty.Ꮡa, 0, 11L, true);
            Check<FastTrailingEmpty, int>(p, FastTrailingEmpty.Ꮡb, 8, 12, true);

            Check<FastBools, bool>(p, FastBools.Ꮡa, 0, true, true);
            Check<FastBools, bool>(p, FastBools.Ꮡb, 1, true, true);
            Check<FastBools, int>(p, FastBools.Ꮡc, 4, 13, true);

            Check<FastPacked, byte>(p, FastPacked.Ꮡa, 0, (byte)14, true);
            Check<FastPacked, int>(p, FastPacked.Ꮡb, 4, 15, false);

            Check<FastMisplaced, int>(p, FastMisplaced.Ꮡa, 0, 16, false);
            Check<FastMisplaced, int>(p, FastMisplaced.Ꮡb, 4, 17, false);

            // Two fields at one offset, one of them of no size: neither is taken for the other.
            Check<FastSharedOffset, FastEmpty>(p, FastSharedOffset.Ꮡe, 0, default, true);
            Check<FastSharedOffset, int>(p, FastSharedOffset.Ꮡn, 0, 19, true);

            Check<syscall.RawSockaddrInet4, ushort>(p, syscall.RawSockaddrInet4.ᏑPort, 2, (ushort)18, false);
        }
        finally
        {
            NativeMemory.Free(memory);
        }
    }

    // A field of a nil pointer is Go's nil dereference on the short cut too.
    [TestMethod]
    public void AFieldOfANilPointerPanics()
    {
        ж<FastSmallBeforeBig> nil = (ж<FastSmallBeforeBig>)(uintptr)(nuint)0;

        Assert.ThrowsException<NullReferenceException>(() => nil.field<long>(FastSmallBeforeBig.Ꮡb));
    }

    // Go reads the field and nothing else of the struct: C's container_of over a list head at the start of a mapping names
    // a struct whose first bytes are no memory at all. Here the struct starts 8 bytes before the readable page and b, at
    // offset 8, is the page's first word. The fault would end the process, so the checking accessor goes first.
    [TestMethod]
    public void OnlyTheFieldsOwnBytesHaveToBeMemory()
    {
        nuint readable = UnreadablePageThenReadable();
        nuint start = readable - 8;
        ж<FastSmallBeforeBig> view = (ж<FastSmallBeforeBig>)(uintptr)start;
        *(long*)readable = 77;

        CheckedAccessor.NotReadable = start;
        Assert.AreEqual(77L, view.field<long>(CheckedAccessor.Ꮡb));
        Assert.AreEqual(77L, view.field<long>(CheckedAccessor.Ꮡb), "the second read, on the short cut");

        for (int pass = 1; pass <= 3; pass++)
        {
            *(long*)readable = 77;
            Assert.AreEqual(77L, view.field<long>(FastSmallBeforeBig.Ꮡb), $"read {pass}");
            view.field<long>(FastSmallBeforeBig.Ꮡb) = 78;
            Assert.AreEqual(78L, *(long*)readable, $"write {pass}");
        }
    }

    // A number of the kind golib mints for an object with no address, in a box that does not say so, is refused by name on
    // both paths: the short cut asks the pointer the same question before it answers a field.
    [TestMethod]
    public void AMintedNumbersFieldIsRefusedByName()
    {
        nuint Minted = unchecked((nuint)0xBFFF_7FFE_0000_0000);
        CheckedAccessor.NotReadable = Minted;

        foreach (FieldRefFunc<FastSmallBeforeBig, long> accessor in (FieldRefFunc<FastSmallBeforeBig, long>[])[CheckedAccessor.Ꮡb, FastSmallBeforeBig.Ꮡb])
        {
            for (int pass = 1; pass <= 2; pass++)
                Assert.ThrowsException<PanicException>(() => new NativeBox<FastSmallBeforeBig>(Minted).field(accessor), $"pass {pass}");

            // Proven over real memory, then the minted number again.
            FastSmallBeforeBig real = default;
            Assert.AreEqual(0L, new NativeBox<FastSmallBeforeBig>((nuint)(&real)).field(accessor));
            Assert.IsTrue(NativeBox<FastSmallBeforeBig>.IsProvenField(accessor));
            Assert.ThrowsException<PanicException>(() => new NativeBox<FastSmallBeforeBig>(Minted).field(accessor), "proven");
        }
    }

    // A pointer moved outside the Go value it came from is refused (OutsideItsArrayTests) on the short cut too, field by field.
    [TestMethod]
    public void AProvenFieldOutsideItsGoValueIsRefused()
    {
        slice<long> words = new long[] { 1, 2 };
        ж<FastSmallBeforeBig> At(nint by) => @unsafe.Pointer.To<FastSmallBeforeBig>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(builtin.Ꮡ(words, 0)), by));

        for (int pass = 1; pass <= 2; pass++)
        {
            Assert.AreEqual(2L, At(0).field<long>(FastSmallBeforeBig.Ꮡb), "b is words[1]");
            Assert.IsTrue(NativeBox<FastSmallBeforeBig>.IsProvenField((FieldRefFunc<FastSmallBeforeBig, long>)FastSmallBeforeBig.Ꮡb));
            StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = At(8).field<long>(FastSmallBeforeBig.Ꮡb)).Message, "moved outside the Go array or variable");
        }
    }

    // An address up to 4 GiB above a REGISTERED address whose low 32 bits are 0 is an address, not arithmetic on a token.
    // Refused by name before the early exits, on every door. The numbers are not read: nothing is mapped there.
    [TestMethod]
    public void AnAddressAboveARegisteredRoundAddressIsAnAddress()
    {
        nuint Base = unchecked((nuint)0x6100_0000_0000), Above = Base + 64;

        object owner = builtin.Ꮡ(1L);
        ManagedPointerTokens.Register(Base, owner);
        Assert.IsFalse(ManagedPointerTokens.IsTokenArithmetic(Above), "no token has a user-memory address");

        @unsafe.Pointer p = (@unsafe.Pointer)(uintptr)Above;

        Assert.AreEqual(Above, ((ж<long>)(uintptr)Above).NativeAddress, "(*int64)(unsafe.Pointer(address))");
        Assert.AreEqual(Above, @unsafe.Pointer.To<long>(p).NativeAddress, "(*int64)(p)");
        Assert.AreEqual(Above, (nuint)(uintptr)builtin.Ꮡ(@unsafe.Slice(@unsafe.Pointer.To<long>(p), 4), 0), "unsafe.Slice((*int64)(p), 4)");
        Assert.AreEqual(Above, (nuint)(uintptr)builtin.Ꮡ(@unsafe.Pointer.View<long>(p, 0, 4, 4), 0), "(*[4]int64)(p)[:]");
        GC.KeepAlive(owner);
    }

    // The same for a pointer that CARRIES its box, `(*page)(unsafe.Pointer(&data[4096]))` over a mapped file (bbolt's db.page): it
    // skips the early exit above. A mapping starts at a multiple of 4 GiB in one start of a program and not in the next, so the
    // test registers that multiple itself, below memory it can read.
    [TestMethod]
    public void APointerIntoMemoryAboveARegisteredRoundAddressIsNoTokenArithmetic()
    {
        long* memory = (long*)NativeMemory.AllocZeroed(64);

        try
        {
            memory[1] = 11;
            memory[2] = 22;

            object owner = builtin.Ꮡ(1L);
            ManagedPointerTokens.Register((nuint)memory & ~(nuint)0xFFFFFFFF, owner);

            ж<array<byte>> data = NativeArrayBox<byte>.Over((nuint)memory, 64);
            @unsafe.Pointer page = @unsafe.Pointer.FromPinnedBox(data.at<byte>(8));

            Assert.AreEqual(11L, @unsafe.Pointer.To<long>(page).Value, "*(*int64)(unsafe.Pointer(&data[8]))");
            Assert.AreEqual(22L, @unsafe.Pointer.To<long>(@unsafe.Add(page, 8)).Value, "*(*int64)(unsafe.Add(page, 8))");
            GC.KeepAlive(owner);
        }
        finally
        {
            NativeMemory.Free(memory);
        }
    }

    // Two pages, the first not readable: the address of the second. Never freed: a test's worth of memory.
    private static nuint UnreadablePageThenReadable()
    {
        nuint page = (nuint)Environment.SystemPageSize;

        if (OperatingSystem.IsWindows())
        {
            nint reserved = VirtualAlloc(0, page * 2, 0x2000 /* MEM_RESERVE */, 0x01 /* PAGE_NOACCESS */);
            Assert.AreNotEqual((nint)0, VirtualAlloc(reserved + (nint)page, page, 0x1000 /* MEM_COMMIT */, 0x04 /* PAGE_READWRITE */), "the readable page");
            return (nuint)reserved + page;
        }

        byte* pages = (byte*)NativeMemory.AlignedAlloc(page * 2, page);
        Assert.AreEqual(0, mprotect((nint)pages, page, 0 /* PROT_NONE */), "the page that is not readable");
        return (nuint)pages + page;
    }

    [DllImport("kernel32")] private static extern nint VirtualAlloc(nint address, nuint size, uint type, uint protection);
    [DllImport("libc")] private static extern int mprotect(nint address, nuint size, int protection);

    // The generated accessor's own load of the struct's first byte ends the process where that byte is no memory; this one
    // of the same name reports it as a failure instead.
    private static class CheckedAccessor
    {
        internal static nuint NotReadable;

        internal static ref long Ꮡb(ref FastSmallBeforeBig v)
        {
            Assert.AreNotEqual(NotReadable, (nuint)System.Runtime.CompilerServices.Unsafe.AsPointer(ref v), "the accessor was called over the pointer's own memory");
            return ref v.b;
        }
    }

    private static void Check<T, TF>(uintptr p, FieldRefFunc<T, TF> accessor, int offset, TF value, bool shortCut) where TF : unmanaged
    {
        string name = $"{typeof(T).Name} at {offset}";
        TF* bytes = (TF*)((nuint)p.Value + (nuint)offset);

        for (int pass = 1; pass <= 3; pass++)
        {
            new Span<byte>((void*)(nuint)p.Value, 64).Clear();
            *bytes = value;
            Assert.AreEqual(value, ((ж<T>)p).field(accessor), $"{name}: read {pass} is not Go's bytes");

            new Span<byte>((void*)(nuint)p.Value, 64).Clear();
            ((ж<T>)p).field(accessor) = value;
            Assert.AreEqual(value, *bytes, $"{name}: write {pass} is not at Go's bytes");
        }

        Assert.AreEqual(shortCut, NativeBox<T>.IsProvenField(accessor), $"{name}: whether the lookup is skipped");
    }
}

// The accessors below are the ones go2cs-gen writes for a converted struct: the field's name is read off the method's.

// Go: struct{ a int8; b int64; c int16; d float64 } at 0, 8, 16, 24.
[GoType] internal partial struct FastSmallBeforeBig
{
    public sbyte a; public long b; public short c; public double d;

    internal static ref sbyte Ꮡa(ref FastSmallBeforeBig v) => ref v.a;
    internal static ref long Ꮡb(ref FastSmallBeforeBig v) => ref v.b;
    internal static ref short Ꮡc(ref FastSmallBeforeBig v) => ref v.c;
    internal static ref double Ꮡd(ref FastSmallBeforeBig v) => ref v.d;
}

// Go: struct{ x uint16; y uint64 } at 0, 8, and struct{ a int32; held FastInner; z uint8 } at 0, 8, 24.
[GoType] internal partial struct FastInner { public ushort x; public ulong y; }
[GoType] internal partial struct FastNested
{
    public int a; public FastInner held; public byte z;

    internal static ref int Ꮡa(ref FastNested v) => ref v.a;
    internal static ref FastInner Ꮡheld(ref FastNested v) => ref v.held;
    internal static ref byte Ꮡz(ref FastNested v) => ref v.z;
}

// Go: struct{ a int64; b int32; e struct{} } at 0, 8, 12, of size 16, in the explicit layout the converter writes.
[GoType] internal partial struct FastEmpty { }
[GoType, StructLayout(LayoutKind.Explicit, Size = 16)]
internal partial struct FastTrailingEmpty
{
    [FieldOffset(0)] public long a; [FieldOffset(8)] public int b; [FieldOffset(12)] public FastEmpty e;

    internal static ref long Ꮡa(ref FastTrailingEmpty v) => ref v.a;
    internal static ref int Ꮡb(ref FastTrailingEmpty v) => ref v.b;
}

// Go: struct{ a, b bool; c int32 } at 0, 1, 4.
[GoType] internal partial struct FastBools
{
    public bool a; public bool b; public int c;

    internal static ref bool Ꮡa(ref FastBools v) => ref v.a;
    internal static ref bool Ꮡb(ref FastBools v) => ref v.b;
    internal static ref int Ꮡc(ref FastBools v) => ref v.c;
}

// Go: struct{ a uint8; b int32 } at 0, 4; packed here, b lies at 1.
[GoType, StructLayout(LayoutKind.Sequential, Pack = 1)] internal partial struct FastPacked
{
    public byte a; public int b;

    internal static ref byte Ꮡa(ref FastPacked v) => ref v.a;
    internal static ref int Ꮡb(ref FastPacked v) => ref v.b;
}

// Go: struct{ a, b int32 } at 0, 4; here the two are swapped.
[GoType, StructLayout(LayoutKind.Explicit, Size = 8)] internal partial struct FastMisplaced
{
    [FieldOffset(4)] public int a; [FieldOffset(0)] public int b;

    internal static ref int Ꮡa(ref FastMisplaced v) => ref v.a;
    internal static ref int Ꮡb(ref FastMisplaced v) => ref v.b;
}

// Go: struct{ e struct{}; n int32 } at 0, 0, of size 4.
[GoType, StructLayout(LayoutKind.Explicit, Size = 4)] internal partial struct FastSharedOffset
{
    [FieldOffset(0)] public FastEmpty e; [FieldOffset(0)] public int n;

    internal static ref FastEmpty Ꮡe(ref FastSharedOffset v) => ref v.e;
    internal static ref int Ꮡn(ref FastSharedOffset v) => ref v.n;
}
