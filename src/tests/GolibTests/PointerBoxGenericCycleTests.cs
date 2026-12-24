// PointerBoxGenericCycleTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Reflection;
using System.Reflection.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// Guards the edge that closes Native AOT's generic cycle through the pointer box: no method of
/// <c>ж&lt;T&gt;</c>, or of a type nested in it, may name <c>ElemRefBox&lt;T&gt;</c>, the element box of its own
/// pointee.
/// </summary>
/// <remarks>
/// <para>
/// <c>ElemRefBox&lt;T&gt;</c> names <c>array&lt;T&gt;</c>, and <c>array&lt;T&gt;.AliasPointer</c> names
/// <c>ж&lt;array&lt;T&gt;&gt;</c>, which the converter's emitted calls need. So one mention of the element box from the
/// pointer box, even a type test, makes every <c>ж&lt;T&gt;</c> reach <c>ж&lt;array&lt;T&gt;&gt;</c>, and that one
/// <c>ж&lt;array&lt;array&lt;T&gt;&gt;&gt;</c>: a loop that grows one nesting level a lap. ILC expands it to its
/// cut-off (IL3054 lines) for every type a program touches. The cycle was broken once and closed again a week
/// later by a type test in the field-view lookup, and no gate saw it return, because only a Native AOT publish
/// shows it. This reads the IL instead, so it runs wherever GolibTests runs.
/// </para>
/// <para>
/// It is the box of the pointer's OWN <c>T</c> that closes the loop. <c>at&lt;Telem&gt;</c> names
/// <c>ElemRefBox&lt;Telem&gt;</c> over a METHOD's type parameter and is not the edge: it is compiled only for the
/// element types a program takes addresses of, and from <c>ж&lt;array&lt;Telem&gt;&gt;</c> it leads back to
/// <c>ж&lt;array&lt;Telem&gt;&gt;</c>, no deeper (<c>ElementWindow.TryGet&lt;T&gt;</c> is the same shape, moved out of
/// <c>slice&lt;T&gt;</c> for the same reason). The second control holds the reader to that distinction.
/// </para>
/// <para>
/// <c>array&lt;T&gt;</c> has the same edge one level up: it may name <c>ElemRefBox&lt;T&gt;</c>, but a member that names
/// the element box, or an array or a slice, of <c>array&lt;T&gt;</c> itself asks for a deeper array each lap. A type test
/// in <c>PointerOfLength</c> did so. A box of <c>array&lt;T&gt;</c> is reached as <c>ж&lt;array&lt;T&gt;&gt;</c>, whose
/// virtuals the element box overrides. Every generic type of golib is read for that shape, not the array alone.
/// </para>
/// <para>
/// It guards these two edges, not the absence of every cycle: a different growth path would pass here. The
/// publish-time count of IL3054 lines is the general reading.
/// </para>
/// </remarks>
[TestClass]
public class PointerBoxGenericCycleTests
{
    private static readonly OpCode[] s_oneByteOpCodes = new OpCode[0x100];
    private static readonly OpCode[] s_twoByteOpCodes = new OpCode[0x100];

    static PointerBoxGenericCycleTests()
    {
        foreach (FieldInfo field in typeof(OpCodes).GetFields(BindingFlags.Public | BindingFlags.Static))
        {
            if (field.GetValue(null) is not OpCode opCode)
                continue;

            ushort value = unchecked((ushort)opCode.Value);

            if (opCode.Size == 1)
                s_oneByteOpCodes[value] = opCode;
            else
                s_twoByteOpCodes[value & 0xFF] = opCode;
        }
    }

    [TestMethod]
    public void ThePointerBoxNamesNoElementBoxInItsOwnMethods()
    {
        List<string> offenders = [];
        int methods = 0;

        foreach (Type type in WithNestedTypes(typeof(ж<>)))
        {
            foreach (MethodBase method in DeclaredMethods(type))
            {
                methods++;

                if (TypesNamedBy(method).Any(IsElementBoxOfTheOwnPointee))
                    offenders.Add($"{type.Name}.{method.Name}");
            }
        }

        // A reader that finds no methods cannot find an offender either.
        Assert.IsTrue(methods > 50, $"read only {methods} methods of ж<T> and its nested types: the walk is not seeing the type");

        Assert.AreEqual(0, offenders.Count,
            $"ж<T> names ElemRefBox<T> in: {string.Join(", ", offenders.Distinct())}. That one mention closes Native AOT's " +
            "generic cycle (ж<T> -> ElemRefBox<T> -> array<T> -> ж<array<T>> -> ...): reach the element box through a " +
            "virtual it overrides instead (ElementViews in ж.cs is the existing one)");
    }

    [TestMethod]
    public void NoGenericTypeNamesAContainerOfItself()
    {
        List<string> offenders = [];
        int types = 0, methods = 0;

        foreach (Type type in typeof(ж<>).Assembly.GetTypes().Where(type => type.IsGenericTypeDefinition))
        {
            types++;

            foreach (MethodBase method in DeclaredMethods(type))
            {
                methods++;

                if (TypesNamedBy(method).Any(named => IsContainerOfItself(named, type)))
                    offenders.Add($"{type.Name}.{method.Name}");
            }
        }

        // A reader that finds no types cannot find an offender either.
        Assert.IsTrue(types > 100 && methods > 1000, $"read only {methods} methods of {types} generic types: the walk is not seeing golib");

        Assert.AreEqual(0, offenders.Count,
            $"a generic type names an element box, an array or a slice of itself in: {string.Join(", ", offenders.Distinct())}. Native AOT " +
            "expands that to its cut-off (array<T> -> ElemRefBox<array<T>> -> array<array<T>> -> ...). For the element box, ask the " +
            "ж<array<T>> instead, whose virtuals it overrides (TryGetElementStorage in ж.cs)");
    }

    [TestMethod]
    public void TheReaderSeesAContainerOfTheOwnArrayWhereThereIsOne()
    {
        // The positive control of the array's reading, and its negative one: the element box of T is no container of array<T>.
        const BindingFlags Hidden = BindingFlags.NonPublic | BindingFlags.Static;

        Assert.IsTrue(TypesNamedBy(typeof(OwnPointee<>).GetMethod(nameof(OwnPointee<int>.TestsForTheElementBoxOfAnArray), Hidden)!).Any(named => IsContainerOfItself(named, typeof(array<>))),
            "the IL reader did not report ElemRefBox<array<T>> for a method whose body is `box is ElemRefBox<array<T>>`: it cannot guard anything");

        Assert.IsFalse(TypesNamedBy(typeof(OwnPointee<>).GetMethod(nameof(OwnPointee<int>.TestsForTheElementBox), Hidden)!).Any(named => IsContainerOfItself(named, typeof(array<>))),
            "the reader took ElemRefBox<T> for a container of array<T>");
    }

    [TestMethod]
    public void TheReaderSeesAnElementBoxTypeTestWhereThereIsOne()
    {
        // The positive control: the same reader over a method of a generic TYPE that tests for the element box
        // of that type's own parameter, which is the shape the guard exists for.
        MethodInfo control = typeof(OwnPointee<>).GetMethod(nameof(OwnPointee<int>.TestsForTheElementBox), BindingFlags.NonPublic | BindingFlags.Static)!;

        Assert.IsTrue(TypesNamedBy(control).Any(IsElementBoxOfTheOwnPointee),
            "the IL reader did not report ElemRefBox<T> for a method whose body is `box is ElemRefBox<T>`: it cannot guard anything");
    }

    [TestMethod]
    public void TheReaderLeavesAMethodsOwnTypeParameterAlone()
    {
        // The negative control: the element box of a METHOD's type parameter, as ж<T>.at<Telem> names it. The
        // reader must see the mention and must not call it the edge, or the guard is red for a reason that
        // is not the cycle.
        MethodInfo control = typeof(OwnPointee<>).GetMethod(nameof(OwnPointee<int>.TestsForAnotherElementBox), BindingFlags.NonPublic | BindingFlags.Static)!;
        Type[] named = TypesNamedBy(control).ToArray();

        Assert.IsTrue(named.Any(type => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ElemRefBox<>)),
            "the IL reader did not see ElemRefBox<Telem> in a method whose body is `box is ElemRefBox<Telem>`");

        Assert.IsFalse(named.Any(IsElementBoxOfTheOwnPointee),
            "the reader took ElemRefBox<Telem>, over a method's type parameter, for the element box of the type's own T");
    }

    private static class OwnPointee<T>
    {
        internal static bool TestsForTheElementBox(ж<T> box)
        {
            return box is ElemRefBox<T>;
        }

        internal static bool TestsForTheElementBoxOfAnArray(ж<array<T>> box)
        {
            return box is ElemRefBox<array<T>>;
        }

        internal static bool TestsForAnotherElementBox<Telem>(ж<Telem> box)
        {
            return box is ElemRefBox<Telem>;
        }
    }

    // ElemRefBox<...T...>, T being the type parameter of the generic type the method belongs to: ж<T>'s own,
    // or a nested type's copy of it, which keeps position 0.
    private static bool IsElementBoxOfTheOwnPointee(Type type)
    {
        return type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ElemRefBox<>) &&
               Flatten(type.GetGenericArguments()[0]).Any(argument => argument.IsGenericParameter && argument.DeclaringMethod is null && argument.GenericParameterPosition == 0);
    }

    // An element box, an array or a slice of the type itself, or of a type it is nested in, over the type's OWN parameters: the
    // step that asks for a deeper type each lap. ж<array<T>> is not one: a pointer names no container of its pointee.
    private static bool IsContainerOfItself(Type named, Type itself)
    {
        if (!named.IsGenericType || named.GetGenericTypeDefinition() is var container &&
            container != typeof(ElemRefBox<>) && container != typeof(array<>) && container != typeof(slice<>) && container != itself)
        {
            return false;
        }

        return named.GetGenericArguments().Any(argument => argument.IsGenericType && IsOrHolds(argument.GetGenericTypeDefinition(), itself) &&
                                                           argument.GetGenericArguments().Any(inner => inner is { IsGenericParameter: true, DeclaringMethod: null }));

        static bool IsOrHolds(Type definition, Type? type)
        {
            for (; type is not null; type = type.DeclaringType)
            {
                if (type == definition)
                    return true;
            }

            return false;
        }
    }

    private static IEnumerable<Type> WithNestedTypes(Type type)
    {
        yield return type;

        foreach (Type nested in type.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic))
        {
            foreach (Type inner in WithNestedTypes(nested))
                yield return inner;
        }
    }

    private static IEnumerable<MethodBase> DeclaredMethods(Type type)
    {
        const BindingFlags Declared = BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.Instance | BindingFlags.Static | BindingFlags.DeclaredOnly;

        foreach (MethodInfo method in type.GetMethods(Declared))
            yield return method;

        foreach (ConstructorInfo constructor in type.GetConstructors(Declared))
            yield return constructor;
    }

    // Every type a method names: in its signature, its locals, and the type, method and field tokens of its body,
    // each with the types nested in its instantiation.
    private static IEnumerable<Type> TypesNamedBy(MethodBase method)
    {
        List<Type> named = [];

        foreach (ParameterInfo parameter in method.GetParameters())
            named.Add(parameter.ParameterType);

        if (method is MethodInfo info)
            named.Add(info.ReturnType);

        MethodBody? body = method.GetMethodBody();

        if (body is not null)
        {
            foreach (LocalVariableInfo local in body.LocalVariables)
                named.Add(local.LocalType);

            Type[]? typeArguments = method.DeclaringType is { IsGenericType: true } declaring ? declaring.GetGenericArguments() : null;
            Type[]? methodArguments = method.IsGenericMethod ? method.GetGenericArguments() : null;

            foreach (int token in Tokens(body.GetILAsByteArray()!))
            {
                MemberInfo? member;

                try
                {
                    member = method.Module.ResolveMember(token, typeArguments, methodArguments);
                }
                catch (ArgumentException)
                {
                    // ldtoken of something that is not a member of this kind: not a type this method names
                    continue;
                }

                switch (member)
                {
                    case Type type:
                        named.Add(type);
                        break;
                    case MethodBase called:
                        if (called.DeclaringType is not null)
                            named.Add(called.DeclaringType);

                        if (called.IsGenericMethod)
                            named.AddRange(called.GetGenericArguments());

                        break;
                    case FieldInfo field:
                        if (field.DeclaringType is not null)
                            named.Add(field.DeclaringType);

                        named.Add(field.FieldType);
                        break;
                }
            }
        }

        return named.SelectMany(Flatten);
    }

    private static IEnumerable<Type> Flatten(Type type)
    {
        yield return type;

        if (type.HasElementType)
        {
            foreach (Type inner in Flatten(type.GetElementType()!))
                yield return inner;
        }

        if (type.IsGenericType)
        {
            foreach (Type argument in type.GetGenericArguments())
            {
                foreach (Type inner in Flatten(argument))
                    yield return inner;
            }
        }
    }

    // The metadata tokens of a method body's type, method, field and ldtoken operands.
    private static IEnumerable<int> Tokens(byte[] il)
    {
        int position = 0;

        while (position < il.Length)
        {
            byte first = il[position++];
            OpCode opCode = first == 0xFE ? s_twoByteOpCodes[il[position++]] : s_oneByteOpCodes[first];

            switch (opCode.OperandType)
            {
                case OperandType.InlineNone:
                    break;
                case OperandType.ShortInlineBrTarget:
                case OperandType.ShortInlineI:
                case OperandType.ShortInlineVar:
                    position += 1;
                    break;
                case OperandType.InlineVar:
                    position += 2;
                    break;
                case OperandType.InlineI8:
                case OperandType.InlineR:
                    position += 8;
                    break;
                case OperandType.InlineSwitch:
                    position += 4 + 4 * BitConverter.ToInt32(il, position);
                    break;
                case OperandType.InlineField:
                case OperandType.InlineMethod:
                case OperandType.InlineTok:
                case OperandType.InlineType:
                    yield return BitConverter.ToInt32(il, position);
                    position += 4;
                    break;
                default:
                    // InlineBrTarget, InlineI, InlineString, InlineSig, ShortInlineR
                    position += 4;
                    break;
            }
        }
    }
}
