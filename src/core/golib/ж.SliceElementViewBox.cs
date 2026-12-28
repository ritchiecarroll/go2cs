// ж.SliceElementViewBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// A slice variable read as a slice of elements of ANOTHER SIZE, <c>*(*[]byte)(unsafe.Pointer(&amp;runes))</c> with a
/// <c>[]rune</c>. Go reads the same three words: the same array, and the same len and cap, which now count bytes. fzf keeps
/// the runes of a line in a <c>[]byte</c> field this way, cuts them there, and reads them back as runes.
/// </summary>
/// <remarks>
/// <para>
/// The slice made here has the variable's own backing array under the other element type, as two slice types of one element
/// size have (<see cref="slice{T}.AliasOfElement{TSrc}"/>). An access to it is scaled by the static element type and checked
/// against the array's own count. So it stays inside the array as long as the array's real elements are no smaller than
/// the ones read, and that is checked on each read of the slice: smaller elements always pass, and larger ones only where the
/// array was made with them, which is the way back. Only elements without references are served.
/// </para>
/// <para>
/// golib counts the place of element 0 in elements, so a slice that does not start with its array is moved to the element
/// at the same byte. Where there is none, or where the count would then pass the array's, it is refused by name; so are native
/// memory and a slice of bytes read as wider elements, where Go reads what follows it.
/// </para>
/// <para>
/// READ, never stored. The converter writes the read <c>*(*[]byte)(p)</c> as <c>~p</c>, which <see cref="Read"/> answers,
/// and an element of it, <c>(*p)[i]</c> on the conversion itself, through <see cref="Value"/>, a copy of the same slice.
/// Every other use, such as <c>*p</c> on a pointer kept in a variable, is through <see cref="ValueSlot"/>, which may be a
/// store, so that is refused by name: a []byte kept in a []rune variable would let the variable's own reads pass the array's end, and a slice that does not
/// start with its array has another place in the variable's elements. A store to an ELEMENT of the slice read reaches the
/// array, as in Go.
/// </para>
/// </remarks>
internal sealed class SliceElementViewBox<TDst> : ж<TDst>, IReinterpretView, IPointerNumberForwarder
{
    private static readonly SliceElements.Facts? s_to = SliceElements.Of(typeof(TDst));

    /// <summary>Whether <typeparamref name="TDst"/> is a slice of elements this view serves.</summary>
    internal static bool IsTarget => s_to is not null;

    /// <summary>
    /// The pointer to <paramref name="source"/>'s slice variable as a <typeparamref name="TDst"/>, or null where the two are
    /// not slices of plain elements of two sizes.
    /// </summary>
    internal static ж<TDst>? TryMint(object? source)
    {
        if (s_to is null || source is not IGoReflectBox { IsNilPointer: false, NativeAddress: 0 })
            return null;

        // The pointer made by a conversion is to the variable the first one was to.
        if (source is IReinterpretView { ReinterpretRoot: not null })
            source = ReinterpretAliasing.UltimateRoot(source);

        return source is IReinterpretSource from && SliceElements.Of(from.PointeeType) is { } facts && facts.Size != s_to.Size
            ? new SliceElementViewBox<TDst>(from, facts)
            : null;
    }

    private readonly IReinterpretSource m_source;
    private readonly SliceElements.Facts m_from;
    private TDst m_value = default!;

    private SliceElementViewBox(IReinterpretSource source, SliceElements.Facts from)
    {
        (m_source, m_from) = (source, from);
        AllocationCounter.Count();
    }

    /// <summary>The slice the variable's words are as a <typeparamref name="TDst"/>, <c>*p</c>.</summary>
    internal TDst Read()
    {
        if (!slice<byte>.TryReadElementsAs(Unsafe.As<byte, slice<byte>>(ref m_source.RawSlot), m_from.Size, s_to!.Size, s_to.Element, out slice<byte> view))
            throw new PanicException($"go2cs: this {GoReflect.GoTypeName(m_source.PointeeType)} cannot be read as a {GoReflect.GoTypeName(typeof(TDst))}: its elements have another size, and its array does not hold whole ones at its place");

        return Unsafe.As<slice<byte>, TDst>(ref view);
    }

    public override ref TDst Value
    {
        get
        {
            m_value = Read();
            return ref m_value;
        }
    }

    public override ref TDst ValueSlot =>
        throw new PanicException($"go2cs: a {GoReflect.GoTypeName(m_source.PointeeType)} variable was used through a *{GoReflect.GoTypeName(typeof(TDst))}, whose elements have another size: read it where it is converted, `s := *(*{GoReflect.GoTypeName(typeof(TDst))})(unsafe.Pointer(&v))`; a store through it is not supported");

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The slice variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    private protected override object? ViewSource => m_source;

    private protected override object CopyOver(object? source, nuint address) => new SliceElementViewBox<TDst>((IReinterpretSource)source!, m_from);

    // Its number is the variable's.
    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    // Converted back to a pointer to the variable's type, it is the variable's own.
    object? IReinterpretView.ReinterpretRoot => m_source;

    public override bool Equals(ж<TDst>? other) => other is SliceElementViewBox<TDst> view && view.m_source.Equals(m_source);

    public override int GetHashCode() => m_source.GetHashCode();
}

/// <summary>The slice types whose elements <see cref="SliceElementViewBox{TDst}"/> reads: plain values, without references.</summary>
internal static class SliceElements
{
    /// <summary>The C# element type of a slice, and its size.</summary>
    internal sealed record Facts(Type Element, int Size);

    private static readonly ConcurrentDictionary<Type, Facts?> s_facts = new();

    /// <summary>What <paramref name="type"/>, a slice type or one defined over it, has for elements; null for every other type.</summary>
    internal static Facts? Of(Type type) => s_facts.GetOrAdd(type, static type =>
    {
        // A defined slice type is served where its struct is the one slice, so that the two have one layout.
        if (!type.IsValueType || type.IsPrimitive || GoReflect.SliceTypeUnder(type) is not { } under || ReinterpretAliasing.SoleField(type) != under)
            return null;

        Type element = under.GetGenericArguments()[0];

        return element.IsValueType && !NativeStructMarshal.ContainsReferences(element) && !GoZeroSizeFacts.Classify(element)
            ? new Facts(element, SizeOf(element))
            : null;
    });

    private static readonly ConcurrentDictionary<Type, int> s_sizes = new();

    internal static int SizeOf(Type element) => s_sizes.GetOrAdd(element, static element => RuntimeHelpers.SizeOf(element.TypeHandle));
}
