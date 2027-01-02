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

    // WHERE A NUMBER NAMED A .NET REFERENCE, two bits for each word of a block.
    //
    // `noescape(unsafe.Pointer(&p))`, p an unsafe.Pointer variable, a field or an element of one, is such a number and back.
    // The word there is a .NET reference: read as C memory's it is a number that names nothing, and a word written there is one
    // the collector follows. The word doors (GoPointerWords.Classify) refuse an address marked here, by name, and a map or a
    // channel is not read out of an unsafe.Pointer's reference (NativeBox.ValueAddress). A mark stays when the collector moves
    // the storage, for the old number names nothing then either, and goes when plain storage at that address is taken as a
    // number. A word with no mark is read and written as C memory's is: whether a program's own plain word is refused must not
    // depend on what else in its 4 MB was taken as a number.
    private const int WordsInABlock = (1 << BlockBits) / 8;
    private const int WordsInACell = 16;
    private const uint None = 0, Reference = 1, UnsafePointer = 3;

    // 128 KB for each block of 4 MB that a reference was marked in; the collector uses its blocks again.
    private static readonly ConcurrentDictionary<nuint, uint[]> s_marks = new();
    private static volatile bool s_anyReference;

    // The latest marks, so that a loop over one array or one variable marks it once. An entry holds until the next collection:
    // before that no other storage is at the address.
    private sealed record Marked(nuint Start, long Size, uint Mark, int Collections);

    private static readonly Marked?[] s_latestMarks = new Marked?[64];

    /// <summary>Notes the address a pointer's number is, where <paramref name="source"/> is the box it was made from.</summary>
    internal static void NoteNumber(nuint address, object source)
    {
        if (source is not IReinterpretSource pointee)
            return;

        bool references = pointee.PointeeContainsReferences;

        // Plain storage only takes marks away.
        if (!references && !s_anyReference)
            return;

        // Neither a token nor an address in C memory is one of the collector's.
        if (address == 0 || ManagedPointerTokens.IsTaggedToken(address) || source is not IGoReflectBox { NativeAddress: 0 } box ||
            source is INativeRooted { IsNativeRooted: true } || PointerWordView.MemoryOf(source) != 0)
            return;

        long size = pointee.PointeeSize;
        uint mark = !references ? None : typeof(IUnsafePointer).IsAssignableFrom(pointee.PointeeType) ? UnsafePointer : Reference;

        // Storage that a pin holds still has no references, a Go array's elements among it.
        if (source is IHeldStorage held && held.TryHeldTarget(out object target, out nuint origin, out nuint end) &&
            address >= origin && address < end && target.GetType().GetElementType() is { } element && !NativeStructMarshal.ContainsReferences(element))
        {
            (address, size, mark) = (origin, (long)(end - origin), None);
        }

        // A step from one element is a number inside the same array.
        else if (pointee.TryGetElementArray(out Array? backing, out nint index))
        {
            nuint start = box.TransientSlotAddress() - (nuint)(index * size);
            long length = backing.Length * size;

            // An address the storage has left names the one element.
            if (address - start < (nuint)length)
                (address, size) = (start, length);
        }

        // Where a Go array's pin no longer names its elements, the marks they have stay.
        else if (references && typeof(IArray).IsAssignableFrom(pointee.PointeeType) && address != box.TransientSlotAddress())
        {
            return;
        }

        if (mark == None && !s_anyReference)
            return;

        int collections = GC.CollectionCount(0);
        ref Marked? latest = ref s_latestMarks[(int)((address >> 3) * 0x9E3779B1u >> 7) & 63];

        if (Volatile.Read(ref latest) is { } marked && marked.Start == address && marked.Size == size && marked.Mark == mark &&
            marked.Collections == collections && MarkAt(address) == mark)
            return;

        Mark(address, size, mark);
        Volatile.Write(ref latest, new Marked(address, size, mark, collections));
    }

    /// <summary>Whether the word at <paramref name="address"/> was a .NET reference's when its address was taken as a number.</summary>
    internal static bool IsReference(nuint address) => MarkAt(address) != None;

    /// <summary>Whether that reference was an <c>unsafe.Pointer</c>'s.</summary>
    internal static bool IsUnsafePointer(nuint address) => MarkAt(address) == UnsafePointer;

    private static uint MarkAt(nuint address)
    {
        if (!s_anyReference || !s_marks.TryGetValue(address >> BlockBits, out uint[]? marks))
            return None;

        int word = (int)(address >> 3) & WordsInABlock - 1;
        return Volatile.Read(ref marks[word / WordsInACell]) >> (word % WordsInACell * 2) & UnsafePointer;
    }

    private static void Mark(nuint address, long size, uint mark)
    {
        nuint word = address >> 3, end = (address + (nuint)Math.Max(size, 1) + 7) >> 3;

        if (mark != None)
            s_anyReference = true;

        while (word < end)
        {
            nuint block = word / WordsInABlock, last = Math.Min(end, (block + 1) * WordsInABlock);

            if (!s_marks.TryGetValue(block, out uint[]? marks))
            {
                // A block with no table has no mark to take away.
                if (mark == None)
                {
                    word = last;
                    continue;
                }

                marks = s_marks.GetOrAdd(block, static _ => new uint[WordsInABlock / WordsInACell]);
            }

            // One cell of sixteen words at a time.
            while (word < last)
            {
                ref uint cell = ref marks[(int)(word % WordsInABlock) / WordsInACell];
                int first = (int)(word % WordsInACell), count = (int)Math.Min((nuint)(WordsInACell - first), last - word);
                uint mask = (uint)((1UL << count * 2) - 1) << first * 2, value = mark * 0x55555555u & mask, old;

                while (((old = Volatile.Read(ref cell)) & mask) != value && Interlocked.CompareExchange(ref cell, old & ~mask | value, old) != old)
                {
                }

                word += (nuint)count;
            }
        }
    }
}
