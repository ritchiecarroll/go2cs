// ж.NilArrayBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;

namespace go;

/// <summary>
/// A pointer that carries the Go array dimensions of its STATIC pointee type: a nil pointer to an
/// array (<see cref="NilArrayBox{T}"/>), or a live box minted at a zero-value site whose pointee
/// holds arrays under a slice, map or channel (<see cref="ArrayDimsBox{T}"/>).
/// </summary>
/// <remarks>
/// NON-GENERIC on purpose: the reflection bridge reads the dims from an <c>object</c> it holds
/// without knowing the pointee type — <c>GoReflect.PointeeArrayDims</c> takes <c>object?</c> — so
/// a generic accessor on <c>ж&lt;T&gt;</c> would be unreachable from the one caller that needs it.
/// The dims are the flat cargo list abi's Elem rule consumes: a slice, map value, channel or
/// pointer hands it down unshifted, and only an array takes its head.
/// </remarks>
internal interface IGoArrayDimsPointer
{
    /// <summary>The Go array dimensions, outermost first.</summary>
    long[] Dims { get; }

    /// <summary>
    /// The Go array dimensions of the KEY of the map the pointer reaches through pointers alone, outermost
    /// first, or null. The flat <see cref="Dims"/> list follows a map's VALUE, so a key's lengths need their
    /// own slot: <c>(*map[[2]int32]bool)(nil)</c> carries <c>{2}</c> here and nothing in <see cref="Dims"/>.
    /// </summary>
    long[]? KeyDims { get; }
}

/// <summary>
/// A nil <see cref="StandardBox{T}"/> that carries the Go LENGTH of the array it points at.
/// </summary>
/// <typeparam name="T">Pointee type — always a golib <c>array&lt;E&gt;</c>.</typeparam>
/// <remarks>
/// <para>
/// A Go array's length is part of its TYPE, and it is the one part the managed emission cannot
/// carry: <c>[0]byte</c> and <c>[3]byte</c> both render as <c>array&lt;byte&gt;</c>. Everywhere the
/// reflection bridge needs that length it recovers it from a live source — a VALUE reveals its own
/// length (<c>GoReflect.ArrayDimsOfValue</c>), a struct FIELD from the declaring type's zero
/// instance, a func PARAMETER from <c>GoArrayDimsAttribute</c>. A NIL POINTER has none of those:
/// there is no pointee to measure, which <c>GoReflect.PointeeArrayDims</c> says in its own words,
/// and there is no attribute slot at an expression position. So the length has to ride the
/// CONSTRUCTION, and this is the value it rides on.
/// </para>
/// <para>
/// A SUBCLASS rather than a field on <see cref="ж{T}"/> or <see cref="StandardBox{T}"/>, and that
/// is a cost decision rather than a style one: instance state on a per-box base class is a
/// corpus-wide byte cost — eight bytes on EVERY pointer box, proportional to boxes allocated per
/// path. The Go 1.23.12 standard library contains THIRTEEN nil constructions of pointer-to-array
/// type (all of them in <c>_test.go</c>; zero in production code), so those thirteen pay for this
/// and nothing else does.
/// </para>
/// <para>
/// <see cref="StandardBox{T}"/> is unsealed for exactly this kind of extension (P-F5's resolution,
/// which <c>@unsafe.Pointer</c> already uses). This is NOT a fifth pointer KIND under the B1
/// per-kind split: it is a standard-kind nil that answers one extra question, and it inherits every
/// storage and identity property of the box it derives from.
/// </para>
/// </remarks>
internal sealed class NilArrayBox<T> : StandardBox<T>, IGoArrayDimsPointer
{
    private readonly long[] m_dims;
    private readonly long[]? m_keyDims;

    internal NilArrayBox(long[] dims, long[]? keyDims = null) : base(nil)
    {
        m_dims = dims;
        m_keyDims = keyDims;
    }

    /// <summary>The Go array dimensions, outermost first — <c>[4][8]byte</c> ⇒ <c>{4, 8}</c>.</summary>
    public long[] Dims => m_dims;

    /// <summary>The Go array dimensions of the reached map's key — <c>*map[[2]int32]bool</c> ⇒ <c>{2}</c>.</summary>
    public long[]? KeyDims => m_keyDims;

    private protected override nint PointeeArrayLength => m_dims is [var length, ..] ? (nint)length : -1;
}

/// <summary>
/// A live <see cref="StandardBox{T}"/> holding the ZERO value of a type whose arrays sit under a
/// slice, map or channel, carrying their Go lengths as a static-type fact.
/// </summary>
/// <typeparam name="T">Pointee type — a slice, map or channel (or a named one) with arrays on its element chain.</typeparam>
/// <remarks>
/// <para>
/// The zero value of <c>[][4]int32</c> is a nil slice, so <c>var s [][4]int32; reflect.TypeOf(&amp;s)</c>
/// has no element to measure and no record: <c>Elem().Elem().Len()</c> refused where Go reads 4, and
/// encoding/gob could not decode into <c>&amp;s</c> at all. The length is the variable's STATIC type, so
/// it rides the box the converter mints for that variable — <c>heap&lt;T&gt;(out ж&lt;T&gt;, params long[])</c>
/// and <c>@newOfDims&lt;T&gt;(params long[])</c>, emitted only where the pointee's element chain holds
/// an array (slice-array-addr-dims M2, COORD ruling 2026-12-07T07:20Z) — and stays right whatever
/// value the box later holds, because every value it can hold has that type.
/// </para>
/// <para>
/// A SUBCLASS for <see cref="NilArrayBox{T}"/>'s reason: instance state on the base box would cost
/// eight bytes on every pointer box corpus-wide. Only the stamped sites pay, one reference each.
/// A type whose box carries the view slot (<see cref="BoxShape{T}.Slotted"/>) keeps that box and no
/// stamp: the slot is a struct consumer's, and the stamp is emitted for container pointees.
/// </para>
/// </remarks>
internal sealed class ArrayDimsBox<T> : StandardBox<T>, IGoArrayDimsPointer
{
    private readonly long[] m_dims;
    private readonly long[]? m_keyDims;

    // By value, as StandardBox's constructor documents.
    internal ArrayDimsBox(T value, long[] dims, long[]? keyDims = null) : base(value)
    {
        m_dims = dims;
        m_keyDims = keyDims;
    }

    /// <summary>The Go array dimensions along the pointee's element chain, outermost first.</summary>
    public long[] Dims => m_dims;

    /// <summary>A map key's dims when reflect.New made the box (GoReflect.NewPointerBox); a zero-value site stamps none.</summary>
    public long[]? KeyDims => m_keyDims;
}

/// <summary>
/// Structural key for the per-<c>(T, dims)</c> intern table.
/// </summary>
/// <remarks>
/// The table is a static of the CLOSED GENERIC <c>ж&lt;T&gt;</c>, so <typeparamref name="T"/> is
/// already the outer half of the key and this carries only the dims. Equality is structural
/// because two <c>(*[3]byte)(nil)</c> expressions must yield the SAME instance — Go's typed nils
/// of one type compare equal, and the managed comparison at an <c>object</c> slot is reference
/// equality, which is the same reason <see cref="ж{T}.NilBox"/> is one canonical instance rather
/// than a fresh box per site.
/// </remarks>
internal readonly struct GoArrayDimsKey : IEquatable<GoArrayDimsKey>
{
    private readonly long[] m_dims;
    private readonly int m_hash;

    internal GoArrayDimsKey(long[] dims)
    {
        m_dims = dims;

        HashCode hash = new();

        foreach (long dim in dims)
            hash.Add(dim);

        m_hash = hash.ToHashCode();
    }

    internal long[] Dims => m_dims;

    public bool Equals(GoArrayDimsKey other)
    {
        if (ReferenceEquals(m_dims, other.m_dims))
            return true;

        if (m_dims is null || other.m_dims is null || m_dims.Length != other.m_dims.Length)
            return false;

        for (int i = 0; i < m_dims.Length; i++)
        {
            if (m_dims[i] != other.m_dims[i])
                return false;
        }

        return true;
    }

    public override bool Equals(object? obj)
    {
        return obj is GoArrayDimsKey other && Equals(other);
    }

    public override int GetHashCode()
    {
        return m_hash;
    }
}

public abstract partial class ж<T> : IGoArgLengthsCarrier
{
    /// <summary>
    /// The canonical typed nil instance for a pointer to a Go ARRAY, carrying the array's
    /// dimensions — what <c>(*[N]E)(nil)</c> is.
    /// </summary>
    /// <param name="dims">The Go array dimensions, outermost first.</param>
    /// <remarks>
    /// <para>
    /// The array analog of <c>channel&lt;T&gt;.SendOnly</c>: a nil VALUE that carries the part of
    /// its Go type the managed type cannot. Interned per <c>(T, dims)</c> rather than per
    /// <typeparamref name="T"/> alone, which is <see cref="NilBox"/>'s canonical-instance property
    /// widened by one axis and not a break of it — <c>*[3]byte</c> and <c>*[0]byte</c> are
    /// DIFFERENT Go types, so Go itself requires them to compare unequal, while two
    /// <c>(*[3]byte)(nil)</c> expressions must compare equal and do.
    /// </para>
    /// <para>
    /// Dimensions are <c>long</c>, matching <see cref="GoArrayDimsAttribute"/>'s deliberate 64-bit
    /// widening rather than <c>GoMapKeyDimsAttribute</c>'s un-widened form. A Go array length is
    /// Go's <c>int</c>, and the standard library uses the full range: <c>runtime/vdso_linux.go</c>
    /// declares <c>*[1&lt;&lt;50 - 1]byte</c>, Go's pointer-to-unbounded-array idiom. That
    /// declaration reaches the bridge as a FIELD today; it reaches THIS method the first time
    /// anyone writes it as a conversion, and a 32-bit carrier could not hold it.
    /// </para>
    /// </remarks>
    public static ж<T> NilBoxOfDims(params long[] dims)
    {
        // No dimensions is not this method's shape — it is the plain typed nil, and answering it
        // here rather than minting a dims-less NilArrayBox keeps ONE instance for that case.
        if (dims is not { Length: > 0 })
            return NilBox;

        return (ж<T>)GoBoxTables.NilArrayBoxes.GetOrAdd((typeof(T), new GoArrayDimsKey(dims)), static key => new NilArrayBox<T>(key.Item2.Dims));
    }

    /// <summary>
    /// The canonical typed nil for a pointer whose pointee reaches a MAP through pointers alone, carrying the
    /// Go array dimensions of that map's KEY and, as <see cref="NilBoxOfDims"/> does, every array along the
    /// pointee's element chain — what <c>(*map[[2]int32]bool)(nil)</c> is.
    /// </summary>
    /// <param name="keyDims">The key's Go array dimensions, outermost first.</param>
    /// <param name="dims">The element chain's Go array dimensions, outermost first (none for a scalar value).</param>
    /// <remarks>
    /// The flat dims list follows a map's value, so <c>map[[2]int32]bool</c> and <c>map[[3]int32]bool</c> had
    /// identical nils and <c>reflect.TypeFor[map[[2]int32]bool]().Key().Len()</c> refused. Interned per
    /// <c>(T, keyDims, dims)</c> for <see cref="NilBoxOfDims"/>'s reason: one Go type, one typed nil.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<T> NilBoxOfKeyDims(long[] keyDims, params long[] dims)
    {
        if (keyDims is not { Length: > 0 })
            return NilBoxOfDims(dims);

        return (ж<T>)GoBoxTables.NilKeyDimsBoxes.GetOrAdd((typeof(T), new GoArrayDimsKey(keyDims), new GoArrayDimsKey(dims ?? [])),
            static key => new NilArrayBox<T>(key.Item3.Dims, key.Item2.Dims));
    }

    /// <summary>
    /// The typed nil a generic body writes as <c>(*T)(nil)</c> for a type parameter whose argument's array lengths travel
    /// in a companion: the instance <c>(*X)(nil)</c> is at a concrete X, so <c>reflect.TypeFor[T]()</c> and
    /// <c>reflect.TypeOf((*T)(nil)).Elem()</c> name one type, and the type a value of X names.
    /// </summary>
    /// <typeparam name="TDims">The array-dims companion of <typeparamref name="T"/>.</typeparam>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<T> NilBoxOfArg<TDims>() where TDims : IGoArrayDims
    {
        return NilArgBox<TDims>.Value;
    }

    // One field per (T, companion), so a call costs a static read; the box itself is the interned one.
    private static class NilArgBox<TDims> where TDims : IGoArrayDims
    {
        internal static readonly ж<T> Value = NilBoxOfKeyDims(TypedNilOfExtensions.ArgLengths<TDims>.Key, TypedNilOfExtensions.ArgLengths<TDims>.Chain);
    }

    object IGoArgLengthsCarrier.WithArgLengths(long[] keyDims, long[] dims) => TypedNilOfExtensions.PointerWithArgLengths(this, keyDims, dims);
}
