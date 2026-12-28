// builtin.StatedAssertions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using go.golib;

namespace go
{
    // Which Go type an assertion names, where the C# type does not say it. `type Any interface{}` is emitted as `object`, so
    // `x.([]Any)` and `x.([]any)` both name slice<object>. Only a value that reflect built knows which of the two it is
    // (golib's NamedTypeValue), and the converter tells golib what the assertion names, in one of three ways:
    //
    //   x.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ)   []Any. The answer is exact.
    //   x._<slice<any>>(ᐧ)                                 nothing stated: the C# type says it all, so it is []any. Exact.
    //   x._<T>(ᐧ, [])                                      generic code, where T is one or the other: refused by name.
    //   x.IfGoType(typeof(ж<Tᴺ>))._<ж<T>>(ᐧ, [])           generic code that is given the name of T: a yes, or refused.
    //
    // A package that an earlier go2cs converted writes the second for the first as well. It is compiled against the overloads
    // below, which have no StatedType: they refuse. Code compiled now binds the ones that have it, by their priority. The ones
    // below are the ones golib promises (docs/PublicSurface.md), and the ones that have it are hidden.
    public static partial class builtin
    {
        /// <summary>
        /// The operand of a type assertion that names the Go type <paramref name="named"/>, one with a defined interface type
        /// inside: <c>x.([]Any)</c> is <c>x.AsGoType(typeof(slice&lt;Any&#x1D05;&gt;))._&lt;slice&lt;Any&gt;&gt;()</c>.
        /// </summary>
        /// <param name="target">Source value to type assert.</param>
        /// <param name="named">The managed type that names the Go type, with descriptor carriers in it.</param>
        [EditorBrowsable(EditorBrowsableState.Never)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static object AsGoType(this object target, Type named) =>
            GoReflect.CarriersInUse ? NamedTypeValue.Operand(target, named)! : target;

        /// <summary>
        /// The operand of a type assertion in generic code that is given the name of its type argument: <c>x.(*T)</c> is
        /// <c>x.IfGoType(typeof(ж&lt;T&#x1D3A;&gt;))._&lt;ж&lt;T&gt;&gt;([])</c>. A value of the Go type <paramref name="named"/> passes the
        /// assertion. Of any other this says nothing, and what the C# type does not tell apart is refused by name.
        /// </summary>
        /// <param name="target">Source value to type assert.</param>
        /// <param name="named">The managed type with the names that the caller gave.</param>
        [EditorBrowsable(EditorBrowsableState.Never)]
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static object IfGoType(this object target, Type named) =>
            GoReflect.CarriersInUse ? NamedTypeValue.OperandOf(target, named)! : target;

        /// <summary>Type asserts <paramref name="target"/> as <typeparamref name="T"/>, <c>x.(T)</c>; a failure panics.</summary>
        public static T _<[DynamicallyAccessedMembers(
            DynamicallyAccessedMemberTypes.PublicMethods |
            DynamicallyAccessedMemberTypes.PublicConstructors |
            DynamicallyAccessedMemberTypes.PublicFields |
            DynamicallyAccessedMemberTypes.NonPublicFields
        )] T>(this object target) =>
            AssertHit(target, out T hit) ? hit : target._<T>(ReadOnlySpan<nint>.Empty);

        /// <summary>
        /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as
        /// <typeparamref name="T"/>; a failure panics.
        /// </summary>
        public static T _<TSource, [DynamicallyAccessedMembers(
            DynamicallyAccessedMemberTypes.PublicMethods |
            DynamicallyAccessedMemberTypes.PublicConstructors |
            DynamicallyAccessedMemberTypes.PublicFields |
            DynamicallyAccessedMemberTypes.NonPublicFields
        )] T>(this TSource target) =>
            AssertHit(target, out T hit) ? hit : target._<TSource, T>(ReadOnlySpan<nint>.Empty);

        /// <summary>The comma-ok form, <c>v, ok := x.(T)</c>: the zero value and <c>false</c> on a failure.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static (T?, bool) _<[DynamicallyAccessedMembers(
            DynamicallyAccessedMemberTypes.PublicMethods |
            DynamicallyAccessedMemberTypes.PublicConstructors |
            DynamicallyAccessedMemberTypes.PublicFields |
            DynamicallyAccessedMemberTypes.NonPublicFields
        )] T>(this object target, bool _) =>
            AssertHit(target, out T hit) ? (hit, true) : target._<T>(_, ReadOnlySpan<nint>.Empty);

        /// <summary>The form of a type switch: whether <paramref name="target"/> is a <typeparamref name="T"/>.</summary>
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static bool _<[DynamicallyAccessedMembers(
            DynamicallyAccessedMemberTypes.PublicMethods |
            DynamicallyAccessedMemberTypes.PublicConstructors |
            DynamicallyAccessedMemberTypes.PublicFields |
            DynamicallyAccessedMemberTypes.NonPublicFields
        )] T>(this object target, out T? value) =>
            AssertHit(target, out value) || target._<T>(out value, ReadOnlySpan<nint>.Empty);

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static T _ᶠ<T>(this object target) where T : Delegate =>
            target._ᶠ<T>("");

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static T _ᶠ<TSource, T>(this TSource target) where T : Delegate =>
            target._ᶠ<TSource, T>("");

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static (T?, bool) _ᶠ<T>(this object target, bool _) where T : Delegate =>
            target._ᶠ<T>(_, "");

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static bool _ᶠ<T>(this object target, out T? value) where T : Delegate =>
            target._ᶠ<T>(out value, "");
    }
}

namespace go.golib
{
    /// <summary>
    /// Marks the type assertions of a go2cs that states the Go type where the C# type does not say it
    /// (<see cref="builtin.AsGoType"/>). It holds nothing, and no code passes it.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public readonly struct StatedType;
}
