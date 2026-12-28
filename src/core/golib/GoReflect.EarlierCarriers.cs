// GoReflect.EarlierCarriers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using go.golib;

namespace go;

// -------- the stored type of a descriptor carrier that an earlier go2cs wrote --------
//
// A package that go2cs 1.26.12.2 or an earlier release compiled runs beside this golib: the module packages accept it. Its carrier of
// `type Any interface{}` has the name alone, [GoLocalName("Any")], and does not say that a value of the type is stored as an object
// (GoLocalNameAttribute.Stored). A type that this program builds over it, slice<Anyᴅ>, then had no container that fits it. The package says it
// in two other places: in the alias that it exports for its importers, [assembly: GoTypeAlias("Any", "object")], and for a type that it does
// not export in the C# type of the struct's field that has the carrier in its record.

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<Type, Type> s_earlierCarriers = new();

    // The stored type of a carrier without one, or null where the package does not say it.
    private static Type? earlierStoredTypeOf(Type carrier) =>
        s_earlierCarriers.TryGetValue(carrier, out Type? learned) ? learned : aliasedTypeOf(carrier);

    // A field of the C# type `stored` has the carrier in its record. Asked before the field's type is handed out.
    private static void learnStoredType(Type carrier, Type stored)
    {
        if (!carrier.IsInterface || carrier == stored || goLocalNameOf(carrier) is not { Stored: null } || !s_earlierCarriers.TryAdd(carrier, stored))
            return;

        // What was answered for it before now said that it is stored as itself.
        foreach (Type known in s_storedTypes.Keys)
        {
            if (mentions(known, carrier))
                s_storedTypes.TryRemove(known, out _);
        }

        static bool mentions(Type type, Type sought) =>
            type == sought || type.IsConstructedGenericType && System.Array.Exists(type.GetGenericArguments(), argument => mentions(argument, sought));
    }

    private static Type? aliasedTypeOf(Type carrier)
    {
        if (goLocalNameOf(carrier) is not { Stored: null })
            return null;

        foreach (GoTypeAliasAttribute alias in carrier.Assembly.GetCustomAttributes<GoTypeAliasAttribute>())
        {
            // The carrier of a type that is declared in a function has another name, though the Go name can be the same.
            if (carrier.Name == alias.Alias + "ᴅ")
                return typeOfCSharpName(alias.TypeName, carrier.Assembly);
        }

        return null;
    }

    private static readonly Dictionary<string, Type> s_csharpKeywords = new()
    {
        ["object"] = typeof(object), ["bool"] = typeof(bool), ["byte"] = typeof(byte), ["sbyte"] = typeof(sbyte), ["short"] = typeof(short), ["ushort"] = typeof(ushort),
        ["int"] = typeof(int), ["uint"] = typeof(uint), ["long"] = typeof(long), ["ulong"] = typeof(ulong), ["nint"] = typeof(nint), ["nuint"] = typeof(nuint),
        ["float"] = typeof(float), ["double"] = typeof(double)
    };

    // The type that such an alias names in C#, go.io_package.Reader or go.lib_package.Gen<nint>, seen from the assembly; null where it is not found.
    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = "A type that was trimmed away is not found, and the carrier stays without a stored type.")]
    [UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = GoTypeRegistry.AotGuardedJustification)]
    private static Type? typeOfCSharpName(string text, Assembly assembly)
    {
        text = text.Trim();

        if (text.StartsWith("global::", StringComparison.Ordinal))
            text = text["global::".Length..];

        if (s_csharpKeywords.TryGetValue(text, out Type? keyword))
            return keyword;

        List<Type> arguments = [];

        if (text.IndexOf('<') is var open and > 0)
        {
            if (text[^1] != '>')
                return null;

            string inner = text[(open + 1)..^1];
            int depth = 0, start = 0;

            for (int i = 0; i <= inner.Length; i++)
            {
                if (i < inner.Length && (inner[i] != ',' || depth > 0))
                {
                    depth += inner[i] is '<' or '(' ? 1 : inner[i] is '>' or ')' ? -1 : 0;
                    continue;
                }

                if (typeOfCSharpName(inner[start..i], assembly) is not { } argument)
                    return null;

                arguments.Add(argument);
                start = i + 1;
            }

            text = $"{text[..open]}`{arguments.Count}";
        }

        text = text.Replace("@", "");

        // A type of a Go package is nested in the package's class; one of golib's is not.
        const string PackageClass = "_package.";

        if (text.IndexOf(PackageClass, StringComparison.Ordinal) is var end and >= 0)
            text = text[..(end + PackageClass.Length - 1)] + "+" + text[(end + PackageClass.Length)..].Replace('.', '+');
        else if (!text.Contains('.'))
            text = "go." + text;

        if (find(assembly) is not { } found)
            return null;

        try
        {
            return arguments.Count == 0 ? found : found.MakeGenericType([.. arguments]);
        }
        catch (Exception ex) when (ex is ArgumentException or NotSupportedException or TypeLoadException)
        {
            return null;
        }

        Type? find(Assembly from)
        {
            if ((from.GetType(text) ?? typeof(GoReflect).Assembly.GetType(text)) is { } near)
                return near;

            foreach (AssemblyName reference in from.GetReferencedAssemblies())
            {
                // Only an assembly that go2cs wrote has a type of a Go package.
                if (reference.Name is null || reference.Name.StartsWith("System", StringComparison.Ordinal))
                    continue;

                try
                {
                    if (Assembly.Load(reference).GetType(text) is { } far)
                        return far;
                }
                catch (Exception ex) when (ex is System.IO.IOException or BadImageFormatException)
                {
                    // One that is not there names nothing.
                }
            }

            return null;
        }
    }
}
