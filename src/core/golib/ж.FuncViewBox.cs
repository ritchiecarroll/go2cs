// ж.FuncViewBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// A func variable read as a func of ANOTHER type, <c>*(*func(int) uintptr)(unsafe.Pointer(&amp;f))</c> with an
/// <c>f func(uint64) uintptr</c>. In Go a func value is one word, and the call passes the same registers whichever type names
/// it. haxmap gives a generic map its hash function this way, one for each size of key.
/// </summary>
/// <remarks>
/// A read answers the func the variable holds now, as a func of the pointer's type that converts each parameter and result
/// (<see cref="GoFuncViews"/>). A store through the pointer reaches the variable the other way round, by
/// <see cref="OnHeaderStore"/>, which the converter calls after it (headerStore.go); a store that says nothing is refused by
/// name at the next access.
/// </remarks>
internal sealed class FuncViewBox<TDst> : ж<TDst>, IReinterpretView, IPointerNumberForwarder
{
    /// <summary>Whether <typeparamref name="TDst"/> is a func type.</summary>
    internal static readonly bool IsTarget = typeof(Delegate).IsAssignableFrom(typeof(TDst));

    /// <summary>The pointer to <paramref name="source"/>'s func variable as a <typeparamref name="TDst"/>, or null where it is none.</summary>
    internal static ж<TDst>? TryMint(object? source)
    {
        if (!IsTarget || source is not IGoReflectBox { IsNilPointer: false, NativeAddress: 0 })
            return null;

        // The pointer made by a conversion is to the variable the first one was to.
        if (source is IReinterpretView { ReinterpretRoot: not null })
            source = ReinterpretAliasing.UltimateRoot(source);

        return source is IReinterpretSource from && typeof(Delegate).IsAssignableFrom(from.PointeeType) ? new FuncViewBox<TDst>(from) : null;
    }

    private readonly IReinterpretSource m_source;
    private TDst? m_value;
    private TDst? m_handedOut;
    private Delegate? m_over;   // what the variable held when m_value was made

    private FuncViewBox(IReinterpretSource source)
    {
        m_source = source;
        AllocationCounter.Count();
    }

    private ref Delegate? Variable => ref Unsafe.As<byte, Delegate?>(ref m_source.RawSlot);

    public override ref TDst Value => ref ValueSlot;

    public override ref TDst ValueSlot
    {
        get
        {
            // Goroutines may read one pointer together.
            lock (m_source)
            {
                if (!ReferenceEquals(m_value, m_handedOut))
                    throw new PanicException($"go2cs: a {GoReflect.GoTypeName(m_source.PointeeType)} variable was stored to through a *{GoReflect.GoTypeName(typeof(TDst))} in a form that does not reach it; store to the variable itself");

                Delegate? held = Variable;

                if (!ReferenceEquals(held, m_over))
                {
                    m_handedOut = m_value = (TDst?)(object?)GoFuncViews.As(held, typeof(TDst));
                    m_over = held;
                }

                return ref m_value!;
            }
        }
    }

    public override void OnHeaderStore()
    {
        lock (m_source)
        {
            Variable = m_over = GoFuncViews.As((Delegate?)(object?)m_value, m_source.PointeeType);
            m_handedOut = m_value;
        }
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The func variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    private protected override object? ViewSource => m_source;

    private protected override object CopyOver(object? source, nuint address) => new FuncViewBox<TDst>((IReinterpretSource)source!);

    // Its number is the variable's.
    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    // Converted back to a pointer to the variable's type, it is the variable's own.
    object? IReinterpretView.ReinterpretRoot => m_source;

    public override bool Equals(ж<TDst>? other) => other is FuncViewBox<TDst> view && view.m_source.Equals(m_source);

    public override int GetHashCode() => m_source.GetHashCode();
}
