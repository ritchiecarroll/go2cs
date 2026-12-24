// GoReflect.MemberRecords.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using go.golib;

namespace go;

// -------- member records ([GoMemberRecord], the comment-carried member facts) --------

public static partial class GoReflect
{
    private const BindingFlags DeclaredFields = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.DeclaredOnly;

    private static readonly ConcurrentDictionary<Type, GoMemberRecordAttribute[]> s_memberRecords = new();

    /// <summary>
    /// The <see cref="GoMemberRecordAttribute"/>s go2cs-gen generated on <paramref name="type"/>, each checked
    /// against the member it names when first read: a record naming a member the type does not declare, or one
    /// that cannot hold its fact, is refused BY NAME rather than applied.
    /// </summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static GoMemberRecordAttribute[] MemberRecords(Type type) =>
        s_memberRecords.GetOrAdd(type, static declaring =>
        {
            GoMemberRecordAttribute[] records = (GoMemberRecordAttribute[])declaring.GetCustomAttributes(typeof(GoMemberRecordAttribute), false);

            foreach (GoMemberRecordAttribute record in records)
            {
                switch (record.Fact)
                {
                    case GoMemberFact.Embedded:
                        if (declaring.GetField(record.Member, DeclaredFields) is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records '{record.Member}' as an embedded field, but {declaring.Name} declares no field of that name");

                        break;

                    case GoMemberFact.Tag:
                        if (declaring.GetField(record.Member, DeclaredFields) is null && declaring.GetProperty(record.Member, DeclaredFields) is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records a struct tag for '{record.Member}', but {declaring.Name} declares no field or embedded-field property of that name");

                        if (record.Value is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records a struct tag for '{record.Member}' with no tag");

                        break;

                    case GoMemberFact.Dims:
                        if (declaring.GetField(record.Member, DeclaredFields) is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records array dims for '{record.Member}', but {declaring.Name} declares no field of that name");

                        if (record.Dims is not { Length: > 0 })
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records array dims for '{record.Member}' with no dims");

                        break;

                    case GoMemberFact.KeyDims:
                        if (declaring.GetField(record.Member, DeclaredFields) is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records map key dims for '{record.Member}', but {declaring.Name} declares no field of that name");

                        if (record.Dims is not { Length: > 0 })
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records map key dims for '{record.Member}' with no dims");

                        break;

                    case GoMemberFact.Descriptor:
                        if (declaring.GetField(record.Member, DeclaredFields) is null)
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records a descriptor carrier for '{record.Member}', but {declaring.Name} declares no field of that name");

                        if (record.Carrier is not { IsInterface: true })
                            throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} records a descriptor carrier for '{record.Member}' that is not an interface ({record.Carrier?.FullName ?? "none"})");

                        break;

                    default:
                        throw new InvalidOperationException($"go2cs: [GoMemberRecord] on {declaring.FullName} for '{record.Member}' carries an unknown fact ({(byte)record.Fact})");
                }
            }

            return records;
        });

    /// <summary>
    /// Whether <paramref name="field"/> is a Go EMBEDDED field stated by hand ([GoEmbedded]) or by the
    /// converter's <c>/*embed*/</c> comment, which go2cs-gen records on the declaring type.
    /// </summary>
    internal static bool FieldIsEmbedded(FieldInfo field)
    {
        if (field.IsDefined(typeof(GoEmbeddedAttribute), false))
            return true;

        if (field.DeclaringType is not { } declaring)
            return false;

        foreach (GoMemberRecordAttribute record in MemberRecords(declaring))
        {
            if (record.Fact == GoMemberFact.Embedded && record.Member == field.Name)
                return true;
        }

        return false;
    }

    /// <summary>
    /// The Go struct tag <paramref name="member"/> of <paramref name="declaring"/> carries in the converter's tag
    /// comment, which go2cs-gen records on the type, or null when there is no such record.
    /// </summary>
    internal static string? RecordedTag(Type declaring, string member)
    {
        foreach (GoMemberRecordAttribute record in MemberRecords(declaring))
        {
            if (record.Fact == GoMemberFact.Tag && record.Member == member)
                return record.Value;
        }

        return null;
    }

    /// <summary>
    /// The Go array dims <paramref name="field"/> carries in the converter's dims comment, which go2cs-gen
    /// records on its declaring type, or null when there is no such record.
    /// </summary>
    internal static long[]? RecordedDims(FieldInfo field)
    {
        if (field.DeclaringType is not { } declaring)
            return null;

        foreach (GoMemberRecordAttribute record in MemberRecords(declaring))
        {
            if (record.Fact == GoMemberFact.Dims && record.Member == field.Name)
                return record.Dims;
        }

        return null;
    }

    /// <summary>
    /// The Go array dims of <paramref name="field"/>'s map KEY, which the converter's key dims comment states and
    /// go2cs-gen records on its declaring type, or null when there is no such record.
    /// </summary>
    internal static long[]? RecordedKeyDims(FieldInfo field)
    {
        if (field.DeclaringType is not { } declaring)
            return null;

        foreach (GoMemberRecordAttribute record in MemberRecords(declaring))
        {
            if (record.Fact == GoMemberFact.KeyDims && record.Member == field.Name)
                return record.Dims;
        }

        return null;
    }

    /// <summary>
    /// The DESCRIPTOR CARRIER <paramref name="field"/>'s Go type has, which the converter records on its declaring
    /// type (<see cref="GoMemberFact.Descriptor"/>), or null when there is no such record.
    /// </summary>
    internal static Type? RecordedDescriptorCarrier(FieldInfo field)
    {
        if (field.DeclaringType is not { } declaring)
            return null;

        foreach (GoMemberRecordAttribute record in MemberRecords(declaring))
        {
            if (record.Fact == GoMemberFact.Descriptor && record.Member == field.Name)
                return record.Carrier;
        }

        return null;
    }

    private const BindingFlags DeclaredMethods = BindingFlags.Static | BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.DeclaredOnly;

    private static readonly ConcurrentDictionary<Type, Dictionary<MethodInfo, long[]?[]>> s_paramDimsRecords = new();

    /// <summary>
    /// The <see cref="GoParamDimsAttribute"/>s go2cs-gen generated on <paramref name="type"/>, each resolved to
    /// the one method it names when the type is first read: per method, one entry per parameter, null where a
    /// parameter has no record.
    /// </summary>
    /// <remarks>
    /// A record is refused BY NAME, never applied, when it matches no method <paramref name="type"/> declares or
    /// more than one, when its position is not one of the method's parameters, or when that parameter's type is
    /// not an array or a pointer to one: the comment the generator read and the signature the compiler built
    /// have drifted apart, and a dims-less answer would be silent.
    /// </remarks>
    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Every method a [GoParamDims] record names is kept by go2cs-gen's MemberRecordGenerator: an empty module " +
                        "initializer in the same package class carries a DynamicDependency for each recorded method (trim stage 3b, " +
                        "docs/PLAN-golib-full-trim.md section 9.6), and GenTests' MemberRecordGeneratorTests.EveryParamDimsRecordedMethodIsKeptForTrimming checks every record has one. " +
                        "A method no record names is never looked up here.")]
    internal static Dictionary<MethodInfo, long[]?[]> ParamDimsRecords(Type type) =>
        s_paramDimsRecords.GetOrAdd(type, static declaring =>
        {
            Dictionary<MethodInfo, long[]?[]> resolved = new();

            foreach (GoParamDimsAttribute record in (GoParamDimsAttribute[])declaring.GetCustomAttributes(typeof(GoParamDimsAttribute), false))
            {
                MethodInfo? target = null;

                foreach (MethodInfo method in declaring.GetMethods(DeclaredMethods))
                {
                    if (!SignatureMatches(method, record.Method, record.ParameterTypes, record.Receiver))
                        continue;

                    if (target is not null)
                        throw new InvalidOperationException($"go2cs: [GoParamDims] on {declaring.FullName} for '{record.Method}' matches more than one method of that name and signature");

                    target = method;
                }

                if (target is null)
                    throw new InvalidOperationException($"go2cs: [GoParamDims] on {declaring.FullName} records array dims for '{record.Method}', but {declaring.Name} declares no method of that name and signature");

                ParameterInfo[] parameters = target.GetParameters();

                if (record.Position < 0 || record.Position >= parameters.Length)
                    throw new InvalidOperationException($"go2cs: [GoParamDims] on {declaring.FullName} records array dims for parameter {record.Position} of '{record.Method}', which has {parameters.Length} parameters");

                Type parameterType = parameters[record.Position].ParameterType;

                if (parameterType.IsByRef)
                    parameterType = parameterType.GetElementType()!;

                if (record.Dims.Length == 0 || !(KindOf(parameterType) == Array || parameterType.IsGenericType && parameterType.GetGenericTypeDefinition() == typeof(ж<>) && KindOf(parameterType.GetGenericArguments()[0]) == Array))
                    throw new InvalidOperationException($"go2cs: [GoParamDims] on {declaring.FullName} records array dims for parameter {record.Position} of '{record.Method}', whose type {parameterType.FullName} is not an array or a pointer to one");

                if (!resolved.TryGetValue(target, out long[]?[]? dims))
                {
                    dims = new long[]?[parameters.Length];
                    resolved[target] = dims;
                }

                dims[record.Position] = record.Dims;
            }

            shareWithBoxForms(declaring.GetMethods(DeclaredMethods), resolved);
            return resolved;
        });

    // A pointer method the converter emits as `M(this ref T)` is recorded in that form. go2cs-gen writes its `M(this ж<T>)`
    // form beside it, the one a method set and a method expression hold, so the record describes that one too. A generic
    // pair is matched by the receiver's definition: each of the two declares type parameters of its own.
    private static void shareWithBoxForms<TRecord>(MethodInfo[] methods, Dictionary<MethodInfo, TRecord[]> resolved)
    {
        ILookup<string, MethodInfo> byRef = resolved.Keys.Where(static method => method.GetParameters() is [{ ParameterType.IsByRef: true }, ..])
                                                         .ToLookup(static method => method.Name);

        if (byRef.Count == 0)
            return;

        foreach (MethodInfo method in methods)
        {
            if (!byRef.Contains(method.Name) || resolved.ContainsKey(method) || method.GetParameters() is not [{ ParameterType: { IsGenericType: true } box }, ..] declared ||
                box.GetGenericTypeDefinition() != typeof(ж<>))
            {
                continue;
            }

            Type element = definitionOf(box.GetGenericArguments()[0]);

            foreach (MethodInfo original in byRef[method.Name])
            {
                ParameterInfo[] parameters = original.GetParameters();

                if (parameters.Length == declared.Length && definitionOf(parameters[0].ParameterType.GetElementType()!) == element)
                    resolved[method] = resolved[original];
            }
        }

        static Type definitionOf(Type type) => type.IsGenericType ? type.GetGenericTypeDefinition() : type;
    }

    private static readonly ConcurrentDictionary<Type, Dictionary<MethodInfo, string?[]>> s_paramSigDimsRecords = new();

    /// <summary>
    /// The <see cref="GoParamSigDimsAttribute"/>s go2cs-gen generated on <paramref name="type"/>, resolved as
    /// <see cref="ParamDimsRecords"/> resolves its own: per method, one signature text per parameter, null where none,
    /// then one more slot for the method's own results (the record at position -1, <c>func()(</c> slots <c>)</c>).
    /// </summary>
    /// <remarks>
    /// The same refusals by name, with the type check the signature's own: the recorded parameter must be a delegate,
    /// the one C# shape an unnamed Go func type takes, and the text must parse.
    /// </remarks>
    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Every method a [GoParamSigDims] record names is kept by go2cs-gen's MemberRecordGenerator exactly as a " +
                        "[GoParamDims] method is (an empty module initializer carrying a DynamicDependency for each recorded method). " +
                        "A method no record names is never looked up here.")]
    internal static Dictionary<MethodInfo, string?[]> ParamSigDimsRecords(Type type) =>
        s_paramSigDimsRecords.GetOrAdd(type, static declaring =>
        {
            Dictionary<MethodInfo, string?[]> resolved = new();

            foreach (GoParamSigDimsAttribute record in (GoParamSigDimsAttribute[])declaring.GetCustomAttributes(typeof(GoParamSigDimsAttribute), false))
            {
                MethodInfo? target = null;

                foreach (MethodInfo method in declaring.GetMethods(DeclaredMethods))
                {
                    if (!SignatureMatches(method, record.Method, record.ParameterTypes, record.Receiver))
                        continue;

                    if (target is not null)
                        throw new InvalidOperationException($"go2cs: [GoParamSigDims] on {declaring.FullName} for '{record.Method}' matches more than one method of that name and signature");

                    target = method;
                }

                if (target is null)
                    throw new InvalidOperationException($"go2cs: [GoParamSigDims] on {declaring.FullName} records signature dims for '{record.Method}', but {declaring.Name} declares no method of that name and signature");

                ParameterInfo[] parameters = target.GetParameters();

                // Position -1 is the method's own RESULTS (COORD ruling 2026-12-06T21:45Z): the record names no parameter, so
                // the check is that the method returns something; its slot is the one after the last parameter.
                if (record.Position == -1)
                {
                    if (target.ReturnType == typeof(void))
                        throw new InvalidOperationException($"go2cs: [GoParamSigDims] on {declaring.FullName} records result dims for '{record.Method}', which returns nothing");
                }
                else if (record.Position < 0 || record.Position >= parameters.Length)
                {
                    throw new InvalidOperationException($"go2cs: [GoParamSigDims] on {declaring.FullName} records signature dims for parameter {record.Position} of '{record.Method}', which has {parameters.Length} parameters");
                }
                else
                {
                    Type parameterType = parameters[record.Position].ParameterType;

                    if (parameterType.IsByRef)
                        parameterType = parameterType.GetElementType()!;

                    if (!typeof(Delegate).IsAssignableFrom(parameterType))
                        throw new InvalidOperationException($"go2cs: [GoParamSigDims] on {declaring.FullName} records signature dims for parameter {record.Position} of '{record.Method}', whose type {parameterType.FullName} is not a func type");
                }

                GoSigDims.Parse(record.Signature);

                if (!resolved.TryGetValue(target, out string?[]? signatures))
                {
                    signatures = new string?[parameters.Length + 1];
                    resolved[target] = signatures;
                }

                signatures[record.Position == -1 ? parameters.Length : record.Position] = record.Signature;
            }

            shareWithBoxForms(declaring.GetMethods(DeclaredMethods), resolved);
            return resolved;
        });

    /// <summary>
    /// Whether <paramref name="method"/> is the one named <paramref name="name"/> with <paramref name="parameterTypes"/>
    /// (receiver included; a <c>ref</c> parameter by its element type): the one key by which a generated record names a
    /// method (<see cref="GoParamDimsAttribute"/>, <see cref="GoSigChanDirAttribute"/>).
    /// </summary>
    /// <remarks>
    /// An attribute argument cannot name a type parameter, so a generic method's key spells a type built from one by
    /// its open definition (<c>typeof(array&lt;&gt;)</c>, matching any <c>array&lt;X&gt;</c>) and a bare type parameter
    /// as null (matching any type); every other entry matches by Type identity. Go has no overloading, so the methods
    /// of one name in a declaring type differ by receiver type, which the key keeps, but for the pointer methods of two
    /// generic types: both receivers are <c>typeof(ж&lt;&gt;)</c>, and the record states what the box holds as
    /// <paramref name="receiver"/>. go2cs-gen refuses at compile time a key that would still match two of them (face lift D2).
    /// </remarks>
    internal static bool SignatureMatches(MethodInfo method, string name, Type?[] parameterTypes, Type? receiver = null)
    {
        if (method.Name != name)
            return false;

        ParameterInfo[] parameters = method.GetParameters();

        if (parameters.Length != parameterTypes.Length)
            return false;

        for (int i = 0; i < parameters.Length; i++)
        {
            Type parameterType = parameters[i].ParameterType;

            if (parameterType.IsByRef)
                parameterType = parameterType.GetElementType()!;

            Type? keyed = parameterTypes[i];

            if (keyed is null)
                continue;

            if (keyed.IsGenericTypeDefinition)
            {
                if (!parameterType.IsGenericType || parameterType.GetGenericTypeDefinition() != keyed)
                    return false;

                continue;
            }

            if (parameterType != keyed)
                return false;
        }

        return receiver is null || parameters.Length > 0 && parameters[0].ParameterType is { IsGenericType: true } box && box.GetGenericTypeDefinition() == typeof(ж<>) &&
               box.GetGenericArguments()[0] is { IsGenericType: true } element && element.GetGenericTypeDefinition() == receiver;
    }

    // A func value bound to a constructed generic method (`first<int>`) finds the records of its definition, which is
    // what a declaring type's methods are.
    internal static MethodInfo RecordedMethod(MethodInfo method) =>
        method.IsGenericMethod && !method.IsGenericMethodDefinition ? method.GetGenericMethodDefinition() : method;
}
