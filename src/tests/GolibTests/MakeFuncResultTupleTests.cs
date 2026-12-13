// MakeFuncResultTupleTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// reflect.MakeFunc returns a Go multi-result as the delegate's ValueTuple, built by packResultTuple
// (reflect/makefunc_impl.cs). It used to call Activator.CreateInstance(tupleType, args), and Native AOT
// keeps no constructor metadata for a tuple type the program only names, so MakeFunc with two or more
// results exited with status 2 there. packResultTuple now writes the fields of an uninitialized box,
// and one DynamicDependency per ValueTuple arity keeps those fields under Native AOT.
//
// This project runs on the JIT, where every member is visible, so it cannot see the AOT failure. The
// first test is the wiring arm: removing an arity from the list leaves the JIT green and makes a
// program whose func returns that many results exit 2 under Native AOT. The behavioral row
// ReflectMakeFuncResults is the AOT reading.
[TestClass]
public class MakeFuncResultTupleTests
{
    private static readonly MethodInfo s_pack = typeof(reflect_package).GetMethod("packResultTuple", BindingFlags.NonPublic | BindingFlags.Static)
        ?? throw new InvalidOperationException("reflect_package.packResultTuple not found");

    private static object pack(Type tupleType, params object?[] values) => s_pack.Invoke(null, [tupleType, values, 0])!;

    [TestMethod]
    public void EveryValueTupleArityKeepsItsFieldsForNativeAot()
    {
        HashSet<Type> kept = [.. s_pack.GetCustomAttributes<DynamicDependencyAttribute>()
            .Where(static a => a.MemberTypes.HasFlag(DynamicallyAccessedMemberTypes.PublicFields) && a.Type is not null)
            .Select(static a => a.Type!)];

        Type[] arities =
        [
            typeof(ValueTuple<>), typeof(ValueTuple<,>), typeof(ValueTuple<,,>), typeof(ValueTuple<,,,>),
            typeof(ValueTuple<,,,,>), typeof(ValueTuple<,,,,,>), typeof(ValueTuple<,,,,,,>), typeof(ValueTuple<,,,,,,,>)
        ];

        foreach (Type arity in arities)
            Assert.IsTrue(kept.Contains(arity), $"packResultTuple keeps no fields of {arity.Name}: a Go func with that many results exits 2 under Native AOT");

        Assert.AreEqual(arities.Length, kept.Count, "the list names the eight ValueTuple arities and nothing else");
    }

    [TestMethod]
    public void TwoMixedResultsLandInTheirOwnFields()
    {
        object tuple = pack(typeof(ValueTuple<nint, string>), (nint)7, "seven");

        Assert.AreEqual(((nint)7, "seven"), ((nint, string))tuple);
    }

    [TestMethod]
    public void NineResultsNestTheirLastTwoInRest()
    {
        Type nine = typeof((nint, nint, nint, nint, nint, nint, nint, string, bool));
        object tuple = pack(nine, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, "eight", true);

        Assert.AreEqual(((nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, "eight", true),
            ((nint, nint, nint, nint, nint, nint, nint, string, bool))tuple);
    }

    [TestMethod]
    public void EightResultsNestTheLastAloneInRest()
    {
        Type eight = typeof((byte, byte, byte, byte, byte, byte, byte, long));
        object tuple = pack(eight, (byte)1, (byte)2, (byte)3, (byte)4, (byte)5, (byte)6, (byte)7, 8L);

        Assert.AreEqual(((byte)1, (byte)2, (byte)3, (byte)4, (byte)5, (byte)6, (byte)7, 8L),
            ((byte, byte, byte, byte, byte, byte, byte, long))tuple);
    }
}
