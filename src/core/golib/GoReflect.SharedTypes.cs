// GoReflect.SharedTypes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// -------- two reflect.Types of one C# type --------
//
// []<-chan int and []chan int are one C# type, slice<channel<nint>>, and so are []Any and []any. Where the program writes the type, its
// descriptor has the name. Generic code makes a type from its type parameter, which is the C# type alone: it knows no direction and no
// name, and its descriptor is the plain one, that of []chan int. So a plain type can be the named one, and it is equal to each named type
// of its C# type: in ==, in a switch, in what is assignable, and in a lookup of a map. Two that both say a name are equal only if it is
// one name.
//
// THE RELATION IS NOT TRANSITIVE: []chan int is equal to []<-chan int and to []chan<- int, and those two differ. So no container may rest on
// it alone. The three have one hash. A map keyed by the interface asks what == asks, in each of its operations, a store and a delete as well as a
// lookup: it is about the entry of the key itself, and without one about that of an equal key. So a plain type and a named one share an entry, and
// two named ones have two. In Go []chan int equals neither; go2cs 1.26.12.2 took all three for one. A sync.Map does the same, unless the entry of
// the other type holds a type itself or its name: that is what was worked out for that type alone.
//
// A channel type by itself has its direction from its value or its site, also in generic code, and differs from the plain one. Only one that
// was read out of a container's type (Elem, Key) can lack it: two such meet as their containers do.
//
// Some descriptors lack nothing and say so (abi.Exactly): that of a declared func, whose record has the direction of each channel it takes,
// and that of a struct's field that is a defined interface type, with what reflect builds over it. They are equal to what says the same.

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<(Type, Type), bool> s_meetings = new();

    /// <summary>Whether the C# type <paramref name="t"/> is that of several Go types, or names one of those.</summary>
    public static bool IsSharedType(Type t) =>
        t == typeof(object) || t.IsInterface || t.IsGenericType && t.GetGenericTypeDefinition() == typeof(channel<>) || HoldsNameless(t) || DefinedShape(t) is null && StoredTypeOf(t) != t;

    /// <summary>
    /// Whether two types are one Go type for all that they say: they are the same, but where one has the plain C# type and the other a
    /// descriptor carrier of it.
    /// </summary>
    public static bool TypesMeet(Type a, Type b) => a == b || CarriersInUse && s_meetings.GetOrAdd((a, b), static pair =>
    {
        (Type one, Type two) = pair;

        if (StoredTypeOf(one) != StoredTypeOf(two))
            return false;

        if (StoredTypeOf(one) == one || StoredTypeOf(two) == two)
            return true;

        // Both have a carrier somewhere. Two channels' carriers differ in the direction, and each position else is asked by itself.
        if (!one.IsConstructedGenericType || !two.IsConstructedGenericType)
            return false;

        if (one.GetGenericTypeDefinition() != two.GetGenericTypeDefinition() && ChanCarrierDirection(one) != GoChanDir.Unstamped && ChanCarrierDirection(two) != GoChanDir.Unstamped)
            return false;

        Type[] ones = one.GetGenericArguments(), twos = two.GetGenericArguments();

        return ones.Length == twos.Length && System.Array.TrueForAll([.. System.Linq.Enumerable.Range(0, ones.Length)], i => TypesMeet(ones[i], twos[i]));
    });

    /// <summary>Go's <c>==</c> of two <c>reflect.Type</c>s: one pointer, or two types that are one Go type for all that they say.</summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static bool AreEqualTypes(ISharedGoType left, ISharedGoType right) =>
        ReferenceEquals(left, right) || ((IжAdapter)left).Box is { } box && box.Equals(((IжAdapter)right).Box) || left.Shared is { } one && right.Shared is { } two && one.MayBe(two);

    /// <summary>What <paramref name="value"/> says if it is a <c>reflect.Type</c> whose C# type is that of several Go types, or null.</summary>
    internal static SharedGoType? SharedTypeOf(object? value) => TypeValueOf(GoEqualityComparer.OriginOf(value))?.Shared;

    // reflect.ValueOf(t) holds the pointer that is in the interface, and not the interface value: *rtype, as in Go.
    private static ISharedGoType? TypeValueOf(object? origin) =>
        origin as ISharedGoType ?? (origin is not null && IsTypePointer(origin) && s_typePointers.TryGetValue(origin, out ISharedGoType? type) ? type : null);

    private static readonly ConditionalWeakTable<object, ISharedGoType> s_typePointers = [];
    private static Type? s_typePointerClass;

    /// <summary>Whether <paramref name="value"/> is of the class of the pointers to types.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool IsTypePointer(object value) => value.GetType() == s_typePointerClass;

    /// <summary>Go's <c>==</c> of two pointers to types, by the rule for the interface values that hold them.</summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static bool AreEqualTypePointers(object left, object right) =>
        left.Equals(right) || TypeValueOf(left)?.Shared is { } one && TypeValueOf(right)?.Shared is { } two && one.MayBe(two);

    /// <summary>Records the pointer that the interface value <paramref name="type"/> holds.</summary>
    internal static void EnterTypePointer(object type)
    {
        if (type is not ISharedGoType value || type is not IжAdapter { Box: { } pointer })
            return;

        s_typePointers.TryAdd(pointer, value);
        s_typePointerClass = pointer.GetType();
    }

    /// <summary>
    /// What a <c>sync.Map</c> asks for when it does not have <paramref name="key"/> itself: the other types that the key may be, each until
    /// <paramref name="find"/> says that it has an entry.
    /// </summary>
    public static bool TryRelatives<TKey>(TKey key, Func<TKey, bool> find)
    {
        if (!CarriersInUse || SharedTypeOf(key) is not { } shared)
            return false;

        for (int next = 0; shared.NextRelative(ref next) is { } relative;)
        {
            if (relative is TKey other && find(other))
                return true;
        }

        return false;
    }

    /// <summary>Whether <paramref name="key"/> is a <c>reflect.Type</c> that another one can be equal to.</summary>
    public static bool IsSharedTypeKey(object? key) => SharedTypeOf(key) is not null;

    /// <summary>Whether <paramref name="value"/> is the text that names the <c>reflect.Type</c> <paramref name="key"/>.</summary>
    public static bool IsNameOfType(object? value, object? key) => value is @string name && TypeValueOf(GoEqualityComparer.OriginOf(key)) is { Shared: not null } type && name == type.TypeName;

    private static readonly ConcurrentDictionary<Type, bool> s_typeHolders = new();

    /// <summary>Whether <paramref name="value"/> holds a <c>reflect.Type</c>, in a field or an element, or is one.</summary>
    public static bool HoldsReflectType(object? value)
    {
        object? root = GoEqualityComparer.RootOf(value);

        return SharedTypeOf(value) is not null || root is not null && s_typeHolders.GetOrAdd(root.GetType(), static type => holdsReflectType(type, []));
    }

    [UnconditionalSuppressMessage("Trimming", "IL2070", Justification = "A field that was trimmed away holds nothing that the program reads.")]
    private static bool holdsReflectType(Type type, HashSet<Type> seen)
    {
        if (type is { IsInterface: true, FullName: "go.reflect_package+Type" })
            return true;

        if (type.IsPrimitive || type.IsInterface || type == typeof(object) || type == typeof(@string) || typeof(Delegate).IsAssignableFrom(type) || !seen.Add(type))
            return false;

        // A pointer, and each container, says in its type arguments what it holds.
        for (Type? pointer = type; pointer is not null; pointer = pointer.BaseType)
        {
            if (pointer.IsConstructedGenericType && pointer.Namespace == "go" && System.Array.Exists(pointer.GetGenericArguments(), argument => holdsReflectType(argument, seen)))
                return true;
        }

        return type.IsNested && type.IsValueType && System.Array.Exists(type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic), field => holdsReflectType(field.FieldType, seen));
    }
}
