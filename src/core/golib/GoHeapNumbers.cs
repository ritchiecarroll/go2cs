// GoHeapNumbers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Threading;

namespace go.golib;

// WHERE THE NUMBERS OF GO VALUES THAT HOLD REFERENCES HAVE BEEN.
//
// `p := uintptr(unsafe.Pointer(&ptrs[0]))`, ptrs a []*int, is an address the collector may move the elements away from at any
// time, and nothing records it: such storage has no pin and no token on this route. Converted back, it looked like C memory,
// and unsafe.Slice((**int)(unsafe.Pointer(p)), 3) read .NET references as C's words and wrote words over them. The next
// collection ended the process with an internal CLR error, which no recover reaches.
//
// The address says nothing later, but the block of the heap it is in does: the collector keeps its memory in ranges of its
// own, which C never allocates from. So the block is noted when the number is made, and a view of pointer elements at a
// number in such a block is refused by name. One entry for each block of 4 MB the program took such a number in.
internal static class GoHeapNumbers
{
    private const int BlockBits = 22;

    private static readonly ConcurrentDictionary<nuint, byte> s_blocks = new();
    private static nuint s_latest;

    internal static void Note(nuint address)
    {
        nuint block = address >> BlockBits;

        if (Volatile.Read(ref s_latest) == block)
            return;

        s_blocks.TryAdd(block, 0);
        Volatile.Write(ref s_latest, block);
    }

    internal static bool Has(nuint address) => s_blocks.ContainsKey(address >> BlockBits);

    // THE ADDRESSES OF .NET REFERENCES THAT WERE TAKEN AS NUMBERS, two bits for each word of a block.
    //
    // `noescape(unsafe.Pointer(&p))`, p an unsafe.Pointer variable, a field or an element of one, is such a number and back.
    // The word there is a .NET reference: read as C memory's it is a number that names nothing, and a word written there is one
    // the collector follows. The word doors (GoPointerWords.Classify) refuse an address marked here, by name, and a map or a
    // channel is not read out of an unsafe.Pointer's reference (NativeBox.ValueAddress). A mark stays when the collector moves
    // the storage, for the old number names nothing then either, and goes when plain storage at that address is taken as a
    // number.
    private const int WordsInABlock = (1 << BlockBits) / 8;
    private const uint Reference = 1, UnsafePointer = 3;

    private static readonly ConcurrentDictionary<nuint, uint[]> s_references = new();
    private static volatile bool s_anyReference;

    /// <summary>Notes the address a pointer's number is, where <paramref name="source"/> is the box it was made from.</summary>
    internal static void NoteNumber(nuint address, object source)
    {
        if (source is not IReinterpretSource pointee)
            return;

        bool references = pointee.PointeeContainsReferences;

        if (!references && !s_anyReference)
            return;

        // Neither a token nor an address in C memory is one of the collector's.
        if (address == 0 || ManagedPointerTokens.IsTaggedToken(address) || source is not IGoReflectBox { NativeAddress: 0 } box ||
            source is INativeRooted { IsNativeRooted: true })
            return;

        long size = pointee.PointeeSize;

        if (!references)
        {
            Mark(address, size, 0);
            return;
        }

        uint mark = typeof(IUnsafePointer).IsAssignableFrom(pointee.PointeeType) ? UnsafePointer : Reference;

        if (MarkAt(address) == mark)
            return;

        nuint start = box.TransientSlotAddress();

        // A step from one element is a number inside the same array.
        if (pointee.TryGetElementArray(out Array? backing, out nint index))
            (start, size) = (start - (nuint)(index * size), backing.Length * size);

        // An address the storage has left names one word.
        if (address - start < (nuint)size)
            Mark(start, size, mark);
        else
            Mark(address, 8, mark);
    }

    /// <summary>Whether the word at <paramref name="address"/> was a .NET reference's when its address was taken as a number.</summary>
    internal static bool IsReference(nuint address) => MarkAt(address) != 0;

    /// <summary>Whether that reference was an <c>unsafe.Pointer</c>'s.</summary>
    internal static bool IsUnsafePointer(nuint address) => MarkAt(address) == UnsafePointer;

    private static int WordIn(nuint address) => (int)(address >> 3) & WordsInABlock - 1;

    private static uint MarkAt(nuint address)
    {
        if (!s_anyReference || !s_references.TryGetValue(address >> BlockBits, out uint[]? marks))
            return 0;

        int word = WordIn(address);
        return Volatile.Read(ref marks[word >> 4]) >> ((word & 15) * 2) & UnsafePointer;
    }

    private static void Mark(nuint address, long size, uint mark)
    {
        for (nuint at = address & ~(nuint)7; at < address + (nuint)size; at += 8)
        {
            if (MarkAt(at) == mark)
                continue;

            uint[] marks = s_references.GetOrAdd(at >> BlockBits, static _ => new uint[WordsInABlock / 16]);
            int word = WordIn(at), shift = (word & 15) * 2;
            s_anyReference = true;

            // To a mark or from one: a reader between the two sees the word marked, or as it is after both.
            if (mark != 0)
                Interlocked.Or(ref marks[word >> 4], mark << shift);

            Interlocked.And(ref marks[word >> 4], ~((UnsafePointer & ~mark) << shift));
        }
    }
}
