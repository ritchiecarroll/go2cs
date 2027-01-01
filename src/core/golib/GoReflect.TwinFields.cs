// GoReflect.TwinFields.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Reflection;
using go.golib;

namespace go;

// -------- layout-twin fields, for the readers that walk C# fields themselves --------

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<FieldInfo, GoTwinFieldAttribute?> s_twinFields = new();

    /// <summary>
    /// The <see cref="GoTwinFieldAttribute"/> of a struct field the converter stores as a layout twin, or null for any
    /// other field. Such a field's C# type is golib's non-generic cell; its Go type is the generic struct it stores.
    /// </summary>
    internal static GoTwinFieldAttribute? TwinFieldOf(FieldInfo field) =>
        s_twinFields.GetOrAdd(field, static candidate => candidate.GetCustomAttribute<GoTwinFieldAttribute>(false));

    private static readonly ConcurrentDictionary<FieldInfo, Type> s_twinLogicalTypes = new();

    /// <summary>The Go type of a struct field: the generic struct a twin stores, else the field's own type.</summary>
    internal static Type GoFieldTypeOf(FieldInfo field) => TwinFieldOf(field) is { } twin ? TwinLogicalType(field, twin) : field.FieldType;

    /// <summary>The marker before a twin's storage name (<c>ᵂList</c>): the converter's TwinFieldMarker.</summary>
    internal const string TwinStorageMarker = "ᵂ";

    /// <summary>
    /// The name of the property a twin's storage stands behind: the storage's name past the marker, which spells the
    /// field's C# name (<c>ᵂΔKids</c> for a Go field <c>Kids</c> renamed <c>ΔKids</c>), or the Go name for a storage
    /// without it.
    /// </summary>
    internal static string TwinPropertyNameOf(FieldInfo field, GoTwinFieldAttribute twin) =>
        field.Name.StartsWith(TwinStorageMarker, StringComparison.Ordinal) && field.Name.Length > TwinStorageMarker.Length ? field.Name[TwinStorageMarker.Length..] : twin.GoName;

    /// <summary>
    /// The closed generic struct a twin stores. A twin of a GENERIC struct's field, or a generic named slice's own value,
    /// names the unbound generic (C# refuses a type parameter in an attribute argument, CS0416); its closed type is the
    /// type of the property beside the storage (<see cref="TwinPropertyNameOf"/>) on the field's declaring type, which
    /// is closed (a ref property's type is read through its reference).
    /// </summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2080", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static Type TwinLogicalType(FieldInfo field, GoTwinFieldAttribute twin)
    {
        if (!twin.Logical.IsGenericTypeDefinition)
            return twin.Logical;

        return s_twinLogicalTypes.GetOrAdd(field, static (candidate, name) =>
        {
            Type? property = candidate.DeclaringType?.GetProperty(name, BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)?.PropertyType;

            return (property is { IsByRef: true } ? property.GetElementType() : property) ??
                throw new InvalidOperationException($"layout twin {candidate.DeclaringType}.{candidate.Name} has no property {name} to close its type");
        }, TwinPropertyNameOf(field, twin));
    }

    /// <summary>The Go name of a struct field as its C# field spells it: a twin's Go name, else the field's name.</summary>
    internal static string GoFieldNameOf(FieldInfo field) => TwinFieldOf(field)?.GoName ?? field.Name;

    /// <summary>A struct field's value as its Go type: a twin's cell reboxed as the generic struct it stores.</summary>
    internal static object? GetGoFieldValue(FieldInfo field, object target)
    {
        object? value = field.GetValue(target);

        return value is not null && TwinFieldOf(field) is { } twin ? GoTwin.Rebox(value, TwinLogicalType(field, twin)) : value;
    }

    /// <summary>Stores a value of the field's Go type: into a twin, as the cell holding it.</summary>
    internal static void SetGoFieldValue(FieldInfo field, object target, object? value)
    {
        if (value is not null && TwinFieldOf(field) is not null)
            value = GoTwin.Unbox(value, field.FieldType);

        field.SetValue(target, value);
    }

    /// <summary>Whether the walk from a struct, or a pointer to one, down its embedded fields ends at nil or passes a nil pointer.</summary>
    internal static bool HoldsNilEmbed<T>(T source, string[] embeds)
    {
        object? value = source;

        foreach ((FieldInfo? field, bool isTwin) in EmbedPath<T>.Of(embeds))
        {
            if (value is null or INilPointer { IsNilPointer: true })
                return true;

            if (value is INilPointer && ReadPointerSlot(value) is { } pointee)
                value = pointee;

            if (field is null)
                return false;

            value = isTwin ? GetGoFieldValue(field, value) : field.GetValue(value);
        }

        return value is null;
    }

    /// <summary>
    /// The type a path goes on from, here so that it is compiled once (GenericSharedCodeTests).
    /// </summary>
    private static class EmbedPath
    {
        internal static Type Pointee(Type type) =>
            TryBoxPointee(type, out Type? pointee) ? pointee : type;
    }

    /// <summary>
    /// A copy of a struct whose pointers down its embedded fields point at copies, so that no later write reaches what lies at the
    /// end. Panics where one of them, or an interface at the end, is nil.
    /// </summary>
    internal static T BindEmbed<T>(T source, string[] embeds)
    {
        return (T)bind(source, EmbedPath<T>.Of(embeds));

        static object bind(object? value, ReadOnlySpan<(FieldInfo? Field, bool IsTwin)> path)
        {
            if (value is null or INilPointer { IsNilPointer: true })
                throw RuntimeErrorPanic.NilPointerDereference();

            if (value is INilPointer && ReadPointerSlot(value) is { } pointee)
                return NewPointerBox(pointee.GetType(), bind(pointee, path));

            if (path.IsEmpty)
                return value is IGoValueClone clone ? clone.Clone() : value;

            FieldInfo field = path[0].Field ?? throw new InvalidOperationException($"an embedded field of {value.GetType()} was removed by trimming: its method cannot be bound");

            // value is a box of its own: the caller's copy, or the one that was read from a pointer or a field.
            SetGoFieldValue(field, value, bind(GetGoFieldValue(field, value), path[1..]));

            return value;
        }
    }

    // The fields of such a walk, found by name once for each struct type and list of embeds: a type has few of them, and the
    // converter writes the names as literals, so the list is found by reference. A field that trimming removed ends the path
    // with null.
    private static class EmbedPath<T>
    {
        private static (string[] Embeds, (FieldInfo? Field, bool IsTwin)[] Fields)[] s_paths = [];

        internal static (FieldInfo? Field, bool IsTwin)[] Of(string[] embeds)
        {
            foreach ((string[] known, (FieldInfo?, bool)[] fields) in s_paths)
            {
                if (known.AsSpan().SequenceEqual(embeds))
                    return fields;
            }

            List<(FieldInfo?, bool)> path = [];
            Type type = EmbedPath.Pointee(typeof(T));

            foreach (string embed in embeds)
            {
                FieldInfo? field = GoFieldNamed(type, embed);
                path.Add((field, field is not null && TwinFieldOf(field) is not null));

                if (field is null)
                    break;

                type = EmbedPath.Pointee(GoFieldTypeOf(field));
            }

            (FieldInfo?, bool)[] found = [.. path];

            // Two threads may each add a path, and one of them be lost: the next call finds it again.
            s_paths = [.. s_paths, (embeds, found)];

            return found;
        }
    }

    /// <summary>The instance field of <paramref name="type"/> holding the Go field <paramref name="goName"/>, twin or not.</summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static FieldInfo? GoFieldNamed(Type type, string goName)
    {
        const BindingFlags Instance = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic;

        if (type.GetField(goName, Instance) is { } direct && TwinFieldOf(direct) is null)
            return direct;

        foreach (FieldInfo field in type.GetFields(Instance))
        {
            if (TwinFieldOf(field) is { } twin && twin.GoName == goName)
                return field;
        }

        return null;
    }
}
