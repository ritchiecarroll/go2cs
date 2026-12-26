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
// that spells it, so an assertion can meet a value of another lift of its own type, and so can an interface comparison or
// a map lookup. These answer them: whether the two lifts are the same Go type, the value as the lift the assertion names,
// and whether two such values are equal.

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

            if (!isSameGoType(fa.Type, fb.Type))
                return false;

            if (!fa.Exported && GoPackagePath(a) != GoPackagePath(b))
                return false;
        }

        return true;

        static GoChanDir directionOf(GoFieldInfo field) => field.ChanDir == GoChanDir.Unstamped ? GoChanDir.Both : field.ChanDir;

        // An array length golib does not know is not evidence of a different type.
        static bool sameKnownDims(nint[]? x, nint[]? y) => x is null || y is null || x.AsSpan().SequenceEqual(y);
    }

    // Whether two field types are one Go type: the same C# type, two lifts of one anonymous struct or interface, or one
    // generic type over the same types. A *struct{ N int } is ж over the lift of the function that wrote it.
    private static bool isSameGoType(Type a, Type b)
    {
        if (a == b || AreIdenticalAnonymousStructs(a, b) || areIdenticalAnonymousInterfaces(a, b))
            return true;

        if (!a.IsGenericType || !b.IsGenericType || a.GetGenericTypeDefinition() != b.GetGenericTypeDefinition())
            return false;

        Type[] argumentsOfA = a.GetGenericArguments(), argumentsOfB = b.GetGenericArguments();

        for (int i = 0; i < argumentsOfA.Length; i++)
        {
            if (!isSameGoType(argumentsOfA[i], argumentsOfB[i]))
                return false;
        }

        return true;
    }

    /// <summary>
    /// Whether a C# type is generic over the lift of an unnamed struct or interface, at any depth: <c>ж&lt;lift&gt;</c> for
    /// <c>*struct{ N int }</c>. An unnamed type that another package can write has one lift in all the packages that import
    /// the first one to write it; two packages that do not import each other each have their own.
    /// </summary>
    internal static bool HoldsAnonymousType(Type type)
    {
        if (!type.IsGenericType)
            return false;

        foreach (Type argument in type.GetGenericArguments())
        {
            if (argument.IsDynamicType() && goLocalNameOf(argument) is null || HoldsAnonymousType(argument))
                return true;
        }

        return false;
    }

    /// <summary>
    /// Panics where a missed assertion is one Go answers with a hit: the value is of the asserted Go type, over the lift that
    /// another package has for an unnamed type inside it. The value cannot become one of the asserted C# type, since a
    /// pointer, slice, map, channel or func is shared; and to answer "no" would be a wrong answer without a message.
    /// </summary>
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static void PanicOnOtherLift(Type dynamicType, Type asserted)
    {
        Type definition = asserted.GetGenericTypeDefinition();

        // A pointer box can be of a class derived from ж<T>.
        for (Type? held = dynamicType; held is not null; held = held.BaseType)
        {
            if (!held.IsGenericType || held.GetGenericTypeDefinition() != definition)
                continue;

            if (held == asserted || !isSameGoType(held, asserted))
                return;

            (Type ofValue, Type ofAsserted) = (held, asserted);

            while (ofValue.IsGenericType && ofAsserted.IsGenericType && ofValue.GetGenericTypeDefinition() == ofAsserted.GetGenericTypeDefinition())
            {
                Type[] argumentsOfValue = ofValue.GetGenericArguments(), argumentsOfAsserted = ofAsserted.GetGenericArguments();
                int differing = 0;

                while (argumentsOfValue[differing] == argumentsOfAsserted[differing])
                    differing++;

                (ofValue, ofAsserted) = (argumentsOfValue[differing], argumentsOfAsserted[differing]);
            }

            throw builtin.panic($"go2cs: cannot assert to {GoTypeName(asserted)}: the value was made with the C# type that package " +
                $"{GoPackagePath(ofValue)} has for the unnamed type {GoTypeName(ofValue)}, and package {GoPackagePath(ofAsserted)} has " +
                "another one for it, since neither of the two imports the other. Name that type once, in a package that both import " +
                "(see Known issues)");
        }
    }

    // Two packages that do not import each other each lift the interface{ Foo() } they write. The two are one Go type when
    // they have the same methods: names and signatures, and the package of an unexported one.
    private static bool areIdenticalAnonymousInterfaces(Type a, Type b)
    {
        if (!isAnonymousInterface(a) || !isAnonymousInterface(b))
            return false;

        GoMethodSetEntry[] methodsOfA = golib.TypeExtensions.GetGoInterfaceMethodEntries(a), methodsOfB = golib.TypeExtensions.GetGoInterfaceMethodEntries(b);

        if (methodsOfA.Length != methodsOfB.Length)
            return false;

        for (int i = 0; i < methodsOfA.Length; i++)
        {
            (string name, MethodInfo ma) = methodsOfA[i];
            (string nameOfB, MethodInfo mb) = methodsOfB[i];
            ParameterInfo[] parametersOfA = ma.GetParameters(), parametersOfB = mb.GetParameters();

            if (name != nameOfB || parametersOfA.Length != parametersOfB.Length || !isSameGoType(ma.ReturnType, mb.ReturnType) ||
                recordedSignature(ma, parametersOfA) != recordedSignature(mb, parametersOfB))
                return false;

            for (int j = 0; j < parametersOfA.Length; j++)
            {
                if (!isSameGoType(parametersOfA[j].ParameterType, parametersOfB[j].ParameterType))
                    return false;
            }

            if (!char.IsUpper(name[0]) && GoPackagePath(ma.DeclaringType) != GoPackagePath(mb.DeclaringType))
                return false;
        }

        return true;

        // The array lengths and channel directions of the method's signature, which its C# types do not hold.
        static string recordedSignature(MethodInfo method, ParameterInfo[] parameters)
        {
            GoSigDims? signature = paramSigs(method, parameters);
            (GoChanDir[]? ins, GoChanDir[]? outs) = MethodSigChanDirs(method);

            return $"{new GoSigDims(paramDims(method, parameters), signature?.Outs, signature?.NestedIns, signature?.NestedOuts)} " +
                $"{string.Join(',', ins ?? [])} {string.Join(',', outs ?? [])}";
        }

        static bool isAnonymousInterface(Type type) => type.IsInterface && type.IsDynamicType() && goLocalNameOf(type) is null;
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

            SetGoFieldValue(field, destination, carried(value, GoFieldTypeOf(field), GetGoFieldValue(field, destination), field));
        }
    }

    /// <summary>
    /// Go's <c>==</c> on two values of one comparable anonymous struct type, held as different lifts of it
    /// (<see cref="AreIdenticalAnonymousStructs"/>): every field but a blank one is equal.
    /// </summary>
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static bool AnonymousStructsEqual(object left, object right)
    {
        Type leftType = left.GetType(), rightType = right.GetType();

        foreach (GoFieldInfo goField in GoFields(leftType))
        {
            if (goField.Name == "_")
                continue;

            FieldInfo field = GoFieldNamed(leftType, goField.Name)!;

            if (!partsEqual(GetGoFieldValue(field, left), GetGoFieldValue(GoFieldNamed(rightType, goField.Name)!, right), GoFieldTypeOf(field)))
                return false;
        }

        return true;
    }

    // Whether two fields, or two elements of their arrays, are equal. `type` is the static type of the left one: only an
    // interface tells a nil interface from a nil pointer, channel or func it holds.
    private static bool partsEqual(object? left, object? right, Type type)
    {
        if (type.IsInterface || type == typeof(object))
            return builtin.AreEqual(left, right);

        bool leftNil = IsNilGoValue(left), rightNil = IsNilGoValue(right);

        if (leftNil || rightNil)
            return leftNil && rightNil;

        if (left is not IArray leftArray || left is ISlice || right is not IArray rightArray || left.GetType() == right!.GetType())
            return builtin.AreEqual(left, right);

        Type elementType = type.GetGenericArguments()[0];

        for (nint i = 0; i < leftArray.Length; i++)
        {
            if (!partsEqual(leftArray[i], rightArray[i], elementType))
                return false;
        }

        return true;
    }

    // The value of a field, or of an element of its array, as the asserted struct's own C# type, whose zero is `zero`. A
    // struct and an array are values in Go, so they are carried part by part. A slice, map, pointer, channel or func is
    // shared, and a copy of what it refers to would not be, so only its nil crosses.
    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static object? carried(object? value, Type type, object? zero, FieldInfo field)
    {
        if (value is null || type.IsInstanceOfType(value))
            return value;

        if (AreIdenticalAnonymousStructs(value.GetType(), type))
        {
            object nested = Activator.CreateInstance(type)!;
            CopyAnonymousStruct(value, nested);
            return nested;
        }

        if (type.IsInterface && builtin.TryTypeAssert(value, type, out object? asserted))
            return asserted;

        if (IsNilGoValue(value))
            return zero;

        if (value is IArray from and not ISlice && zero is IArray to && from.Length == to.Length)
        {
            Type elementType = type.GetGenericArguments()[0];

            for (nint i = 0; i < from.Length; i++)
                to[i] = carried(from[i], elementType, to[i], field);

            return to;
        }

        throw builtin.panic($"go2cs: cannot assert to an anonymous struct that another function wrote: its field {GoFieldNameOf(field)} " +
            $"holds a {GoTypeName(type)}, and each function that writes the anonymous type inside it has its own C# type for it, so the " +
            "value cannot be shared between them. Name that inner type once at package level (see Known issues)");
    }
}
