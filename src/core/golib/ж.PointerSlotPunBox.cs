// ж.PointerSlotPunBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace go.golib;

// ---------------------------------------------------------------------------------------------
// A POINTER VARIABLE READ AS A POINTER TO ANOTHER NAME OF ITS POINTEE'S LAYOUT (2026-12-22, google.golang.org/protobuf).
//
// THE SITE. protobuf keeps an optional enum field as *E, `type E int32`, and reads, allocates and copies it as *int32:
//
//	func (p pointer) Int32Ptr() **int32 { return (**int32)(p.p) }
//
//	vp := p.Int32Ptr()
//	if *vp == nil { *vp = new(int32) }
//	**vp = int32(v)
//
// In Go the variable is one word and both types read it. Here it holds one object, a ж<E>, which is not a ж<int>, so the
// field cannot be aliased as a ж<ж<int>> and the conversion refused by name. Every proto2 message with an optional enum
// failed there, descriptor.proto's own messages among them.
//
// THE VIEW. Each access reads the pointer the variable holds now and answers it as a pointer of the other type over the
// SAME storage, the view the direct conversion `(*int32)(unsafe.Pointer(e))` builds; a view of a view is its root, so a
// pointer that came from an *int32 is that *int32 again. A store through the view converts the other way and stores in the
// variable.
//
// STORES COMMIT through OnHeaderStore, which the converter's HeaderStore calls (`*p.Int32Ptr() = q`), or at the view's
// next access. A store that is neither is not seen by the variable: the limit the header boxes have (SliceHeaderBox, L1),
// here without their refusal, since the next access can commit it. Only a variable that was itself changed after the
// store is refused by name, because which of the two came last is not known.
//
// SCOPE. Both pointees are reference-free, of one size, and may alias (ReinterpretAliasing.Holds): *E as *int32, not *int32
// as *int64 and not *MyString as *string.
//
// AOT SIZE. As InterfaceWordsBox: the number conversion of every ж<T> asks the non-generic PointerSlotPuns, which closes
// the box over the target only for a pair that applies. The target is always a ж<B>, a reference type, so Native AOT runs
// the one shared body, which s_factory keeps.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// The conversions' one door to <see cref="PointerSlotPunBox{TDst}"/>. It is not generic, so a conversion to a pointer of
/// any other pointee builds nothing of the box.
/// </summary>
internal static class PointerSlotPuns
{
    /// <summary>Makes the box over a pointer variable; implemented by the box itself, asked on an instance no constructor ran for.</summary>
    internal interface IFactory
    {
        /// <summary>The view of the variable <paramref name="slot"/> names.</summary>
        object Mint(object slot, IReinterpretSource target, IReinterpretSource source);
    }

    // The nil pointers of the two types, which answer the views of each; null for a pair that does not apply.
    private sealed record Pair(IFactory Factory, IReinterpretSource Target, IReinterpretSource Source);

    private static readonly ConcurrentDictionary<(Type Slot, Type Target), Pair?> s_pairs = new();

    /// <summary>
    /// The pointer variable <paramref name="slot"/> names (a box holding a <c>ж&lt;A&gt;</c>) as a pointer to
    /// <paramref name="target"/>, a <c>ж&lt;B&gt;</c>; null where the two pointees may not alias or either is not a pointer.
    /// </summary>
    internal static object? TryMint(Type target, object slot)
    {
        if (pointeeOf(target) is null || slot is not IReinterpretSource source || pointeeOf(source.PointeeType) is null ||
            slot is INilPointer { IsNilPointer: true })
        {
            return null;
        }

        return s_pairs.GetOrAdd((source.PointeeType, target), static key => pairOf(key.Slot, key.Target)) is { } pair
            ? pair.Factory.Mint(slot, pair.Target, pair.Source)
            : null;
    }

    private static Pair? pairOf(Type slot, Type target)
    {
        Type from = pointeeOf(slot)!, to = pointeeOf(target)!;

        if (from == to || !from.IsValueType || !to.IsValueType)
            return null;

        if (GoTypeOps.Of(from).NilBox() is not IReinterpretSource { PointeeContainsReferences: false } source ||
            GoTypeOps.Of(to).NilBox() is not IReinterpretSource { PointeeContainsReferences: false } dst || source.PointeeSize != dst.PointeeSize)
        {
            return null;
        }

        // Both ways, since the view both reads and stores.
        return ReinterpretAliasing.HoldsForRoot(source, to, dst.PointeeSize, dstRefs: false) &&
               ReinterpretAliasing.HoldsForRoot(dst, from, source.PointeeSize, dstRefs: false)
            ? new Pair(factoryOf(target), dst, source)
            : null;
    }

    // The B of exactly ж<B>, or null.
    private static Type? pointeeOf(Type type) =>
        type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>) ? type.GetGenericArguments()[0] : null;

    // Named so that Native AOT compiles the box's shared body.
    private static readonly IFactory s_factory = factory<ж<byte>>();

    private static IFactory factory<T>() => (IFactory)RuntimeHelpers.GetUninitializedObject(typeof(PointerSlotPunBox<T>));

    [UnconditionalSuppressMessage("Trimming", "IL2055", Justification = "PointerSlotPunBox<T> has no member requirements on T.")]
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = "No constructor runs: the instance only answers IFactory.")]
    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = GoTypeRegistry.AotReferenceTypeJustification)]
    private static IFactory factoryOf(Type target) =>
        target == typeof(ж<byte>) ? s_factory : (IFactory)RuntimeHelpers.GetUninitializedObject(typeof(PointerSlotPunBox<>).MakeGenericType(target));
}

/// <summary>
/// A pointer variable holding a <c>ж&lt;A&gt;</c> seen as one holding a <typeparamref name="TDst"/>, a <c>ж&lt;B&gt;</c>, A
/// and B two names of one reference-free layout.
/// </summary>
internal sealed class PointerSlotPunBox<TDst> : ж<TDst>, PointerSlotPuns.IFactory
{
    private readonly IGoReflectBox m_slot;
    private readonly IReinterpretSource m_target;   // the nil ж<B>: answers a ж<A> as a ж<B>
    private readonly IReinterpretSource m_source;   // the nil ж<A>: answers a ж<B> as a ж<A>

    private TDst m_value = default!;    // the view a caller holds by reference
    private TDst m_handedOut = default!;
    private object? m_held;             // the pointer the variable held when m_value was made

    private PointerSlotPunBox(IGoReflectBox slot, IReinterpretSource target, IReinterpretSource source)
    {
        m_slot = slot;
        m_target = target;
        m_source = source;
        AllocationCounter.Count();
    }

    object PointerSlotPuns.IFactory.Mint(object slot, IReinterpretSource target, IReinterpretSource source) =>
        new PointerSlotPunBox<TDst>((IGoReflectBox)slot, target, source);

    public override ref TDst Value
    {
        get
        {
            Synchronize();
            return ref m_value;
        }
    }

    public override ref TDst ValueSlot => ref Value;

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the pointer is made on demand, as the header boxes' values are.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The view is the pointer variable seen through another type, so it orders and compares as its box.</summary>
    public override nuint PointerOrderToken => ManagedPointerTokens.CurrentToken(m_slot);

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(m_slot);

    public override bool Equals(ж<TDst>? other) => other is PointerSlotPunBox<TDst> view && view.m_slot.Equals(m_slot);

    public override int GetHashCode() => m_slot.GetHashCode();

    /// <summary>Stores the pointer just stored through the view in the variable.</summary>
    public override void OnHeaderStore() => Synchronize();

    private void Synchronize()
    {
        object? now = m_slot.ReadBoxSlot();
        bool changed = !ReferenceEquals(now, m_held);

        if (!ReferenceEquals(m_value, m_handedOut))
        {
            if (changed)
                throw new PanicException($"a pointer stored through a {GoReflect.GoTypeName(typeof(TDst))} view of a pointer variable was not committed before the variable itself was assigned (go2cs)");

            now = viewed(m_source, m_value);

            if (!((IUntypedSlotAccess)m_slot).TryStoreThrough(now))
                throw new PanicException($"a {GoReflect.GoTypeName(typeof(TDst))} cannot be stored in the pointer variable it views (go2cs)");
        }
        else if (changed)
        {
            m_value = (TDst)viewed(m_target, now)!;
        }

        m_held = now;
        m_handedOut = m_value;
    }

    // The pointer as the other type; a nil one is the variable's null.
    private static object? viewed(IReinterpretSource type, object? pointer)
    {
        if (pointer is null or INilPointer { IsNilPointer: true })
            return null;

        return type.SizeEqualView(pointer) ??
            throw new PanicException($"a {GoReflect.GoTypeName(pointer.GetType())} cannot be read as a pointer to {GoReflect.GoTypeName(type.PointeeType)} (go2cs)");
    }
}
