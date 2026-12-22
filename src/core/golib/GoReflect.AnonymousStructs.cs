// GoReflect.AnonymousStructs.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using go.golib;

namespace go;

// -------- one Go anonymous struct type, several C# structs --------
//
// Go has one type for every `struct{ X, Y int }` a program writes. The converter lifts it to a C# struct in each function
// that spells it, so an assertion can meet a value of another lift of its own type. These two answer that assertion:
// whether the two lifts are the same Go type, and the value as the lift the assertion names.

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<(Type, Type), bool> s_identicalAnonymousStructs = new();

    /// <summary>
    /// Whether two C# types are lifts of one Go anonymous struct type: the same fields in the same order, each with the
    /// same name, type, tag and embedding, and declared by the same package when any field is unexported.
    /// </summary>
    internal static bool AreIdenticalAnonymousStructs(Type a, Type b)
    {
        return a == b || s_identicalAnonymousStructs.GetOrAdd((a, b), static pair => identicalAnonymousStructs(pair.Item1, pair.Item2));
    }

    private static bool identicalAnonymousStructs(Type a, Type b)
    {
        // A type declared inside a function is lifted with the same marker, and is a defined type: identical only to itself.
        if (!isAnonymousStruct(a) || !isAnonymousStruct(b))
            return false;

        GoFieldInfo[] fieldsOfA = GoFields(a), fieldsOfB = GoFields(b);

        if (fieldsOfA.Length != fieldsOfB.Length)
            return false;

        for (int i = 0; i < fieldsOfA.Length; i++)
        {
            GoFieldInfo fa = fieldsOfA[i], fb = fieldsOfB[i];

            if (fa.Name != fb.Name || fa.Tag != fb.Tag || fa.Embedded != fb.Embedded || fa.DescriptorSelf != fb.DescriptorSelf ||
                directionOf(fa) != directionOf(fb) || !sameKnownDims(fa.ArrayDims, fb.ArrayDims) || !sameKnownDims(fa.KeyDims, fb.KeyDims))
                return false;

            if (fa.Type != fb.Type && !AreIdenticalAnonymousStructs(fa.Type, fb.Type))
                return false;

            if (!fa.Exported && GoPackagePath(a) != GoPackagePath(b))
                return false;
        }

        return true;

        static GoChanDir directionOf(GoFieldInfo field) => field.ChanDir == GoChanDir.Unstamped ? GoChanDir.Both : field.ChanDir;

        // An array length golib does not know is not evidence of a different type.
        static bool sameKnownDims(nint[]? x, nint[]? y) => x is null || y is null || x.AsSpan().SequenceEqual(y);
    }

    private static bool isAnonymousStruct(Type type) => type.IsValueType && type.IsDynamicType() && goLocalNameOf(type) is null;

    /// <summary>
    /// Copies every field of <paramref name="source"/> into <paramref name="destination"/>, a boxed instance of another lift
    /// of the same Go struct type (<see cref="AreIdenticalAnonymousStructs"/>).
    /// </summary>
    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [UnconditionalSuppressMessage("Trimming", "IL2075", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static void CopyAnonymousStruct(object source, object destination)
    {
        Type sourceType = source.GetType();

        // The lookup spans nonpublic fields: an unexported Go field emits `internal`.
        foreach (FieldInfo field in destination.GetType().GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic))
        {
            object? value = GetGoFieldValue(GoFieldNamed(sourceType, GoFieldNameOf(field))!, source);

            // A field whose own type is an anonymous struct has a lift on each side too.
            if (value is not null && value.GetType() != field.FieldType && AreIdenticalAnonymousStructs(value.GetType(), field.FieldType))
            {
                object nested = Activator.CreateInstance(field.FieldType)!;
                CopyAnonymousStruct(value, nested);
                value = nested;
            }

            SetGoFieldValue(field, destination, value);
        }
    }
}
