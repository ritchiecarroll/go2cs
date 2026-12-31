// GoReflect.StoredTypes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using go.golib;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;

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
    /// A carrier that names no stored type is one of an earlier release. What its package says elsewhere is asked then
    /// (GoReflect.EarlierCarriers.cs); one of which it says nothing is left as it is, and refuses values by name.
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
            if (type.IsInterface && goLocalNameOf(type) is { } carrier && (carrier.Stored ?? earlierStoredTypeOf(type)) is { } stored)
                return stored;

            if (!type.IsConstructedGenericType)
                return type;

            if (ChanCarrierDirection(type) != GoChanDir.Unstamped)
                return typeof(channel<>).MakeGenericType(StoredTypeOf(type.GetGenericArguments()[0]));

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

    /// <summary>
    /// The direction that <paramref name="t"/> names, <see cref="GoChanDir.Recv"/> for <c>RecvChan&#x1D05;&lt;T&gt;</c>, or
    /// <see cref="GoChanDir.Unstamped"/> for a type that is no channel's descriptor carrier.
    /// </summary>
    public static GoChanDir ChanCarrierDirection(Type t)
    {
        if (!t.IsInterface || !t.IsGenericType)
            return GoChanDir.Unstamped;

        Type definition = t.GetGenericTypeDefinition();

        return definition == typeof(RecvChanᴅ<>) ? GoChanDir.Recv : definition == typeof(SendChanᴅ<>) ? GoChanDir.Send : GoChanDir.Unstamped;
    }

    /// <summary>
    /// Records that values of the Go type <paramref name="named"/> are stored as <paramref name="stored"/>, which the caller's compiled code
    /// names, so that it is not composed at run time.
    /// </summary>
    internal static void NameStoredType(Type named, Type stored)
    {
        if (named != stored)
            s_storedTypes.TryAdd(named, stored);

        CarrierUse.Any = true;
    }

    private static readonly ConcurrentDictionary<Type, bool> s_namesInterface = new();

    /// <summary>
    /// Whether <paramref name="t"/>, a type built over descriptor carriers, names a defined interface type. One that names the directions
    /// of channels alone has a C# type that Go code already used for it, and is refused nowhere.
    /// </summary>
    internal static bool NamesInterface(Type t) => s_namesInterface.GetOrAdd(t, static type =>
        type.IsInterface && ChanCarrierDirection(type) == GoChanDir.Unstamped ? goLocalNameOf(type)?.Stored is not null :
        type.IsConstructedGenericType && System.Array.Exists(type.GetGenericArguments(), NamesInterface));

    /// <summary>
    /// Whether <paramref name="t"/> is built over a channel or an interface: such a C# type can be that of several Go types, <c>[]chan
    /// int</c> and <c>[]&lt;-chan int</c>.
    /// </summary>
    internal static bool HoldsNameless(Type t) =>
        t.IsConstructedGenericType && System.Array.Exists(t.GetGenericArguments(), static argument =>
            argument == typeof(object) || argument.IsInterface || argument.IsGenericType && argument.GetGenericTypeDefinition() == typeof(channel<>) || HoldsNameless(argument));

    /// <summary>
    /// The underlying type that the defined type <paramref name="t"/> records, <c>type Args []Any</c> or <c>type Done []&lt;-chan int</c>, where
    /// its C# form does not say it, or null.
    /// </summary>
    internal static Type? DefinedShape(Type t) => t.IsGenericType ? null : s_definedShapes.GetOrAdd(t, static type =>
    {
        if (type.GetCustomAttributes(typeof(GoDescriptorTypeAttribute), false) is not [GoDescriptorTypeAttribute { Self: { } shape }])
            return null;

        NameStoredType(shape, StoredTypeOf(shape));

        return shape;
    });

    private static readonly ConcurrentDictionary<Type, Type?> s_definedShapes = new();

    /// <summary><see cref="ElementType"/> as Go's type descriptor has it: a <c>type Args []Any</c> has the element type <c>main.Any</c>.</summary>
    public static Type? DescribedElementType(Type? t) => ElementType(t is null ? null : DefinedShape(t) ?? t);

    /// <summary><see cref="KeyType"/> as Go's type descriptor has it.</summary>
    public static Type? DescribedKeyType(Type? t) => KeyType(t is null ? null : DefinedShape(t) ?? t);

    /// <summary><see cref="TryFuncShape"/> as Go's type descriptor has it: the parameters of a <c>type Visit func([]Any)</c>.</summary>
    public static bool TryDescribedFuncShape(Type t, [NotNullWhen(true)] out Type[]? ins, [NotNullWhen(true)] out Type[]? outs, out bool isVariadic)
    {
        if (DefinedShape(t) is not { } shape || !TryFuncShape(shape, out ins, out outs, out isVariadic))
            return TryFuncShape(t, out ins, out outs, out isVariadic);

        // The directions of the func's own parameters and results stand beside the type (SplitChanDirections).
        if (s_splitFuncs.GetOrAdd(shape, static key => splitFunc(key)) is { type: var plain } && plain != shape)
            TryFuncShape(plain, out ins, out outs, out isVariadic);

        return ins is not null && outs is not null;
    }

    private static readonly ConcurrentDictionary<Type, NilFuncValue> s_declaredNilFuncs = new();
    private static readonly ConditionalWeakTable<object, ConcurrentDictionary<Type, object>> s_declaredNilPointers = [];

    /// <summary>The nil func of the Go type <paramref name="named"/> that the program itself put into an interface.</summary>
    public static object DeclaredNilFunc(Type named) => s_declaredNilFuncs.GetOrAdd(named, static type => new NilFuncValue(type, declared: true));

    /// <summary>
    /// The nil pointer <paramref name="pointer"/> with the Go type <paramref name="named"/>: an object of its own, since the canonical nil is that of every
    /// Go type with that C# type. It keeps the lengths of an array that the nil carries.
    /// </summary>
    internal static object DeclaredNilPointer(object pointer, Type named) =>
        DeclaredType.Find(pointer) == named || pointer is not INilCopy ? pointer :
            s_declaredNilPointers.GetOrCreateValue(pointer).GetOrAdd(named, static (type, nil) => DeclaredType.State(((INilCopy)nil).CopyOfNil(), type), pointer);

    /// <summary>
    /// Whether one of two values has a Go type stated beside it (<see cref="DeclaredType"/>) and the other, of the same C# type, has none.
    /// </summary>
    public static bool IsStatedAgainstPlain(object x, object y) =>
        CarrierUse.Any && x.GetType() == y.GetType() && x is not (NamedTypeValue or NilFuncValue) && DeclaredType.Find(x) is null != DeclaredType.Find(y) is null;

    // Whether any value was stored under a carrier's type so far. Most programs never do, and they ask no more than this.
    // It has a class of its own, without a static constructor, so that an assertion reads it with no check for one.
    private static class CarrierUse
    {
        internal static bool Any;
    }

    /// <summary>Whether a type that names a descriptor carrier was built: until then no value is a <see cref="NamedTypeValue"/>.</summary>
    public static bool CarriersInUse => CarrierUse.Any;

    /// <summary>
    /// Whether <paramref name="t"/> is a type that reflect built over a descriptor carrier, <c>slice&lt;Any&#x1D05;&gt;</c>: it names
    /// <c>[]main.Any</c>, and its values are stored as <see cref="StoredTypeOf"/> says. The carrier itself is not one: a value
    /// of an interface type goes into an interface as what it holds.
    /// </summary>
    public static bool IsBuiltOverCarrier([NotNullWhen(true)] Type? t) =>
        CarrierUse.Any && t is { IsConstructedGenericType: true } && StoredTypeOf(t) != t;
}
