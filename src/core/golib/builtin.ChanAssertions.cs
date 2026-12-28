// builtin.ChanAssertions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;
using go.golib;

namespace go;

// Type assertion to an UNNAMED channel type: `x.(<-chan T)`, `c, ok := x.(chan T)`, emitted as
// `x._ᶜʰ<channel<T>>(GoChanDir.Recv)` and `x._ᶜʰ<channel<T>>(ᐧ, GoChanDir.Both)` (ᶜʰ marks a channel, as ᶠ marks a func).
//
// Go's chan T, <-chan T and chan<- T are three dynamic types, and go2cs emits all three as one channel<T> with the
// direction carried on the value (GoChanDir, ChanCargo). The general `_<T>` matches the managed type alone, so it
// answered true for every direction. These forms match it, then the direction: one GoChanDir when the target's
// element is not a channel (the value's chain is then no longer than one), the whole chain, outermost first, when it
// is (`chan (<-chan int)` against `chan chan int`). A DEFINED channel type is its own managed type and keeps `_<T>`.
//
// A channel whose element holds an unnamed array states that array's lengths as well (`<-chan [2]int` is
// `x._ᶜʰ<channel<array<nint>>>([GoChanDir.Recv], dims: [2])`): neither fact is in the managed type, and Go compares both.
// The lengths follow the rule of the sized assertions (builtin.SizedAssertions.cs, GoReflect.AssertedDimsAgree).
public static partial class builtin
{
    /// <summary>Type asserts <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction <paramref name="direction"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<T>(this object target, GoChanDir direction) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasHead(value.Cargo, direction))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), [direction]);
    }

    /// <summary>Type asserts <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction chain <paramref name="directions"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<T>(this object target, params GoChanDir[] directions) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), directions);
    }

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as the
    /// unnamed channel type <typeparamref name="T"/> of direction <paramref name="direction"/>; a failure names the source.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<TSource, T>(this TSource target, GoChanDir direction) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasHead(value.Cargo, direction))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), [direction]);
    }

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as the
    /// unnamed channel type <typeparamref name="T"/> of direction chain <paramref name="directions"/>; a failure names the source.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<TSource, T>(this TSource target, params GoChanDir[] directions) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), directions);
    }

    /// <summary>Attempts type assert of <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction <paramref name="direction"/>.</summary>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for the tuple result, <see cref="ꟷ"/>.</param>
    /// <param name="direction">The asserted type's direction.</param>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static (T, bool) _ᶜʰ<T>(this object target, bool _, GoChanDir direction) where T : struct, IChannel =>
        TryChanAssert(target, out T value) && ChanCargo.HasHead(value.Cargo, direction) ? (value, true) : (default, false);

    /// <summary>Attempts type assert of <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction chain <paramref name="directions"/>.</summary>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for the tuple result, <see cref="ꟷ"/>.</param>
    /// <param name="directions">The asserted type's direction chain, outermost first.</param>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static (T, bool) _ᶜʰ<T>(this object target, bool _, params GoChanDir[] directions) where T : struct, IChannel =>
        TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions) ? (value, true) : (default, false);

    /// <summary>
    /// Type asserts <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction chain
    /// <paramref name="directions"/>, whose element has the array lengths <paramref name="dims"/> and <paramref name="keyDims"/>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<T>(this object target, ReadOnlySpan<GoChanDir> directions, ReadOnlySpan<nint> dims = default, ReadOnlySpan<nint> keyDims = default) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions) && GoReflect.AssertedDimsAgree(value, dims, keyDims))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());
    }

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as the unnamed channel type <typeparamref name="T"/> of direction chain
    /// <paramref name="directions"/>, whose element has the array lengths <paramref name="dims"/> and <paramref name="keyDims"/>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _ᶜʰ<TSource, T>(this TSource target, ReadOnlySpan<GoChanDir> directions, ReadOnlySpan<nint> dims = default, ReadOnlySpan<nint> keyDims = default) where T : struct, IChannel
    {
        if (TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions) && GoReflect.AssertedDimsAgree(value, dims, keyDims))
            return value;

        throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());
    }

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> as the unnamed channel type <typeparamref name="T"/> of direction chain
    /// <paramref name="directions"/>, whose element has the array lengths <paramref name="dims"/> and <paramref name="keyDims"/>.
    /// </summary>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for the tuple result, <see cref="ꟷ"/>.</param>
    /// <param name="directions">The asserted type's direction chain, outermost first.</param>
    /// <param name="dims">The array lengths of the asserted type's element, outermost first.</param>
    /// <param name="keyDims">The array lengths of the element's map key.</param>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static (T, bool) _ᶜʰ<T>(this object target, bool _, ReadOnlySpan<GoChanDir> directions, ReadOnlySpan<nint> dims = default, ReadOnlySpan<nint> keyDims = default) where T : struct, IChannel =>
        TryChanAssert(target, out T value) && ChanCargo.HasChain(value.Cargo, directions) && GoReflect.AssertedDimsAgree(value, dims, keyDims) ? (value, true) : (default, false);

    // The managed match: the Go dynamic value, never an adapter over it, as channel<T> or not at all.
    private static bool TryChanAssert<T>(object? target, out T value) where T : struct, IChannel
    {
        while (target is IInterfaceAdapter interfaceAdapter)
            target = interfaceAdapter.Value;

        if (target is IValueAdapter { Value: not null } valueAdapter)
            target = valueAdapter.Value;

        target = NamedTypeValue.Taken(target);

        // A channel of a type that reflect built over a defined interface type (TryTypeAssert).
        if (target is NamedTypeValue { Value: T, Refuted: null } named)
            throw named.Undecided();

        if (target is T channel)
        {
            value = channel;
            return true;
        }

        value = default;
        return false;
    }
}
