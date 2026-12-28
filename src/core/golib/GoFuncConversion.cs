// GoFuncConversion.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Reflection;

namespace go.golib;

/// <summary>
/// Converts a func value between the delegate types of one Go signature where one of the two is a type parameter, which C# can
/// neither construct nor cast.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoFuncConversion
{
    /// <summary>
    /// The func value <paramref name="fn"/> as a <typeparamref name="TTarget"/>: Go's conversion between a type parameter
    /// constrained to a func type and that func type. A nil value stays nil.
    /// </summary>
    public static TTarget? As<TTarget>(Delegate? fn) where TTarget : Delegate
    {
        if (fn is null || fn is TTarget)
            return (TTarget?)fn;

        // Over the value's own method, so that a panic's trace and runtime.FuncForPC name the Go func, and a value that pairs a
        // body with its twin keeps the pair (golib.GoFuncPair.Underlying). A method that does not bind is called through its Invoke.
        return (TTarget)(Delegate.CreateDelegate(typeof(TTarget), fn.Target, fn.Method, throwOnBindFailure: false) ??
                         Delegate.CreateDelegate(typeof(TTarget), fn, GoReflect.DelegateInvoke(fn.GetType())!, throwOnBindFailure: false) ??
                         throw TwoTypes(fn.GetType(), typeof(TTarget)));
    }

    // Go's one signature is two in C# where it spells an unnamed struct or interface that two packages have named each for itself.
    private static PanicException TwoTypes(Type from, Type to) =>
        new($"go2cs: a func of the C# type {from} cannot be used as a {to}: the two are {GoReflect.GoTypeName(to)} in Go, and two packages each have a C# type " +
            "of their own for an unnamed struct or interface in it; give it a name, and use that in both");
}
