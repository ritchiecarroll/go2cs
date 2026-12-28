// GoReflect.StoredTypes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;

namespace go;

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<Type, Type> s_storedTypes = new();

    /// <summary>
    /// The managed type that holds a value of the Go type <paramref name="t"/> stands for: what a descriptor carrier
    /// names (<see cref="GoLocalNameAttribute.Stored"/>), the same inside a constructed type (<c>ж&lt;Anyᴅ&gt;</c> is
    /// <c>ж&lt;object&gt;</c>), and <paramref name="t"/> itself for every other type.
    /// </summary>
    /// <remarks>
    /// A carrier has a Go type's name and nothing else: no value is ever of it, nothing implements it and it has no
    /// members. So it is only ever a type to NAME. Whatever stores a value, asks for a method set or builds another type
    /// asks here first. Before, <c>reflect.New</c> of a struct field's type <c>Any</c> made a slot that refused every
    /// value, and <c>NumMethod</c> of <c>type Reader io.Reader</c>, read from a field, was 0.
    /// <para>
    /// A carrier that names no stored type is one of an earlier release, which does not say whether it stands for the
    /// empty interface. It is left as it is, and refuses values by name as it did.
    /// </para>
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = "Only the arguments that are carriers change, and those are reference types, whose code is shared.")]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    public static Type StoredTypeOf(Type t)
    {
        if (!t.IsInterface && !t.IsConstructedGenericType)
            return t;

        Type found = s_storedTypes.GetOrAdd(t, static type =>
        {
            if (type.IsInterface && goLocalNameOf(type)?.Stored is { } stored)
                return stored;

            if (!type.IsConstructedGenericType)
                return type;

            Type[] arguments = type.GetGenericArguments();
            bool changed = false;

            for (int i = 0; i < arguments.Length; i++)
            {
                Type argument = StoredTypeOf(arguments[i]);
                changed |= argument != arguments[i];
                arguments[i] = argument;
            }

            return changed ? type.GetGenericTypeDefinition().MakeGenericType(arguments) : type;
        });

        if (found != t)
            CarrierUse.Any = true;

        return found;
    }

    // Whether any value was stored under a carrier's type so far. Most programs never do, and they ask no more than this.
    // It has a class of its own, without a static constructor, so that an assertion reads it with no check for one.
    private static class CarrierUse
    {
        internal static bool Any;
    }

    /// <summary>Whether a type that names a descriptor carrier was built: until then no value is a <see cref="NamedTypeValue"/>.</summary>
    internal static bool CarriersInUse => CarrierUse.Any;

    /// <summary>
    /// Whether <paramref name="t"/> is a type that reflect built over a descriptor carrier, <c>slice&lt;Any&#x1D05;&gt;</c>: it names
    /// <c>[]main.Any</c>, and its values are stored as <see cref="StoredTypeOf"/> says. The carrier itself is not one: a value
    /// of an interface type goes into an interface as what it holds.
    /// </summary>
    public static bool IsBuiltOverCarrier([NotNullWhen(true)] Type? t) =>
        CarrierUse.Any && t is { IsConstructedGenericType: true } && StoredTypeOf(t) != t;
}
