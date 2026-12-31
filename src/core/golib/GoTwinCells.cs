// GoTwinCells.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Runtime.CompilerServices;

namespace go.golib;

// Layout TWINS of golib's generic structs: a struct field that closes a cycle .NET cannot load is STORED as one of
// these and read and written as the generic struct it twins.
//
// .NET's type loader refuses a value type that reaches itself through another value type and a generic struct
// (dotnet/runtime#130068): Go's `type Messages struct{ List []Message }` beside `Message{ L1 MessageL1 }` and
// `MessageL1{ Messages Messages }` throws TypeLoadException as C# structs. The trigger is the field's DECLARED type
// naming a type being loaded through a generic struct's type argument; layout plays no part. None of slice<T>,
// array<T>, map<K,V> or channel<T> has a layout that depends on its type arguments (an array or a class reference,
// then integers), so a non-generic struct with the same fields in the same order has the same layout, and the field
// can be stored as it and reinterpreted in place (Unsafe.As) with no copy and no allocation. The converter declares
// the field `[GoTwinField(typeof(slice<Message>), "List")] internal GoSliceCell ᵂList;` and the Go field as a get/set
// VALUE property of the same name in the struct, so a write through a struct that is not a variable stays the compile
// error the plain field gives (CS1612), never a write to a temporary. GolibTests pins every twin against its generic,
// field by field (GoTwinCellsLayoutTests): a change to a generic struct's fields fails there by name.

/// <summary>The layout twin of <see cref="slice{T}"/>: its backing array, low, length, capacity and native base.</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public struct GoSliceCell
{
    internal object? m_array;
    internal nint m_low;
    internal nint m_length;
    internal nint m_capacity;
    internal nuint m_nativeBase;
}

/// <summary>The layout twin of <see cref="array{T}"/>: its backing array and the window it occupies.</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public struct GoArrayCell
{
    internal object? m_array;
    internal int m_low;
    internal int m_length;
}

/// <summary>The layout twin of <see cref="map{TKey, TValue}"/>: its one store reference.</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public struct GoMapCell
{
    internal object? m_map;
}

/// <summary>The layout twin of <see cref="channel{T}"/>: its core and its direction cargo.</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public struct GoChanCell
{
    internal object? m_core;
    internal object? m_cargo;
}

/// <summary>
/// The typed doors between a twin and the generic struct it twins. Each pairs a twin with its own generic only, so a
/// mismatched pairing is a compile error rather than a reinterpretation of the wrong layout.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoTwin
{
    /// <summary>The <see cref="slice{T}"/> a <see cref="GoSliceCell"/> stores, by reference.</summary>
    public static ref slice<T> Slice<T>(ref GoSliceCell cell) => ref Unsafe.As<GoSliceCell, slice<T>>(ref cell);

    /// <summary>The <see cref="array{T}"/> a <see cref="GoArrayCell"/> stores, by reference.</summary>
    public static ref array<T> Array<T>(ref GoArrayCell cell) => ref Unsafe.As<GoArrayCell, array<T>>(ref cell);

    /// <summary>The <see cref="map{TKey, TValue}"/> a <see cref="GoMapCell"/> stores, by reference.</summary>
    public static ref map<TKey, TValue> Map<TKey, TValue>(ref GoMapCell cell) where TKey : notnull =>
        ref Unsafe.As<GoMapCell, map<TKey, TValue>>(ref cell);

    /// <summary>The <see cref="channel{T}"/> a <see cref="GoChanCell"/> stores, by reference.</summary>
    public static ref channel<T> Chan<T>(ref GoChanCell cell) => ref Unsafe.As<GoChanCell, channel<T>>(ref cell);

    /// <summary>
    /// The generic struct that a field stores over a stand-in, by reference: a <c>Wrap&lt;A&gt;</c> kept as a
    /// <c>Wrap&lt;EmptyStruct&gt;</c>, where <c>A</c> reaches itself through the field. The struct holds nothing of its type
    /// argument by value there, or <c>A</c> would hold itself, so the two have one layout.
    /// </summary>
    /// <typeparam name="TCell">The stored struct.</typeparam>
    /// <typeparam name="T">The same generic struct at the Go type's arguments.</typeparam>
    /// <param name="cell">The storage.</param>
    public static ref T Shape<TCell, T>(ref TCell cell) where TCell : struct where T : struct => ref Unsafe.As<TCell, T>(ref cell);

    /// <summary>The storage holding <paramref name="value"/>: such a field's initializer.</summary>
    public static TCell ShapeCell<TCell, T>(T value) where TCell : struct where T : struct => Unsafe.As<T, TCell>(ref value);

    // The cell holding a value: a twin field's initializer (an array's `new(N)`, a channel's direction stamp).

    /// <summary>The <see cref="GoSliceCell"/> holding <paramref name="value"/>.</summary>
    public static GoSliceCell SliceCell<T>(slice<T> value) => Unsafe.As<slice<T>, GoSliceCell>(ref value);

    /// <summary>The <see cref="GoArrayCell"/> holding <paramref name="value"/>.</summary>
    public static GoArrayCell ArrayCell<T>(array<T> value) => Unsafe.As<array<T>, GoArrayCell>(ref value);

    /// <summary>The <see cref="GoMapCell"/> holding <paramref name="value"/>.</summary>
    public static GoMapCell MapCell<TKey, TValue>(map<TKey, TValue> value) where TKey : notnull =>
        Unsafe.As<map<TKey, TValue>, GoMapCell>(ref value);

    /// <summary>The <see cref="GoChanCell"/> holding <paramref name="value"/>.</summary>
    public static GoChanCell ChanCell<T>(channel<T> value) => Unsafe.As<channel<T>, GoChanCell>(ref value);

    /// <summary>
    /// The value of a twin read through reflection (a boxed cell), boxed as the generic struct it stores:
    /// <paramref name="logical"/> is that struct's closed type (the <see cref="GoTwinFieldAttribute"/>'s). The
    /// layouts are identical, so the cell's bytes are boxed as the logical type unchanged, with no generic method to
    /// close at run time.
    /// </summary>
    internal static object Rebox(object cell, Type logical) => cell switch
    {
        GoSliceCell => RuntimeHelpers.Box(ref Unsafe.As<GoSliceCell, byte>(ref Unsafe.Unbox<GoSliceCell>(cell)), logical.TypeHandle)!,
        GoArrayCell => RuntimeHelpers.Box(ref Unsafe.As<GoArrayCell, byte>(ref Unsafe.Unbox<GoArrayCell>(cell)), logical.TypeHandle)!,
        GoMapCell => RuntimeHelpers.Box(ref Unsafe.As<GoMapCell, byte>(ref Unsafe.Unbox<GoMapCell>(cell)), logical.TypeHandle)!,
        GoChanCell => RuntimeHelpers.Box(ref Unsafe.As<GoChanCell, byte>(ref Unsafe.Unbox<GoChanCell>(cell)), logical.TypeHandle)!,
        // A generic struct over a stand-in (Shape): the same generic type at the Go type's arguments.
        ValueType when IsShapeOf(cell.GetType(), logical) => RuntimeHelpers.Box(ref Unsafe.As<RawBox>(cell).Data, logical.TypeHandle)!,
        _ => throw new ArgumentException($"go2cs: {cell.GetType().FullName} is not a layout twin", nameof(cell))
    };

    /// <summary>The twin of a boxed generic struct value (its inverse): what reflection stores into a twin field.</summary>
    internal static object Unbox(object value, Type cell)
    {
        ref byte data = ref Unsafe.As<RawBox>(value).Data;
        return RuntimeHelpers.Box(ref data, cell.TypeHandle)!;
    }

    private static bool IsShapeOf(Type cell, Type logical) =>
        cell.IsGenericType && logical.IsGenericType && cell.GetGenericTypeDefinition() == logical.GetGenericTypeDefinition();

    // The first field of every boxed value starts right after the object header: a boxed struct's bytes.
    private sealed class RawBox
    {
        public byte Data;
    }
}

/// <summary>
/// Marks a struct field the converter stores as a layout twin (<see cref="GoSliceCell"/> and the rest): the Go
/// field's name and the generic struct it stores. golib reads the field through this, so reflection, printing,
/// equality and the rest see the Go field, never the twin. A field of a GENERIC struct whose type mentions a type
/// parameter names the unbound generic (<c>typeof(slice&lt;&gt;)</c>), since C# refuses a type parameter in an attribute
/// argument (CS0416); its closed type is the type of the property named <see cref="GoName"/> beside it, which
/// <c>GoReflect.TwinLogicalType</c> reads. A named slice or channel type's own value, twinned under
/// <see cref="GoTwinValueAttribute"/>, is the field named <c>m_value</c>.
/// </summary>
[AttributeUsage(AttributeTargets.Field, AllowMultiple = false, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoTwinFieldAttribute(Type logical, string goName) : Attribute
{
    /// <summary>The generic struct the field stores (slice<T>, array<T>, map<K,V> or channel<T>), or its unbound form.</summary>
    public Type Logical { get; } = logical;

    /// <summary>The Go field's name, or <c>m_value</c> for a named type's own value.</summary>
    public string GoName { get; } = goName;
}

/// <summary>
/// Marks a named slice or channel type whose OWN value closes a struct cycle .NET cannot load (<c>type Nodes []Node</c>
/// under <c>type Node struct{ Kids Nodes }</c>). go2cs-gen stores the wrapper's value as its layout twin,
/// <c>[GoTwinField(typeof(slice&lt;Node&gt;), "m_value")] GoSliceCell ᵂm_value</c>, behind a private ref property named
/// <c>m_value</c> that only the generated wrapper's own code names.
/// </summary>
[AttributeUsage(AttributeTargets.Struct, AllowMultiple = false, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoTwinValueAttribute : Attribute;
