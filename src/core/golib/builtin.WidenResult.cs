// builtin.WidenResult.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go;

public static partial class builtin
{
    // Go passes a func whose result is a pointer to a generic function that takes `func(…) T` with T constrained by an
    // interface: `Wrap(Create)` for `func Wrap[B Backend](f func(name string) B)` and `func Create(name string) *Local`.
    // In C# the box `ж<Local>` does not implement Backend, its adapter does, so the call passes a func that puts each
    // result into the adapter:
    //
    //     Wrap<Backend>(builtin.widenResult<@string, ж<Local>, Backend>(Create, elemᴛ0 => new LocalжBackend(elemᴛ0)))
    //
    // R is the whole result, a tuple where Go's func has several: `(ж<Local>, error)`, and conv then converts one item of
    // it. There is one method for each number of parameters, as there is one Func for each. A nil func stays nil.
    // `widen` and the `widenResult` of two type arguments (builtin.cs) are older forms of the same for `func() T`,
    // `func() (T, error)` and `func(A) (T, error)`.

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, RWide> widenResult<T1, R, RWide>(Func<T1, R> source, Func<R, RWide> conv) =>
        source is null ? null! : arg1 => conv(source(arg1));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, RWide> widenResult<T1, T2, R, RWide>(Func<T1, T2, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2) => conv(source(arg1, arg2));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, RWide> widenResult<T1, T2, T3, R, RWide>(Func<T1, T2, T3, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3) => conv(source(arg1, arg2, arg3));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, RWide> widenResult<T1, T2, T3, T4, R, RWide>(Func<T1, T2, T3, T4, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4) => conv(source(arg1, arg2, arg3, arg4));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, RWide> widenResult<T1, T2, T3, T4, T5, R, RWide>(Func<T1, T2, T3, T4, T5, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5) => conv(source(arg1, arg2, arg3, arg4, arg5));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, RWide> widenResult<T1, T2, T3, T4, T5, T6, R, RWide>(Func<T1, T2, T3, T4, T5, T6, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, RWide> widenResult<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, R, RWide>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15, arg16) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15, arg16));

    // The same for a variadic func, `func(name string, options ...int) T`.

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<TArg, RWide> widenVariadicResult<TArg, R, RWide>(Funcꓸꓸꓸ<TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (params variadic<TArg> args) => conv(source(args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, TArg, RWide> widenVariadicResult<T1, TArg, R, RWide>(Funcꓸꓸꓸ<T1, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, params variadic<TArg> args) => conv(source(arg1, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, TArg, RWide> widenVariadicResult<T1, T2, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, params variadic<TArg> args) => conv(source(arg1, arg2, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, TArg, RWide> widenVariadicResult<T1, T2, T3, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, T4, TArg, RWide> widenVariadicResult<T1, T2, T3, T4, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, T4, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, T4 arg4, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, arg4, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, T4, T5, TArg, RWide> widenVariadicResult<T1, T2, T3, T4, T5, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, T4, T5, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, arg4, arg5, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, TArg, RWide> widenVariadicResult<T1, T2, T3, T4, T5, T6, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, TArg, RWide> widenVariadicResult<T1, T2, T3, T4, T5, T6, T7, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, args));

    /// <summary>Returns <paramref name="source"/> with its result converted by <paramref name="conv"/>, or <c>null</c> for a nil func.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, T8, TArg, RWide> widenVariadicResult<T1, T2, T3, T4, T5, T6, T7, T8, TArg, R, RWide>(Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, T8, TArg, R> source, Func<R, RWide> conv) =>
        source is null ? null! : (T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, params variadic<TArg> args) => conv(source(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, args));
}
