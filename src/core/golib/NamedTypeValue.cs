// NamedTypeValue.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// A value in an interface whose Go type names a defined interface type inside: <c>[]main.Any</c>, <c>map[string]main.Rd</c>,
/// <c>*main.Any</c>, as <c>reflect.SliceOf</c>, <c>MapOf</c> and <c>New</c> build them over the type of a struct field.
/// </summary>
/// <remarks>
/// <para>
/// <c>type Any interface{}</c> is emitted as <c>object</c>, so the value is a <c>slice&lt;object&gt;</c>, and by itself it would
/// say that its Go type is <c>[]interface {}</c>, another type. Beside the value stands the type that names the descriptor
/// carrier, <c>slice&lt;Any&#x1D05;&gt;</c>: <c>%T</c>, <c>reflect.TypeOf</c> and <c>==</c> read it (<see cref="GoReflect.GoDynamicTypeOf"/>),
/// and <c>reflect.ValueOf</c> takes the two apart again.
/// </para>
/// <para>
/// One question has no answer: <c>x.([]Any)</c> and <c>x.([]any)</c> are one assertion in C#, and Go says yes to one of them and
/// no to the other. It is refused by name (<see cref="Undecided()"/>), so that no program goes on with the wrong one.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class NamedTypeValue
{
    /// <summary>The value, of the managed type that stores it.</summary>
    public object Value { get; }

    /// <summary>The managed type that names the Go type: <see cref="Value"/>'s own with descriptor carriers in it.</summary>
    public Type Type { get; }

    private NamedTypeValue(object value, Type type)
    {
        Value = value;
        Type = type;
    }

    /// <summary><paramref name="value"/> as an interface holds it, where reflect has the type <paramref name="stated"/> for it.</summary>
    public static object Of(object value, Type? stated) =>
        GoReflect.IsBuiltOverCarrier(stated) && GoReflect.StoredTypeOf(stated).IsInstanceOfType(value) ? new NamedTypeValue(value, stated) : value;

    /// <summary>The refusal of an assertion, or a comparison, that asks which of the two types this value has.</summary>
    internal PanicException Undecided() => Undecided(Type, Value.GetType(), GoReflect.KindOf(Type) == GoReflect.Array ? GoReflect.ArrayDimsOfValue(Value) : null);

    /// <summary>The same for a nil func of the type <paramref name="named"/>, which <paramref name="stored"/> stores.</summary>
    internal static PanicException Undecided(Type named, Type stored, nint[]? dims = null) =>
        new($"go2cs: a value of type {GoReflect.GoTypeName(named, dims)} met the type {GoReflect.GoTypeName(stored, dims)}, and the converted program does not tell the two apart");
}
