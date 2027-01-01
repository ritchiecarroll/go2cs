// IGoArrayStorage.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// A Go array type's C# form, <c>array&lt;E&gt;</c> or the generated struct of a type defined over an array, and how to
/// go between it and the <c>array&lt;E&gt;</c> over the same elements without copying one.
/// </summary>
/// <remarks>
/// Go's <c>(*[3]int)(&amp;b)</c>, with <c>type arr [3]int</c> and <c>b</c> an <c>arr</c>, is <c>&amp;b</c> read as another
/// type. The two C# forms have different layouts (the generated struct is one reference), so one slot cannot be read as
/// both, but both hold their elements by reference, so a value of one can share the elements of the other.
/// <see cref="SharedArrayBox{T}"/> is the pointer made of that. Implemented explicitly and through static members, so it
/// adds no member a Go method name could meet.
/// </remarks>
/// <typeparam name="TSelf">The implementing array type.</typeparam>
/// <typeparam name="E">The element type.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoArrayStorage<TSelf, E> : IGoArrayStorage where TSelf : struct, IGoArrayStorage<TSelf, E>
{
    /// <summary>
    /// The array over the elements of <paramref name="self"/>, giving it its zero elements first where it has none yet:
    /// by reference, because those must land in the caller's own storage.
    /// </summary>
    static abstract array<E> ElementsOf(ref TSelf self);

    /// <summary>A value of this type over the elements of <paramref name="elements"/>.</summary>
    static abstract TSelf FromElements(array<E> elements);

    object IGoArrayStorage.Shape => GoArrayShape<TSelf, E>.Instance;
}

/// <summary>The non-generic face of <see cref="IGoArrayStorage{TSelf, E}"/>, asked once per type.</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoArrayStorage
{
    /// <summary>The implementing type's <c>GoArrayShape&lt;TSelf&gt;</c>.</summary>
    object Shape { get; }
}

/// <summary>
/// <see cref="IGoArrayStorage{TSelf, E}"/>'s two operations for code that knows the element type only as a type
/// argument: a type defined over a defined array type asks its underlying type through it.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoArrayStorage
{
    /// <inheritdoc cref="IGoArrayStorage{TSelf, E}.ElementsOf"/>
    public static array<E> ElementsOf<T, E>(ref T value) where T : struct, IGoArrayStorage<T, E> => T.ElementsOf(ref value);

    /// <inheritdoc cref="IGoArrayStorage{TSelf, E}.FromElements"/>
    public static T FromElements<T, E>(array<E> elements) where T : struct, IGoArrayStorage<T, E> => T.FromElements(elements);
}

/// <summary>What is asked of an array whose type is known only as an interface.</summary>
internal abstract class GoArrayShape
{
    // Whether value, of this shape's type, has its elements in memory of another kind (ArrayMemory.cs).
    internal abstract bool IsMemoryWindow(object value);

    // GoArrayShape<T>.PointerToMemory of a boxed value.
    internal abstract object? PointerToMemoryOf(object value);

    // The shape of the elements, when they are arrays too.
    internal abstract GoArrayShape? ElementShape { get; }

    // The value of this type over elements, a boxed golib array of the same elements.
    internal abstract object ValueOver(object elements);

    // The value of this type with these elements, each of this type's element type.
    internal abstract object ValueOfElements(object[] elements);
}

/// <summary>
/// The same operations with the element type hidden, so a pointer conversion that knows only the two array types can
/// pass one's elements to the other. <see cref="Of"/> is null for a type that is not an array.
/// </summary>
internal abstract class GoArrayShape<T> : GoArrayShape
{
    internal static readonly GoArrayShape<T>? Of = default(T) is IGoArrayStorage storage ? (GoArrayShape<T>)storage.Shape : null;

    internal abstract Type Element { get; }

    // The declared length of a type defined over an array; -1 for array<E>, whose C# type does not say it.
    internal abstract nint DeclaredLength { get; }

    internal abstract SharedElements Share(ref T value);

    internal abstract T FromElements(in SharedElements elements);

    // Whether an element is bytes, so that memory of another kind can hold the array (ArrayMemory.cs).
    internal abstract bool FitsMemory { get; }

    // A value over the DeclaredLength elements at address, which root keeps where it is.
    internal abstract T OverMemory(nuint address, object? root);

    // The array of arrays at address, in memory that root keeps where it is: each of its arrays is a window on that memory. Go's lengths, outermost first.
    internal abstract T RowsOverMemory(nuint address, ReadOnlySpan<long> lengths, object? root);

    // The bytes that Go's array of these lengths has, or 0 where its last element is not bytes.
    internal abstract nuint SizeOf(ReadOnlySpan<long> lengths);

    // The pointer to value's elements where they lie in memory of another kind, else null.
    internal abstract ж<T>? PointerToMemory(ref T value);

    /// <summary>
    /// The Go value of an array held inline, from <paramref name="copy"/>, a boxed golib array of its elements that names none
    /// of the defined types in it (<see cref="GoInlineArrayNamedAttribute"/>).
    /// </summary>
    internal abstract T Named(object copy);

    /// <summary>The pointer to this type from <paramref name="pointer"/>, a pointer to golib's array of the same elements.</summary>
    internal abstract ж<T> NamedPointer(object pointer);

    /// <summary>A slice of all the elements of <paramref name="value"/>, which shares them.</summary>
    internal abstract IArray Window(ref T value);

    // Puts back made, a value over memory, where value has been replaced whole: the elements it was given go to the memory.
    internal abstract void Settle(ref T value, in T made);
}

// An array<E>'s own three fields, with E known only to the two shapes that write and read it.
internal readonly record struct SharedElements(Array? Backing, int Low, int Length);

internal sealed class GoArrayShape<T, E> : GoArrayShape<T> where T : struct, IGoArrayStorage<T, E>
{
    internal static readonly GoArrayShape<T, E> Instance = new();

    internal override Type Element => typeof(E);

    internal override GoArrayShape? ElementShape => GoArrayShape<E>.Of;

    internal override nint DeclaredLength { get; } = measureLength();

    internal override bool IsMemoryWindow(object value)
    {
        T held = (T)value;
        return T.ElementsOf(ref held).IsMemoryWindow;
    }

    internal override SharedElements Share(ref T value) => T.ElementsOf(ref value).Share();

    internal override T FromElements(in SharedElements elements) => T.FromElements(array<E>.OverShared(elements));

    internal override bool FitsMemory => !RuntimeHelpers.IsReferenceOrContainsReferences<E>();

    internal override T OverMemory(nuint address, object? root) => T.FromElements(array<E>.OverMemory(address, (int)DeclaredLength, root));

    // Go's length of this array: lengths' first, or, where those end, what the type declares; -1 where neither says it.
    private long LengthIn(ref ReadOnlySpan<long> lengths)
    {
        if (lengths.IsEmpty)
            return DeclaredLength;

        long length = lengths[0];
        lengths = lengths[1..];
        return length;
    }

    internal override nuint SizeOf(ReadOnlySpan<long> lengths)
    {
        long length = LengthIn(ref lengths);

        return length < 0 ? 0 : (nuint)length * (GoArrayShape<E>.Of is { } row ? row.SizeOf(lengths) : FitsMemory ? (nuint)Unsafe.SizeOf<E>() : 0);
    }

    internal override T RowsOverMemory(nuint address, ReadOnlySpan<long> lengths, object? root)
    {
        long length = LengthIn(ref lengths);

        if (GoArrayShape<E>.Of is not { } row)
            return T.FromElements(array<E>.OverMemory(address, (int)length, root));

        E[] rows = AllocationCounter.NewArray<E>((nint)length);
        nuint size = row.SizeOf(lengths);

        for (int i = 0; i < rows.Length; i++)
            rows[i] = row.RowsOverMemory(address + (nuint)i * size, lengths, root);

        return T.FromElements(new array<E>(rows));
    }

    internal override object? PointerToMemoryOf(object value)
    {
        T held = (T)value;
        return PointerToMemory(ref held);
    }

    internal override ж<T>? PointerToMemory(ref T value)
    {
        array<E> elements = T.ElementsOf(ref value);

        if (!elements.IsMemoryWindow)
            return null;

        return typeof(T) == typeof(array<E>)
            ? (ж<T>)(object)builtin.NativeArrayPointer<E>(elements.MemoryAddress, elements.Length, elements.MemoryRoot)
            : new NativeBox<T>(elements.MemoryAddress, retainedSource: elements.MemoryRoot);
    }

    internal override T Named(object copy)
    {
        if (copy is array<E> elements)
            return T.FromElements(elements);

        // The elements are arrays that have names of their own, or hold ones that do.
        IArray source = (IArray)copy;
        E[] named = AllocationCounter.NewArray<E>(source.Length);

        for (int i = 0; i < named.Length; i++)
            named[i] = GoArrayShape<E>.Of!.Named(source[i]!);

        return T.FromElements(new array<E>(named));
    }

    internal override object ValueOver(object elements) => T.FromElements((array<E>)elements);

    internal override object ValueOfElements(object[] elements)
    {
        E[] held = AllocationCounter.NewArray<E>(elements.Length);

        for (int i = 0; i < held.Length; i++)
            held[i] = (E)elements[i];

        return T.FromElements(new array<E>(held));
    }

    internal override ж<T> NamedPointer(object pointer) => ((ж<array<E>>)pointer).Reinterpret<array<E>, T>();

    internal override IArray Window(ref T value)
    {
        array<E> elements = T.ElementsOf(ref value);
        return (IArray)((IGoReflectSequence)elements).ReflectWindow(0, elements.Length);
    }

    internal override void Settle(ref T value, in T made)
    {
        T memory = made;
        array<E> given = T.ElementsOf(ref value), own = T.ElementsOf(ref memory);

        if (given.IsSameWindow(own))
            return;

        value = made;
        given.ToSpan().CopyTo(own.ToSpan());
    }

    private static nint measureLength()
    {
        if (typeof(T) == typeof(array<E>))
            return -1;

        T zero = default;
        return T.ElementsOf(ref zero).Length;
    }
}

// Whether T and TDst are two array types over one element type, so a *T converts to a *TDst that shares its elements.
// A static readonly per pair, so the JIT removes the arm from every other reinterpret.
internal static class SharedArrayPair<T, TDst>
{
    internal static readonly bool Applies =
        typeof(T) != typeof(TDst) && GoArrayShape<T>.Of is { } source && GoArrayShape<TDst>.Of is { } destination &&
        source.Element == destination.Element;
}
