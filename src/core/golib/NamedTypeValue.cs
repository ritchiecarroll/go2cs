// NamedTypeValue.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Runtime.CompilerServices;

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
/// <c>x.([]Any)</c> and <c>x.([]any)</c> name one C# type, and Go says yes to one of them and no to the other. The converter
/// states the first, <c>x.AsGoType(typeof(slice&lt;Any&#x1D05;&gt;))</c>, and golib takes one that states nothing for the second
/// (<see cref="Stated{T}"/>), so both are answered. Where neither is known the assertion is refused by name
/// (<see cref="Undecided()"/>), so that no program goes on with the wrong answer: in generic code, in a package that an earlier
/// go2cs converted, and in a comparison with a value that the program declares.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class NamedTypeValue
{
    /// <summary>The value, of the managed type that stores it.</summary>
    public object Value { get; }

    /// <summary>The managed type that names the Go type: <see cref="Value"/>'s own with descriptor carriers in it.</summary>
    public Type Type { get; }

    /// <summary>
    /// The type an assertion names that this value is not of: the assertion fails, and its text names this type. Only the
    /// operand of one assertion has it, never a value of the program's.
    /// </summary>
    internal Type? Refuted { get; }

    /// <summary>
    /// The value of an assertion that has asked for its Go type and found it (<see cref="Operand"/>): what is left is to take the value out.
    /// </summary>
    private bool Granted { get; init; }

    /// <summary>The operand itself, or the value of one that an assertion has found to be of the type it names.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static object? Taken(object? target) => target is NamedTypeValue { Granted: true } granted ? granted.Value : target;

    /// <summary>
    /// <paramref name="target"/> as the operand of a type switch: a value whose type is stated beside it (<see cref="DeclaredType"/>) shows it,
    /// so that the C# type pattern of <c>case []chan int:</c> passes a <c>[]&lt;-chan int</c> by.
    /// </summary>
    internal static object SwitchOperand(object target) =>
        DeclaredType.Find(target) is { } declared ? new NamedTypeValue(target, declared) { Granted = true } : target;

    // An assertion has asked already: the type that the C# type argument names is not the one it asked for.
    private readonly bool m_asked;

    private NamedTypeValue(object value, Type type)
    {
        Value = value;
        Type = type;
    }

    private NamedTypeValue(object value, Type type, Type? refuted) : this(value, type)
    {
        Refuted = refuted;
        m_asked = true;
    }

    /// <summary><paramref name="value"/> as an interface holds it, where reflect has the type <paramref name="stated"/> for it.</summary>
    /// <remarks>
    /// One that names the directions of channels alone stays the plain value, with its type beside it (<see cref="DeclaredType"/>), and so
    /// does a value that the program itself declared, wherever reflect read it.
    /// </remarks>
    /// <param name="declared">Whether a variable of the program holds the value, which reflect read and did not make.</param>
    public static object Of(object value, Type? stated, bool declared = false)
    {
        if (!GoReflect.IsBuiltOverCarrier(stated) || !GoReflect.StoredTypeOf(stated).IsInstanceOfType(value) || DeclaredType.Find(value) == stated)
            return value;

        if (!declared && GoReflect.NamesInterface(stated))
            return new NamedTypeValue(value, stated);

        return value is INilPointer { IsNilPointer: true } ? GoReflect.DeclaredNilPointer(value, stated) : DeclaredType.State(value, stated);
    }

    /// <summary>
    /// The operand of an assertion that names the Go type <paramref name="named"/>: the stored value where it is of that type,
    /// and one that no assertion matches where it is of another. Every other value is its own operand, and so is an operand.
    /// </summary>
    internal static object? Operand(object? target, Type named)
    {
        object? value = target;

        while (value is IInterfaceAdapter { Value: { } inner })
            value = inner;

        Type? type = value switch
        {
            NamedTypeValue wrapped => wrapped.Type,
            NilFuncValue nilFunc when GoReflect.IsBuiltOverCarrier(nilFunc.Type) => nilFunc.Type,
            _ => DeclaredType.Find(value)
        };

        if (type is null || value is NamedTypeValue { m_asked: true })
            return target;

        object stored = (value as NamedTypeValue)?.Value ?? value!;

        if (type == named && stored is NilFuncValue)
            return GoReflect.CanonicalNilFunc(GoReflect.StoredTypeOf(type));

        bool declared = value is NilFuncValue { Declared: true } or not (NilFuncValue or NamedTypeValue { Granted: false });

        if (type == named)
            return declared ? new NamedTypeValue(stored, type, null) { Granted = true } : stored;

        // Two managed types with one Go name: a func type may be built in more than one way. It stays undecided, but for a value that
        // the program declared.
        if (GoReflect.GoTypeName(type) != GoReflect.GoTypeName(named))
            return new NamedTypeValue(stored, type, named);

        return new NamedTypeValue(stored, type, null) { Granted = declared };
    }

    /// <summary>The stored value where it is of the Go type <paramref name="named"/>, and <paramref name="target"/> itself where not.</summary>
    internal static object? OperandOf(object? target, Type named) =>
        Operand(target, named) is var operand and not NamedTypeValue ? operand : target;

    /// <summary><see cref="Operand"/> for an assertion to <typeparamref name="T"/> that names no other type.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static object? Stated<T>(object? target) =>
        !GoReflect.CarriersInUse || typeof(T).IsInterface || typeof(T) == typeof(object) ? target : Operand(target, typeof(T));

    /// <summary>Whether this value refuses to say if it is of the managed type <paramref name="stored"/>, which stores it.</summary>
    internal bool IsUndecided(Type stored) => Refuted is null && !Granted && StoredType == stored;

    // A nil func's value is golib's carrier of its type.
    private Type StoredType => Value is NilFuncValue ? GoReflect.StoredTypeOf(Type) : Value.GetType();

    /// <summary>The refusal of an assertion, or a comparison, that asks which of the two types this value has.</summary>
    internal PanicException Undecided() => Undecided(Type, StoredType, GoReflect.KindOf(Type) == GoReflect.Array ? GoReflect.ArrayDimsOfValue(Value) : null);

    /// <summary>The same for a nil func of the type <paramref name="named"/>, which <paramref name="stored"/> stores.</summary>
    internal static PanicException Undecided(Type named, Type stored, nint[]? dims = null) =>
        new($"go2cs: a value of type {GoReflect.GoTypeName(named, dims)} met the type {GoReflect.GoTypeName(stored, dims)}, and the converted program does not tell the two apart");
}
