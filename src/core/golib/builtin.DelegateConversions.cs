// builtin.DelegateConversions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Converts a delegate value to a compatible NAMED delegate type the way Go converts a func
    /// value to a defined func type — never panicking for a nil source.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Converted code no longer calls this: since the Go 1.26.12 hop the converter emits the nil-safe
    /// delegate copy, <c>(x is {} fnᴛ1 ? new NamedFuncType(fnᴛ1) : null)</c>, which gives the same
    /// contract without reflection (<c>Delegate.CreateDelegate</c> here binds by reflection on every
    /// call, and under Native AOT that is slower still). golib keeps the helper for packages converted by
    /// an earlier release, which still call it; its contract below is unchanged.
    /// </para>
    /// The converter emitted this for <c>NamedFuncType(x)</c> where <c>x</c> is not a compile-time
    /// nil literal (that shape converts to a plain typed-nil cast instead, since delegate creation
    /// cannot express it). <c>x</c> CAN still be null at RUNTIME — a nil <c>handler
    /// func(ResponseWriter, *Request)</c> parameter reaching <c>HandlerFunc(handler)</c>
    /// (net/http's own <c>HandleFunc</c>) is exactly this case. The direct emission,
    /// <c>new HandlerFunc(handler)</c>, is the .NET delegate-copy CONSTRUCTOR — eager, and it
    /// throws <c>ArgumentException</c> ("Delegate to an instance method cannot have null 'this'")
    /// for a null source, before Go's own nil check ever runs (net/http's <c>registerErr</c> is
    /// what is supposed to observe and panic on the nil handler). Go's conversion itself never
    /// panics — <c>HandlerFunc(nil)</c> is ordinary, nil-carrying code — so this mirrors that:
    /// null in, null out, and only a non-null source pays for the delegate construction.
    /// </remarks>
    public static TTarget? NilSafeDelegateConversion<TTarget, TSource>(TSource? source)
        where TTarget : Delegate
        where TSource : Delegate
    {
        return source is null ? null : (TTarget)Delegate.CreateDelegate(typeof(TTarget), source.Target, source.Method);
    }
}
