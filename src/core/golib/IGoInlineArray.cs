// IGoInlineArray.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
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

    /// <summary>Go's <c>&amp;x.f</c>, a <c>*[N]T</c>, from the pointer to the field in its struct.</summary>
    internal abstract object PointerTo(object fieldBox);

    /// <summary>
    /// The pointer that converted code reaches an element through, <c>Ꮡx.of(X.Ꮡf).ΔInlineArray&lt;E&gt;()</c>: E is the member's own
    /// element type, an inline array where the array holds arrays.
    /// </summary>
    internal abstract object ElementsOf(object box);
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

    private GoInlineArrayDoor() {}

    internal override Type GoArrayType { get; } = GoArrayTypeOf();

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

    internal override object PointerTo(object fieldBox)
    {
        if (s_element is not null)
            throw new PanicException($"go2cs: reflect: the address of a {GoReflect.GoTypeName(typeof(TArray))} held in its struct is not supported: its elements are arrays held there too");

        return ElementsOf(fieldBox);
    }

    internal override object ElementsOf(object box) => ((ж<TArray>)box).ΔInlineArray<T>();
}
