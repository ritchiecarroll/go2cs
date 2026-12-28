// DeclaredType.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// Names Go's <c>&lt;-chan T</c> inside another type: <c>slice&lt;RecvChan&#x1D05;&lt;nint&gt;&gt;</c> is <c>[]&lt;-chan int</c>. A
/// <see cref="channel{T}"/> is all three of Go's channel types, and a value of one knows its direction, but the type of a slice, a map or
/// a func that holds channels does not say it.
/// </summary>
/// <remarks>Only ever a type to name (<see cref="GoReflect.StoredTypeOf"/>): no value is of it, and it has no members.</remarks>
/// <typeparam name="T">The channel's element type.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public interface RecvChanᴅ<T>;

/// <summary>Names Go's <c>chan&lt;- T</c> inside another type, as <see cref="RecvChanᴅ{T}"/> names <c>&lt;-chan T</c>.</summary>
/// <typeparam name="T">The channel's element type.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public interface SendChanᴅ<T>;

/// <summary>
/// The Go type of a value that the program itself puts into an <c>any</c>, where its C# type says less: a <c>[]&lt;-chan int</c> is a
/// <c>slice&lt;channel&lt;nint&gt;&gt;</c>, as a <c>[]chan int</c> is, and a <c>[]Any</c> (<c>type Any interface{}</c>) is a
/// <c>slice&lt;object&gt;</c>.
/// </summary>
/// <remarks>
/// <para>
/// The type stands beside the value and not around it: what the interface holds stays the plain <c>slice&lt;channel&lt;nint&gt;&gt;</c>, which
/// is found by its reference. So a package that an earlier go2cs converted, which matches the value by its C# type, answers as before, and
/// so does everything in golib that looks for a container in an interface. <c>%T</c>, <c>reflect.TypeOf</c>, <c>==</c> between two such
/// values, and the assertions of code converted now ask here.
/// </para>
/// <para>
/// A value that reflect built over a defined interface type is held in a <see cref="NamedTypeValue"/> instead, which refuses what an
/// earlier package asks of it: before, there was no such value.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class DeclaredType
{
    private static readonly ConditionalWeakTable<object, Type> s_types = [];

    /// <summary>
    /// <paramref name="value"/> as an interface holds it, with its Go type <paramref name="named"/>:
    /// <c>any([]&lt;-chan int{r})</c> is <c>DeclaredType.Of(slice, typeof(slice&lt;RecvChan&#x1D05;&lt;nint&gt;&gt;))</c>.
    /// </summary>
    /// <param name="value">The value, a nil pointer or func among them.</param>
    /// <param name="named">The managed type that names the Go type, with descriptor carriers in it.</param>
    public static object Of<T>(T value, Type named)
    {
        // A value that is boxed already says less than the name does.
        Type stored = typeof(T) == typeof(object) ? GoReflect.StoredTypeOf(named) : typeof(T);

        GoReflect.NameStoredType(named, stored);

        // A nil pointer or func holds nothing to find it by: each named type has a nil of its own.
        if (value is null)
            return typeof(Delegate).IsAssignableFrom(stored) ? GoReflect.DeclaredNilFunc(named) : GoReflect.DeclaredNilPointer(GoReflect.CanonicalNilPointer(stored)!, named);

        object held = value;

        if (held is INilPointer { IsNilPointer: true })
            return GoReflect.DeclaredNilPointer(held, named);

        return held is NilFuncValue ? GoReflect.DeclaredNilFunc(named) : State(held, named);
    }

    /// <summary>The Go type that was stated for the object <paramref name="held"/>, or null where none was.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static Type? Find(object? held) =>
        GoReflect.CarriersInUse && held is not null && s_types.TryGetValue(held, out Type? named) ? named : null;

    /// <summary>States <paramref name="named"/> for an object that golib or reflect made.</summary>
    internal static object State(object held, Type named)
    {
        s_types.AddOrUpdate(held, named);
        return held;
    }

    /// <summary>
    /// Whether <paramref name="target"/>, which is a <typeparamref name="T"/> in C#, is stated to be of another Go type than the one that
    /// <typeparamref name="T"/> says by itself.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool IsOther<T>(object? target) =>
        GoReflect.CarriersInUse && Ambiguous<T>.May && Find(target) is { } named && named != typeof(T);

    // Whether a type can have a value of another Go type: one that is built over a channel or an interface.
    private static class Ambiguous<T>
    {
        internal static readonly bool May = GoReflect.HoldsNameless(typeof(T));
    }
}

// A nil pointer that can stand for one Go type of several (GoReflect.DeclaredNilPointer).
internal interface INilCopy
{
    object CopyOfNil();
}

// Whether the program has used a type built over a descriptor carrier (GoReflect.CarriersInUse).
internal static class CarrierUse
{
    internal static bool Any;
}
