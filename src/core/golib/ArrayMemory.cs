// ArrayMemory.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// AN ARRAY WHOSE ELEMENTS LIE IN MEMORY THAT IS NO T[]: a *[N]T over an array held inline in its struct, over another Go value's
// bytes, or over C memory. `p.Value` answers such an array for the pointer (NativeArrayBox.Value), so p[i], a range over p, *p,
// and a parameter `ref array<T>` handed p.Value read and write the memory itself.
//
// Its m_low is MemoryLow, and its m_array is a small array that holds the address in its first bytes and is tied to what keeps
// the memory where it is (NativeSliceAnchors). An index over it is negative, so an element's one range check against the backing
// fails, and the element is found from the address: an ordinary array pays nothing for it.
//
// It has no T[] to hand out: Source and Backing refuse by name, and a copy (Clone, a range's snapshot) is an ordinary array.
public readonly partial struct array<T>
{
    private const int MemoryLow = int.MinValue;

    internal bool IsMemoryWindow => m_low < 0;

    /// <summary>The array of <paramref name="length"/> elements at <paramref name="address"/>, which <paramref name="root"/> keeps where it is.</summary>
    internal static array<T> OverMemory(nuint address, int length, object? root)
    {
        T[] cell = new T[(Unsafe.SizeOf<nuint>() + Unsafe.SizeOf<T>() - 1) / Unsafe.SizeOf<T>()];
        Unsafe.WriteUnaligned(ref Unsafe.As<T, byte>(ref MemoryMarshal.GetArrayDataReference(cell)), address);

        if (root is not null)
            GoBoxTables.SliceRoots.Add(cell, root);

        return new array<T>(cell, MemoryLow, length);
    }

    private static nuint AddressOf(T[]? cell) => Unsafe.ReadUnaligned<nuint>(ref Unsafe.As<T, byte>(ref MemoryMarshal.GetArrayDataReference(cell!)));

    // The address of this memory window's first element.
    internal nuint MemoryAddress => AddressOf(m_array);

    internal object? MemoryRoot => NativeSliceAnchors<T>.OfAnchor(m_array);

    /// <summary>Whether this is the window <paramref name="other"/> is, not only an equal array.</summary>
    internal bool IsSameWindow(in array<T> other) => ReferenceEquals(m_array, other.m_array) && m_low == other.m_low && m_length == other.m_length;

    // The element at an index already checked against the array's length, so there is a backing. Neither way calls: a call in a
    // loop would cost an ordinary array its registers. The two ways meet before the element is found and not after, so that a
    // load folds the index into its address: a table lookup whose index depends on the last one waits for that sum otherwise.
    // KeepAlive holds what keeps the memory until the reference exists. The text is small on purpose: the compiler inlines only so
    // much into one method, and what it spends here a long method lacks elsewhere.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static unsafe ref T ElementAt(T[]? backing, int low, int index)
    {
        ref T origin = ref MemoryMarshal.GetArrayDataReference(backing!);
        int at = low + index;

        if ((uint)at >= (uint)backing!.Length)
        {
            if (low >= 0)
                throw new IndexOutOfRangeException();

            origin = ref Unsafe.AsRef<T>((void*)AddressOf(backing));
            at = index;
            GC.KeepAlive(backing);
        }

        return ref Unsafe.Add(ref origin, (nint)(uint)at);
    }

    // Element index for a range, which reads the place of its array once: low is the complement of the address for a memory window,
    // so the comparison an ordinary array needs anyway tells the two apart.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static unsafe ref T RangeElement(T[]? backing, nint low, nint index)
    {
        ref T origin = ref MemoryMarshal.GetArrayDataReference(backing!);
        nint at = low + index;

        if ((nuint)at >= (uint)backing!.Length)
        {
            if (low >= 0)
                throw new IndexOutOfRangeException();

            origin = ref Unsafe.AsRef<T>((void*)~low);
            at = index;
            GC.KeepAlive(backing);
        }

        return ref Unsafe.Add(ref origin, at);
    }

    private static unsafe Span<T> SpanOf(T[]? backing, int low, int length) =>
        low < 0 ? new Span<T>((void*)AddressOf(backing), length) : new Span<T>(backing ?? [], low, length);

    // a[start:start+length] of a memory window, for the constructor of slice<T> that array<T>.Slice calls.
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static slice<T> MemorySlice(T[]? cell, int start, int length, int arrayLength) =>
        slice<T>.OverNativeMemory(AddressOf(cell), arrayLength, arrayLength, NativeSliceAnchors<T>.For(NativeSliceAnchors<T>.OfAnchor(cell)))
            .Reslice(start, start + length, arrayLength);

    private PanicException NoBacking() =>
        new((@string)$"go2cs: a [{m_length}]{GoReflect.GoTypeName(typeof(T))} held in memory of another kind has no array of its own to hand out; copy it, or slice the pointer to it");
}
