// TypedNilOf.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;

namespace go;

/// <summary>
/// The typed-nil boundary for a value of TYPE-PARAMETER type on its way into an empty interface (<c>any</c>): the
/// generic sibling of <see cref="PointerExtensions.OrTypedNil{T}"/> and <see cref="NilFuncExtensions.OrTypedNilFunc{TDelegate}"/>.
/// </summary>
/// <remarks>
/// <para>
/// Go's nil pointer inside an interface is a VALUE with a dynamic type, and a type parameter does not change that:
/// in <c>func show[E any](e E) { fmt.Sprintf("%T", e) }</c>, <c>show[*P](nil)</c> prints <c>*main.P</c> and
/// <c>any(e) == nil</c> is false. The converter treats a pointer or func into <c>any</c> where it can see the type
/// (<c>.OrTypedNil()</c>), but inside a generic body the static type is <c>E</c>, so the null crossed bare and read as
/// Go's nil interface: errors_test's <c>testAsType[E compError]</c> named its subtests <c>AsType[&lt;nil&gt;]</c>
/// where Go names them <c>AsType[*fs.PathError]</c>.
/// </para>
/// <para>
/// The converter emits this at every empty-interface conversion of a value whose static type is a type parameter
/// whose type set can hold such a value. A NON-empty interface needs it not: converting a type parameter to one is
/// itself what keeps the parameter's C# constraint (methodSetConstraintNeed.go), and a constrained type argument is
/// never a bare golib pointer box, while the adapters a pointer reaches a non-empty interface through already
/// null-coalesce to the canonical typed nil.
/// </para>
/// <para>
/// Cost: the non-null path is one null test and one static, whether <c>T</c> is a channel (both folded away by the JIT for
/// a value-type <c>T</c>, where the box is the one the conversion always made); the null path reads one static more. Both
/// statics are decided once per <c>T</c>.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class TypedNilOfExtensions
{
    /// <summary>
    /// <paramref name="value"/>, or, when it is null, the canonical typed nil of <typeparamref name="T"/>: the pointer's
    /// <see cref="ж{T}.NilBox"/>, the func type's carrier, or <c>unsafe.Pointer</c>'s nil. An interface type argument (or
    /// any type with no typed nil) keeps the null, which is Go's nil interface.
    /// </summary>
    /// <remarks>
    /// A nil CHANNEL is a struct and never null, and what it lacks here is its direction: <c>chan int</c>, <c>&lt;-chan int</c> and
    /// <c>chan&lt;- int</c> are one <typeparamref name="T"/>. It crosses as a nil channel of an unknown direction, which equals and
    /// asserts to each of the three. Whether <typeparamref name="T"/> is a channel is decided once per type argument.
    /// </remarks>
    public static object? OrTypedNilOf<T>(this T value)
    {
        // Boxed once and tested as an object: a null test on the T boxes it a second time in unoptimized code.
        object? boxed = value;

        if (boxed is null)
            return CanonicalNil<T>.Value;

        return ChannelArgument<T>.IsChannel && boxed is IGoReflectChannel { IsNilWithoutDirection: true } channel ?
            channel.ReflectWithCargo(ChanCargo.Unknown((boxed as IChannel)?.Cargo)) : boxed;
    }

    private static class ChannelArgument<T>
    {
        internal static readonly bool IsChannel = typeof(IGoReflectChannel).IsAssignableFrom(typeof(T));
    }

    /// <summary>
    /// Installed by the hand-owned unsafe package: its canonical nil <c>unsafe.Pointer</c>, which golib cannot name.
    /// </summary>
    public static object? UnsafePointerNil { get; set; }

    /// <summary>
    /// The canonical nil of <paramref name="type"/>, the <c>unsafe.Pointer</c> class. The unsafe module's initializer
    /// registers it, and a null value of the type need not have run it yet.
    /// </summary>
    internal static object? UnsafePointerNilOf(Type type)
    {
        RuntimeHelpers.RunModuleConstructor(type.Module.ModuleHandle);
        return UnsafePointerNil;
    }

    /// <summary>
    /// The nil of a type, found here so that it is compiled once (GenericSharedCodeTests).
    /// </summary>
    private static class CanonicalNil
    {
        internal static object? compute(Type type)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return GoReflect.CanonicalNilPointer(type);

            if (typeof(Delegate).IsAssignableFrom(type))
                return GoReflect.CanonicalNilFunc(type);

            if (typeof(IUnsafePointer).IsAssignableFrom(type))
                return UnsafePointerNilOf(type);

            // A NAMED pointer type (`type P *T`) needs no arm: go2cs-gen emits it as a struct over its ж<T>, whose default
            // is already the typed nil, and a struct value is never null, so this is never read for one. (Until
            // 2026-12-16 it was a class whose zero value was a null reference, and an arm here answered its NilInstance:
            // i9, 2026-11-24, R's board row of 2026-11-23.)

            return null;
        }
    }

    // Decided once per T (AOT-safe: no MakeGenericType, only the existing typed-Type entry points).
    private static class CanonicalNil<T>
    {
        internal static readonly object? Value = CanonicalNil.compute(typeof(T));
    }
}
