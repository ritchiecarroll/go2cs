// GoReflect.TwinFields.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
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

    /// <summary>The Go type of a struct field: the generic struct a twin stores, else the field's own type.</summary>
    internal static Type GoFieldTypeOf(FieldInfo field) => TwinFieldOf(field)?.Logical ?? field.FieldType;

    /// <summary>The Go name of a struct field as its C# field spells it: a twin's Go name, else the field's name.</summary>
    internal static string GoFieldNameOf(FieldInfo field) => TwinFieldOf(field)?.GoName ?? field.Name;

    /// <summary>A struct field's value as its Go type: a twin's cell reboxed as the generic struct it stores.</summary>
    internal static object? GetGoFieldValue(FieldInfo field, object target)
    {
        object? value = field.GetValue(target);

        return value is not null && TwinFieldOf(field) is { } twin ? GoTwin.Rebox(value, twin.Logical) : value;
    }

    /// <summary>Stores a value of the field's Go type: into a twin, as the cell holding it.</summary>
    internal static void SetGoFieldValue(FieldInfo field, object target, object? value)
    {
        if (value is not null && TwinFieldOf(field) is not null)
            value = GoTwin.Unbox(value, field.FieldType);

        field.SetValue(target, value);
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
