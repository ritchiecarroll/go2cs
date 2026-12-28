// TypeExtensions.EmbeddedMethods.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Reflection;

namespace go.golib;

// -------- a method that a struct promotes from another package's struct --------
//
//	type U struct{ lib.T }		// lib.T has the method m()
//
// U has m, which only lib can name, and lib asks for it: v.(interface{ m() string }) in lib holds. go2cs writes a forwarder for each EXPORTED
// method that U promotes and none for m, so U's own methods do not show it. Where the converter knows the interface, it writes a record for the
// pair, and the assertion finds the adapter. It cannot know an interface that lib does not export, a literal, or the type of a struct without a
// name. Those are asked here, on a miss alone: the answer for a type and an interface is kept.
//
// THE RULE IS GO'S (spec, Selectors; go/types lookupFieldOrMethod). Of the fields and methods with the name, the one at the shallowest depth
// counts, and there must be one alone at that depth. An unexported name is the name in its package: U's own m, or another package's, is another
// method and hides nothing. A type that is reached a second time at a greater depth is not asked again, and one that is reached twice at one depth
// counts twice. The converter has the same rule from go/types, for the forwarders of the exported methods; the behavioral row ForeignPromotionAtRunTime
// asks both of the same structs.

public static partial class TypeExtensions
{
    /// <summary>A method that a type promotes, and the embedded fields that lead to the type or interface that declares it.</summary>
    internal sealed class EmbeddedMethod(GoReflect.GoFieldInfo[] path, MethodInfo method)
    {
        /// <summary>The method: an extension method of its receiver, or a member of an embedded interface.</summary>
        internal MethodInfo Method => method;

        /// <summary>Whether the method belongs to an interface that is embedded.</summary>
        internal bool OfInterface => !method.IsStatic;

        /// <summary>Whether the method takes a pointer, which has to come from the value: it is one, or a field on the way is.</summary>
        internal bool TakesPointer { get; } = method.IsStatic && method.GetParameters()[0].ParameterType is { IsGenericType: true } receiver && receiver.GetGenericTypeDefinition() == typeof(ж<>);

        /// <summary>Whether Go counts the method to the method set of the value, or only to that of a pointer to it.</summary>
        internal bool IsInMethodSet(bool ofPointer) =>
            !TakesPointer || ofPointer || System.Array.Exists(path, static field => IsPointer(field.Type));

        /// <summary>Whether the method is of a type that the value embeds, and not the value's own.</summary>
        internal bool IsOfEmbedded => path.Length > 0;

        /// <summary>The receiver that the method is called with for <paramref name="target"/>, a value or a pointer to one.</summary>
        internal object? Receiver(object? target, bool isPointer)
        {
            object? current = target;

            foreach (GoReflect.GoFieldInfo field in path)
            {
                if (isPointer && !TakesPointer)
                    (current, isPointer) = (Pointee(current), false);

                // Where the method takes a pointer, the way goes by pointers from the first one on, so that a store reaches the program's value.
                current = isPointer ? GoReflect.FieldAliasBox(NotNil(current), field) : field.Read(current!);

                if (IsPointer(field.Type))
                    (current, isPointer) = (isPointer ? GoReflect.ReadPointerSlot(current!) : current, true);
            }

            if (OfInterface)
                return (isPointer ? GoReflect.ReadPointerSlot(current!) : current) ?? throw RuntimeErrorPanic.NilPointerDereference();

            return isPointer && !TakesPointer ? Pointee(current) : current;
        }

        private static object? Pointee(object? pointer) => GoReflect.ReadPointerSlot(NotNil(pointer));

        private static object NotNil(object? pointer) =>
            pointer is null or INilPointer { IsNilPointer: true } ? throw RuntimeErrorPanic.NilPointerDereference() : pointer;
    }

    private static readonly ConcurrentDictionary<(Type, MethodInfo), EmbeddedMethod?> s_embeddedMethods = new();

    private static bool IsPointer(Type type) => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>);

    /// <summary>
    /// The method of another package that a value of <paramref name="element"/>, or a pointer to one, has for the unexported method
    /// <paramref name="wanted"/> of an interface, by its embedded fields; null where Go finds none.
    /// </summary>
    internal static EmbeddedMethod? FindEmbeddedMethod(Type element, bool isPointer, MethodInfo wanted)
    {
        string name = GoNameAttribute.GoNameOf(wanted);

        if (name.Length == 0 || char.IsUpper(name[0]) || GoReflect.KindOf(element) != GoReflect.Struct)
            return null;

        return s_embeddedMethods.GetOrAdd((element, wanted), static key => LookUpEmbeddedMethod(key.Item1, key.Item2)) is { } found && found.IsInMethodSet(isPointer) ? found : null;
    }

    /// <summary>Whether <paramref name="method"/> is the one that the interface asks for by <paramref name="name"/>, where that name is of a package.</summary>
    internal static bool IsMethodOf(MethodInfo method, Type interfaceType, string name)
    {
        foreach (MethodInfo wanted in interfaceType.GetInterfaceMethods())
        {
            if (wanted.Name == name)
                return UnexportedMethodPackageMatches(wanted, method);
        }

        return true;
    }

    private static EmbeddedMethod? LookUpEmbeddedMethod(Type element, MethodInfo wanted)
    {
        string name = GoNameAttribute.GoNameOf(wanted), package = GoReflect.GoPackageClassPath(wanted.DeclaringType?.DeclaringType);

        if (package.Length == 0)
            return null;

        HashSet<Type> seen = [];
        List<(Type type, GoReflect.GoFieldInfo[] path, bool twice)> level = [(element, [], false)];

        while (level.Count > 0)
        {
            List<(Type type, GoReflect.GoFieldInfo[] path, bool twice)> next = [];
            int count = 0;
            EmbeddedMethod? found = null;

            foreach ((Type type, GoReflect.GoFieldInfo[] path, bool twice) in level)
            {
                if (!seen.Add(type))
                    continue;

                if (type.IsInterface)
                {
                    foreach (MethodInfo method in type.GetInterfaceMethods())
                    {
                        if (!IsSameInterfaceMethod(wanted, method) && !(GoNameAttribute.GoNameOf(method) == name && PackageOfInterfaceMethod(method) == package))
                            continue;

                        count += twice ? 2 : 1;
                        found = IsSameInterfaceMethod(wanted, method) ? new EmbeddedMethod(path, method) : null;
                    }

                    continue;
                }

                if (DeclaredMethod(type, wanted, name, out MethodInfo? declared))
                {
                    count += twice ? 2 : 1;
                    found = declared is null ? null : new EmbeddedMethod(path, declared);
                    continue;
                }

                if (GoReflect.KindOf(type) != GoReflect.Struct)
                    continue;

                foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(type))
                {
                    if (field.Name == name && GoReflect.GoPackageClassPath(field.DeclaringType?.DeclaringType) == package)
                    {
                        count += twice ? 2 : 1;
                        found = null;
                    }

                    if (!field.Embedded)
                        continue;

                    ResolveReceiverElement(field.Type, out Type embedded, out _);
                    int known = next.FindIndex(entry => entry.type == embedded);

                    if (known < 0)
                        next.Add((embedded, [.. path, field], twice));
                    else
                        next[known] = next[known] with { twice = true };
                }
            }

            if (count > 0)
                return count == 1 ? found : null;

            level = next;
        }

        return null;
    }

    // Whether the type itself declares the method, by any signature; declared is it where the signature is the interface's.
    private static bool DeclaredMethod(Type type, MethodInfo wanted, string name, out MethodInfo? declared)
    {
        declared = null;

        // The forms of one method: a type has one of the name in a package. A mark on one of them, that it is a forwarder, is for all.
        List<MethodInfo> forms = GetGoMethodSetCandidates(type, true).FindAll(candidate =>
            (GoMethodNameMatches(candidate, wanted.Name, false) || GoMethodNameMatches(candidate, name, true)) && UnexportedMethodPackageMatches(wanted, candidate));

        if (forms.Count == 0 || forms.Exists(IsForwarder))
            return false;

        foreach (MethodInfo candidate in forms)
        {
            if (IsRefusedGoMethod(candidate))
                throw CannotCloseGoMethod(candidate, type);

            // A by-ref receiver has a twin that takes the pointer, but for a value method that is bound through a copy.
            if (candidate.GetParameters()[0].ParameterType.IsByRef && !IsCopyBoundReceiver(candidate, out _) || !SignaturesMatch(wanted, candidate))
                continue;

            // The value's own form wins over the overload that takes the pointer.
            if (declared is null || IsPointer(declared.GetParameters()[0].ParameterType))
                declared = candidate;
        }

        return true;
    }

    // A method that go2cs-gen or the converter wrote for one that the struct promotes: the type that declares it is further down.
    private static bool IsForwarder(MethodInfo method)
    {
        if (method.DeclaringType is not { } holder || holder.IsDefined(typeof(GoPromotedHostAttribute), false) || method.IsDefined(typeof(GoPromotedFromAttribute), false) ||
            method.IsDefined(typeof(GoPromotedAttribute), false))
        {
            return true;
        }

        // Only a class that is no package's and no method holder has the twins of an embedded interface's methods (MethodPackageClass).
        _ = MethodPackageClass(method);

        return s_promotedHostPackages.TryGetValue(holder, out (Type? package, bool mayHoldTwins) known) && known.mayHoldTwins && PromotedInterfaceMethodPackage(method) is not null;
    }

    private static string PackageOfInterfaceMethod(MethodInfo method) => GoReflect.GoPackageClassPath(method.DeclaringType?.DeclaringType);
}
