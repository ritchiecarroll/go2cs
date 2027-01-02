// IGoInlineArray.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// The reflection face of a Go array held inline (a <c>go.arrays</c> member, docs/phase4/DESIGN-array-value-storage.md, 7.7):
/// its length and a READ of an element, so <c>reflect</c> (and <c>fmt</c> through it) can walk a boxed one as Go walks an
/// array value.
/// </summary>
/// <remarks>
/// It is deliberately not <see cref="IArray"/>: that interface is <c>IEnumerable</c>, which would let a C# <c>foreach</c>
/// over a member compile, and a member exposes no enumeration (I0's rule that an unanalysed face is a compile error). A
/// member implements it explicitly, so nothing but a boxed member reaches it.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public interface IGoInlineArray
{
    /// <summary>The Go array's length.</summary>
    nint Length { get; }

    /// <summary>A copy of the element at <paramref name="index"/>, boxed.</summary>
    object? this[nint index] { get; }

    /// <summary>What reflection needs of the member's two types, or null for a member built before it had one.</summary>
    GoInlineArrayDoor? Door => null;
}

/// <summary>
/// The Go array <c>[N]T</c> a <c>go.arrays</c> member stands for, as reflection reads it: its managed type
/// (<see cref="array{T}"/>, which holds every other Go array), a copy of it, and a pointer to it in its struct. It is
/// compiled with the member, so no generic type is closed at run time over the element.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public abstract class GoInlineArrayDoor
{
    private protected GoInlineArrayDoor() {}

    /// <summary>The type <c>reflect</c> gives a field held inline: golib's array of its elements.</summary>
    internal abstract Type GoArrayType { get; }

    /// <summary>The Go value of a boxed <paramref name="member"/>: its elements, copied.</summary>
    internal abstract object CopyOf(object member);

    /// <summary>
    /// The same as a value of the type with <paramref name="shape"/>, a defined array type or an array of arrays. Every type it
    /// makes is one that the shape was compiled with, so a Native AOT program has the code.
    /// </summary>
    internal abstract object CopyAs(GoArrayShape shape, object member);

    /// <summary>Go's <c>&amp;x.f</c>, a <c>*[N]T</c>, from the pointer to the field in its struct.</summary>
    internal abstract object PointerTo(object fieldBox);

    /// <summary>
    /// The pointer that converted code reaches an element through, <c>Ꮡx.of(X.Ꮡf).ΔInlineArray&lt;E&gt;()</c>: E is the member's own
    /// element type, an inline array where the array holds arrays.
    /// </summary>
    internal abstract object ElementsOf(object box);

    /// <summary>golib's array over the member's own bytes, boxed: a store into an element of it is one into the struct.</summary>
    internal abstract IArray WindowOver(object fieldBox);

    /// <summary>The same as a value of the type with <paramref name="shape"/>, made of the types that the shape was compiled with.</summary>
    internal abstract object WindowAs(GoArrayShape shape, object fieldBox);

    /// <summary>The pointer to an array of arrays as one to <paramref name="type"/>, Go's type of the field, with its <paramref name="shape"/>.</summary>
    internal abstract object PointerAs(Type type, GoArrayShape shape, object fieldBox);
}

/// <inheritdoc cref="GoInlineArrayDoor"/>
/// <typeparam name="TArray">The member, <c>arrayN&lt;T&gt;</c>.</typeparam>
/// <typeparam name="T">Its element.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoInlineArrayDoor<TArray, T> : GoInlineArrayDoor where TArray : struct where T : unmanaged
{
    // The door of the elements when they are inline arrays themselves ([N][M]T), else null. Set before Instance, which
    // reads it (static fields are initialized in the order written).
    private static readonly GoInlineArrayDoor? s_element = (default(T) as IGoInlineArray)?.Door;

    /// <summary>The one instance for the member.</summary>
    public static readonly GoInlineArrayDoor Instance = new GoInlineArrayDoor<TArray, T>();

    private GoInlineArrayDoor()
    {
        // As [GoInlineArrayNamed<T>] does for a defined type or an array of arrays.
        if (s_element is null)
            GoTypeOps.Register(GoTypeOps<array<T>>.Instance);
    }

    // Made when asked for: a read of a field whose type is written out ([GoInlineArrayNamed<T>]) needs none, and a Native AOT
    // program may hold no code for an array<array<T>> that is made here.
    internal override Type GoArrayType => m_goArrayType ??= GoArrayTypeOf();

    private Type? m_goArrayType;

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = GoTypeRegistry.AotReflectOnlyJustification)]
    private static Type GoArrayTypeOf() => s_element is null ? typeof(array<T>) : typeof(array<>).MakeGenericType(s_element.GoArrayType);

    internal override object CopyOf(object member)
    {
        TArray value = (TArray)member;
        ReadOnlySpan<T> elements = MemoryMarshal.Cast<TArray, T>(new ReadOnlySpan<TArray>(in value));

        if (s_element is null)
            return new array<T>(elements);

        IArray copy = (IArray)GoReflect.ZeroValueOf(GoArrayType, GoReflect.DeclaredArrayDims(typeof(TArray)))!;

        for (int i = 0; i < elements.Length; i++)
            copy[i] = s_element.CopyOf(elements[i]);

        return copy;
    }

    internal override object CopyAs(GoArrayShape shape, object member)
    {
        TArray value = (TArray)member;
        ReadOnlySpan<T> elements = MemoryMarshal.Cast<TArray, T>(new ReadOnlySpan<TArray>(in value));

        if (s_element is null)
            return shape.ValueOver(new array<T>(elements));

        object[] rows = new object[elements.Length];

        for (int i = 0; i < rows.Length; i++)
            rows[i] = s_element.CopyAs(shape.ElementShape!, elements[i]);

        return shape.ValueOfElements(rows);
    }

    internal override object PointerTo(object fieldBox)
    {
        // The elements of a *[N][M]T are arrays, which golib holds as values of their own: each is a window on its row in the struct. A store
        // of a whole row, or of the whole array, copies into them (IGoValueAssign), as it does for every array of arrays.
        ж<array<T>> elements = ((ж<TArray>)fieldBox).ΔInlineArray<T>();

        return s_element is null ? elements : InlineRows.PointerAt(fieldBox, elements.NativeAddress, GoArrayType, () => WindowOver(fieldBox));
    }

    internal override object ElementsOf(object box) => ((ж<TArray>)box).ΔInlineArray<T>();

    internal override IArray WindowOver(object fieldBox)
    {
        ж<array<T>> elements = ((ж<TArray>)fieldBox).ΔInlineArray<T>();

        if (s_element is null)
            return elements.Value;

        IArray rows = (IArray)GoReflect.ZeroValueOf(GoArrayType, GoReflect.DeclaredArrayDims(typeof(TArray)))!;
        Array storage = rows.Source!;

        for (int i = 0; i < storage.Length; i++)
            storage.SetValue(s_element.WindowOver(elements.at<T>(i)), i);

        return rows;
    }

    internal override object WindowAs(GoArrayShape shape, object fieldBox)
    {
        ж<array<T>> elements = ((ж<TArray>)fieldBox).ΔInlineArray<T>();

        if (s_element is null)
            return shape.ValueOver(elements.Value);

        object[] rows = new object[Unsafe.SizeOf<TArray>() / Unsafe.SizeOf<T>()];

        for (int i = 0; i < rows.Length; i++)
            rows[i] = s_element.WindowAs(shape.ElementShape!, elements.at<T>(i));

        return shape.ValueOfElements(rows);
    }

    internal override object PointerAs(Type type, GoArrayShape shape, object fieldBox) =>
        InlineRows.PointerAt(fieldBox, ((ж<TArray>)fieldBox).ΔInlineArray<T>().NativeAddress, type, () => (IArray)WindowAs(shape, fieldBox));
}

// The pointers to arrays of arrays held inline that are alive, one for each place: `&x.m == &x.m` is true in Go, and golib tells pointers to arrays
// apart by the storage of their elements, which is made for the pointer here. Kept by the variable the struct is in, and only as long as a
// program has the pointer: it holds the struct still, so while it lives its address is its place.
internal static class InlineRows
{
    private static readonly ConditionalWeakTable<object, Dictionary<(nuint Address, Type Array), WeakReference<object>>> s_pointers = new();

    /// <summary>
    /// The pointer to an array of arrays held inline that an <c>unsafe.Pointer</c> names: <paramref name="address"/>, and what it
    /// <paramref name="carried"/>, or null where there is none of <paramref name="arrayType"/>, golib's type of it. The type does not say
    /// the lengths, so only a conversion that knows Go's asks.
    /// </summary>
    internal static object? At(object? carried, nuint address, Type arrayType)
    {
        INilPointer source;
        nuint number;

        switch (carried ?? PinnedRuns.PlaceOf(address))
        {
            case NativeBox<byte> moved when DerivedPlaces.TryNumber(moved, address, out source, out number):
                break;

            case INilPointer { IsNilPointer: false } pointer and IGoReflectBox { NativeAddress: 0 }:
                (source, number) = (pointer, pointer.PointerOrderToken);
                break;

            default:
                return null;
        }

        return ManagedPointerTokens.CarriedAt(source, number, out nuint offset) is { } root ? GoReflect.ResolveInlineRows(root, offset, arrayType) : null;
    }

    /// <summary>
    /// The pointer to an array of arrays of bytes, Go's <paramref name="lengths"/>, at <paramref name="address"/>, where no Go array has one: in a
    /// struct laid over other memory, or in C memory. <paramref name="carried"/> is what the <c>unsafe.Pointer</c> kept. Null where a pointer of
    /// the type was made the number from, which is the pointer, and where not all of the array's bytes are held still.
    /// <paramref name="heldEnd"/> is where the storage ends that what was carried holds still itself, or 0: a struct laid over part of a slice
    /// holds the slice's array, and the element it was made from holds nothing.
    /// </summary>
    internal static ж<T>? OverMemory<T>(nuint address, object? carried, ReadOnlySpan<long> lengths, nuint heldEnd = 0)
    {
        if (address == 0 || ManagedPointerTokens.NamesNoUserMemory(address) || GoArrayShape<T>.Of is not { } shape || shape.SizeOf(lengths) is not (var size and > 0))
            return null;

        object? known = ManagedPointerTokens.Resolve(address);

        if (known is ж<T>)
            return null;

        object? root = NativeDerivation.Kept(carried ?? PinnedRuns.SourceOf(address, out _) ?? known);

        if (NativeDerivation.HeldSource(root) is { } held
            ? held.TryHeldExtent(out nuint start, out nuint end) ? address < start || address > end || end - address < size : heldEnd < address + size
            : root is not null || known is not null && NativeDerivation.Kept(known) is not null)
        {
            return null;
        }

        return SharedArrayBox<T>.OfInlineRows(builtin.NativeArrayPointer<byte>(address, (nint)size, root), shape.RowsOverMemory(address, lengths, root));
    }

    internal static object PointerAt(object fieldBox, nuint address, Type arrayType, Func<IArray> rows)
    {
        object variable = (NativeDerivation.SourceOf(fieldBox) ?? (INilPointer)fieldBox).ReferentObject;
        Dictionary<(nuint, Type), WeakReference<object>> places = s_pointers.GetValue(variable, static _ => new());

        lock (places)
        {
            if (places.TryGetValue((address, arrayType), out WeakReference<object>? known) && known.TryGetTarget(out object? live))
                return live;

            IArray windows = rows();
            object pointer = ((GoTypeOps.ISharedArrayBoxes)GoTypeOps.Of(arrayType)).NewInlineRowsBox(fieldBox, windows)!;

            // The rows' places count from the matrix, also those of a slice of it, which knows the windows alone.
            HeldArrays.PlaceOfStart(windows.Source!, pointer);

            foreach ((var place, WeakReference<object> made) in places)
            {
                if (!made.TryGetTarget(out _))
                    places.Remove(place);
            }

            places[(address, arrayType)] = new WeakReference<object>(pointer);
            return pointer;
        }
    }
}
