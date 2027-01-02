// ж.ElementStorage.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Threading;

namespace go.golib;

// ---------------------------------------------------------------------------------------------
// ELEMENT STRIDE OVER A BACKING ARRAY — C45-INTERIOR-REACH (a), owner yes 2026-12-10 (train 34).
//
// THE SITE. go-toml/v2's unstable.Node.Next and Child step from one element of the parser's []Node
// to a sibling with internal/danger.Stride: `unsafe.Pointer(uintptr(ptr) + uintptr(int(size)*offset))`.
// Node holds a []byte, so its elements have no machine address: `&nodes[i]` converts to an ORDER
// TOKEN, the backing array's allocation base plus i * GoSizeOf(Node) (ElemRefBox.PointerOrderToken).
// The stride's result is the same base plus j * GoSizeOf(Node), a number no box was ever registered
// at. Before this step it reached one of two answers, both wrong: the token-arithmetic refusal, when
// the box registered at the base (element 0) was alive, because the interior-alias walk only walks
// DOWN one element's layout and never to a sibling; and a nil-pointer panic otherwise, because the
// number was not even token arithmetic and became a native box over a tagged token.
//
// THE STEP. When an element box over a managed backing array registers its token, the backing is
// remembered here under its allocation base (weakly, with the element type's Go stride and a factory
// for an element box of that type). A tagged number the registry cannot answer is then looked up by
// its base: index = displacement / stride, which must lie inside the backing array, and the answer is
// that element's box (ElemRefBox.OfArrayElement, so `&a[j]` and the stride's result compare equal).
// A remainder inside the element is walked by the interior-alias step, exactly as an offset from any
// other base is.
//
// IT MINTS NOTHING A GO PROGRAM COULD NOT NAME: the element exists, at that index of that backing.
// A displacement past the backing, a backing collected or reused under another id, and a zero-size
// element type all answer null, and the conversion keeps the answer it gave before.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// An element box that can remember its backing array for <see cref="ElementStorages"/> when its token is registered.
/// </summary>
internal interface IElementStorageAnchor
{
    void RememberStorage(nuint token);
}

/// <summary>
/// A box that can make the element boxes of the array its storage is in, for a pointer computed from an address in it
/// (<see cref="PinnedRuns.SourceOf"/>), which may be made after the box is gone.
/// </summary>
internal interface IRunElements
{
    /// <summary>What makes the box of an element of <paramref name="run"/>, or null where this box is not in that array.</summary>
    /// <remarks>A pointer to an array: the array's own elements. A field of an element: what the element answers.</remarks>
    Func<Array, nint, object>? ElementsOf(Array run) =>
        (this is IArrayPointer pointer && pointer.TryElements(out IArray array, out Array storage, out _, out _) && ReferenceEquals(storage, run) ? array.ElementBoxes : null) ??
        (this is IFieldHolder { FieldSource: { } source } ? (source as IRunElements)?.ElementsOf(run) : OwnElements(run));

    /// <summary>The same for a pointer to an element of <paramref name="run"/>.</summary>
    Func<Array, nint, object>? OwnElements(Array run) => null;

    /// <summary>
    /// Whether the box is a package variable's, or that of a field or an array element of one: storage Go never moves nor frees.
    /// </summary>
    bool IsOfPackageVariable => this is IFieldHolder { FieldSource: { } source } ? source is IRunElements { IsOfPackageVariable: true } : IsPackageVariables;

    /// <summary>The same for a box that is no view of a field.</summary>
    bool IsPackageVariables { get; }
}

/// <summary>
/// An element box whose element is itself a Go ARRAY, <c>&amp;s[i]</c> of a <c>[][2]int</c>. Go lays such elements out one
/// after another; here each holds its own backing, so the number of element i plus one stride is not element i+1's.
/// </summary>
internal interface IArrayElementStep
{
    /// <summary>
    /// The element box <paramref name="offset"/> bytes from this one lands in, by the element array's Go size, with the
    /// bytes left inside it in <paramref name="remainder"/>; <c>null</c> when the element is no array, the offset stays
    /// inside this one, or it leaves the backing.
    /// </summary>
    object? StepToSibling(nuint offset, out nuint remainder);

    /// <summary>
    /// The box of this array's own element <paramref name="offset"/> bytes in, <c>&amp;s[i][j]</c>, with the bytes left
    /// inside it in <paramref name="remainder"/>; <c>null</c> when the element is no array or the offset leaves it.
    /// </summary>
    object? StepInto(nuint offset, out nuint remainder);
}

/// <summary>
/// The backing arrays whose element tokens a Go program has seen, by allocation base: the table the element-stride
/// step resolves a stepped number against (see the file header).
/// </summary>
internal static class ElementStorages
{
    private sealed class Entry(object backing, nuint stride, Func<Array, nint, object>? element)
    {
        internal readonly WeakReference<object> Backing = new(backing);
        internal readonly nuint Stride = stride;
        internal readonly Func<Array, nint, object>? Element = element; // null for a variable, which is its own only element
    }

    private static readonly ConcurrentDictionary<nuint, Entry> s_bases = new();
    private static int s_count;
    private static int s_pruneAt = 256;
    private static int s_prunedAtCollection = -1;

    /// <summary>
    /// Remembers <paramref name="backing"/> under <paramref name="allocationBase"/>: the steady state is one lookup and
    /// no allocation, because a backing's tokens are registered again and again.
    /// </summary>
    internal static void Remember(nuint allocationBase, Array backing, nuint stride, Func<Array, nint, object> element) =>
        remember(allocationBase, backing, stride, element);

    /// <summary>
    /// Remembers <paramref name="variable"/>, the box of a variable that holds references, when the number of one of its
    /// fields is made (FieldPlaces.cs): a number moved from that field to another one names the variable by its base.
    /// </summary>
    internal static void RememberVariable(nuint allocationBase, object variable) => remember(allocationBase, variable, uint.MaxValue, null);

    private static void remember(nuint allocationBase, object backing, nuint stride, Func<Array, nint, object>? element)
    {
        if (allocationBase == 0 || stride == 0)
            return;

        if (s_bases.TryGetValue(allocationBase, out Entry? existing) &&
            existing.Backing.TryGetTarget(out object? remembered) && ReferenceEquals(remembered, backing))
        {
            return;
        }

        store(allocationBase, new Entry(backing, stride, element));
    }

    // Apart, for its lambdas: their closure is made where the method that holds them starts, so an address taken twice
    // allocated for a backing it already remembered.
    private static void store(nuint allocationBase, Entry fresh)
    {
        bool added = false;

        // The factory that ran last decides: AddOrUpdate retries as an add when a concurrent prune removes the key
        // after the update factory ran, so each factory sets the flag (P6, C45 review).
        s_bases.AddOrUpdate(allocationBase, _ =>
        {
            added = true;
            return fresh;
        }, (_, _) =>
        {
            added = false;
            return fresh;
        });

        // Only a new key counts: a replaced entry is one the count already holds.
        if (added && Interlocked.Increment(ref s_count) >= Volatile.Read(ref s_pruneAt))
            prune();
    }

    /// <summary>
    /// The element box a tagged <paramref name="number"/> names inside a remembered backing array, or the box of the
    /// remembered variable it names a place in, and the byte offset left inside that element in <paramref name="remainder"/>; or <c>null</c> when no remembered backing answers.
    /// </summary>
    internal static object? Element(nuint number, out nuint remainder)
    {
        remainder = 0;

        if (Volatile.Read(ref s_count) == 0 || !ManagedPointerTokens.IsTaggedToken(number))
            return null;

        nuint allocationBase = number & ~(nuint)0xFFFFFFFFu;

        if (!s_bases.TryGetValue(allocationBase, out Entry? entry) || !entry.Backing.TryGetTarget(out object? backing))
            return null;

        // The id is the table's, and ids wrap: a base that names another allocation now is not this backing's.
        if (ManagedPointerTokens.AllocationBaseOf(ManagedPointerTokens.AllocationIdOf(backing)) != allocationBase)
            return null;

        nuint displacement = number - allocationBase;
        nuint index = displacement / entry.Stride;

        if (index >= (nuint)(backing is Array array ? array.Length : 1))
            return null;

        remainder = displacement - index * entry.Stride;

        return entry.Element?.Invoke((Array)backing, (nint)index) ?? backing;
    }

    // Drops entries whose backing has been collected, at most once per collection, and lets the table grow to twice
    // what survived before the next pass.
    private static void prune()
    {
        int collections = GC.CollectionCount(0);

        if (Interlocked.Exchange(ref s_prunedAtCollection, collections) == collections)
        {
            Volatile.Write(ref s_pruneAt, Volatile.Read(ref s_count) * 2);
            return;
        }

        foreach (KeyValuePair<nuint, Entry> pair in s_bases)
        {
            if (!pair.Value.Backing.TryGetTarget(out _) && s_bases.TryRemove(pair))
                Interlocked.Decrement(ref s_count);
        }

        Volatile.Write(ref s_pruneAt, Math.Max(256, Volatile.Read(ref s_count) * 2));
    }

    // The live entry count, for the guards.
    internal static int Count => s_bases.Count;
}
