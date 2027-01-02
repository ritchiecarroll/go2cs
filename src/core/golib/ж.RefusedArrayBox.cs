// ж.RefusedArrayBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using go.golib;

namespace go;

/// <summary>
/// A pointer to arrays converted to a pointer to arrays of another length, where the elements cannot be shared: Go's
/// <c>(*[3][2]byte)(unsafe.Pointer(&amp;k))</c> with <c>k</c> a <c>[2][3]byte</c>, <c>(*[6]byte)(unsafe.Pointer(&amp;k))</c> or
/// <c>(*[6]byte)(unsafe.Pointer(&amp;k[0][0]))</c>, and
/// <c>(*[][2]byte)(unsafe.Pointer(&amp;s))</c> with <c>s</c> a <c>[][3]byte</c>.
/// </summary>
/// <remarks>
/// Go's arrays inside an array lie end to end, so one block of bytes is a <c>[2][3]byte</c> or a <c>[3][2]byte</c>. Here
/// each inner array has storage of its own, and nothing can read several of them as one. The two types are one C# type, so
/// the conversion answered the source's own pointer, and every read used the source's lengths with no error.
/// <para>
/// The pointer is the source pointer read as another type, as <see cref="SharedArrayBox{T}"/> is: its number and token are
/// the source's, and converting it back answers the source. Two of them are equal, by <c>==</c>, in an interface and as a map
/// key, where their first bytes are one place and their types one type, so it keeps the lengths of its type. Only a read or
/// a write through it is refused, by a plain panic and not a <c>runtime.Error</c>, since Go does not panic there.
/// </para>
/// </remarks>
internal sealed class RefusedArrayBox<T> : ж<T>, IGoReflectBox, IReinterpretView, IPointerNumberForwarder
{
    // The pointer converted: the first box of the chain that is not itself a conversion.
    private readonly object m_source;

    // Whether the source is a native box: pinned Go storage of another type, which holds no array<E> to read.
    private readonly bool m_overNative;

    // Go's lengths of the array type pointed at, outermost first; empty where the C# type says them, or for a slice.
    private readonly long[] m_lengths;

    internal RefusedArrayBox(object source, params ReadOnlySpan<long> lengths)
        : base(isNull: false)
    {
        m_lengths = lengths.ToArray();
        m_overNative = source is IGoReflectBox { NativeAddress: not 0 };
        m_source = ReinterpretAliasing.UltimateRoot(source);

        AllocationCounter.Count();
    }

    private PanicException Refusal() => m_overNative ?
        RuntimeErrorPanic.NativeArrayViewWithoutElementStorage(typeof(T)) :
        new PanicException((@string)($"go2cs: a pointer to {SourceType()} converted to a pointer to arrays of another length: " +
            "each array inside an array has storage of its own, which cannot be read or written at another length"));

    private string SourceType() =>
        GoReflect.boxPointeeType(m_source.GetType()) is { } pointee
            ? GoReflect.GoTypeName(pointee, GoReflect.PointeeArrayDims(m_source))
            : GoReflect.GoTypeName(typeof(T));

    /// <inheritdoc/>
    public override ref T Value => throw Refusal();

    /// <inheritdoc/>
    public override ref T ValueSlot => throw Refusal();

    object? IReinterpretView.ReinterpretRoot => m_source;

    // Answers as every box does, without reading Value.
    SharedElements? IGoReflectBox.ShareArrayElements() => null;

    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    private protected override bool NumberIsItsPlace => m_source is IFieldHolder { NumberIsItsPlace: true };

    private protected override nuint registerPlace() => ((INilPointer)m_source).Number();

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <inheritdoc/>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    /// <inheritdoc/>
    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    /// <inheritdoc/>
    // A pointer of the same Go type to the same place cannot be read either, so only another of these is equal.
    public override bool Equals(ж<T>? other) =>
        ReferenceEquals(this, other) ||
        other is RefusedArrayBox<T> refused && Place == refused.Place && m_lengths.AsSpan().SequenceEqual(refused.m_lengths);

    /// <inheritdoc/>
    public override int GetHashCode() => Place.GetHashCode();

    private protected override nint PointeeArrayLength => m_lengths.Length == 0 ? -1 : (nint)m_lengths[0];

    // The order token of the first element that is no array: of k[0][0] for &k, &k[0] and &k[0][0] alike.
    private nuint Place
    {
        get
        {
            if ((m_source as IGoReflectBox)?.ShareArrayElements() is not { Backing: { } backing } elements)
                return ((INilPointer)m_source).PointerOrderToken;

            if (elements.Length == 0 || backing.GetValue(elements.Low) is not IArray { IsMemoryWindow: false, Source: not null } array)
                return ((IArrayPointer)m_source).ArrayToken is var token and not 0 ? token : ((INilPointer)m_source).PointerOrderToken;

            while (array.Length > 0 && array[0] is IArray { Source: not null } first)
                array = first;

            return array.ElementToken(array.Source, array.WindowLow);
        }
    }
}

/// <summary>What the conversions to a pointer to an array of another length ask of the pointer converted.</summary>
internal static class ArrayLengths
{
    /// <summary>
    /// The elements of the pointer the chain of conversions ending at <paramref name="box"/> started at, or
    /// <paramref name="own"/>, box's, where that one is no array of them: an earlier conversion may have cut box shorter.
    /// </summary>
    internal static SharedElements Whole(object box, in SharedElements own, out object root)
    {
        root = ReinterpretAliasing.UltimateRoot(box);

        return !ReferenceEquals(root, box) && (root as IGoReflectBox)?.ShareArrayElements() is { } first &&
               ReferenceEquals(first.Backing, own.Backing) && first.Low == own.Low ? first : own;
    }

    /// <summary>
    /// Whether the arrays inside have the lengths Go's target type gives them, outermost first. One never given storage
    /// does not say, and is no reason to refuse.
    /// </summary>
    internal static bool InnerAre(in SharedElements elements, ReadOnlySpan<long> lengths) =>
        lengths.Length == 0 || elements.Length == 0 || areLengths(elements.Backing!.GetValue(elements.Low), lengths);

    private static bool areLengths(object? element, ReadOnlySpan<long> lengths) =>
        element is not IArray array || !array.IsMemoryWindow && array.Source is null ||
        array.Length == lengths[0] && (lengths.Length == 1 || array.Length == 0 || areLengths(array[0], lengths[1..]));

    /// <summary>
    /// Go's <c>(*G)(p)</c> with <c>type G [16]byte</c> and p from a pointer to a longer array of the same elements,
    /// <c>k [32]byte</c>: <paramref name="box"/> as a pointer to its first 16, or null where that is not the conversion.
    /// </summary>
    internal static ж<T>? DefinedView<T>(IGoReflectBox box)
    {
        if (GoArrayShape<T>.Of is not { DeclaredLength: var length and >= 0 } shape || box.ShareArrayElements() is not { Backing: { } backing } own ||
            backing.GetType().GetElementType() != shape.Element)
        {
            return null;
        }

        SharedElements whole = Whole(box, own, out object root);

        if (whole.Length < length)
            return null;

        if (!InnerAre(whole, Array.ConvertAll(GoReflect.DeclaredArrayDims(typeof(T)) ?? [], static dim => (long)dim).AsSpan() is { Length: > 1 } dims ? dims[1..] : default))
            return new RefusedArrayBox<T>(root);

        return root as ж<T> ?? SharedArrayBox<T>.TryOver(root, whole with { Length = (int)length });
    }
}
