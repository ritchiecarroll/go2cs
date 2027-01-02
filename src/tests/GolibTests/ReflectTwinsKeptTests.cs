// ReflectTwinsKeptTests.cs - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// A function that loses its twin holds a thread for each goroutine that waits in it. Nothing fails to build and no
/// answer changes, so only a list can tell: every twin that reflect had in 1.26.12.3 is in the reflect built here.
/// </summary>
[TestClass]
public class ReflectTwinsKeptTests
{
    // Declaring type, twin and parameter count, as go.reflect 1.26.12.3 has them.
    private const string Published = """
        reflect_package AppendSliceꞏtwin 2
        reflect_package ArrayOfꞏtwin 2
        reflect_package AssignableTo⁔ꞏtwin 2
        reflect_package CanConvert⁔ꞏtwin 2
        reflect_package CanSeq2⁔ꞏtwin 1
        reflect_package CanSeq⁔ꞏtwin 1
        reflect_package ChanOfꞏtwin 2
        reflect_package Comparable⁔ꞏtwin 1
        reflect_package ConvertibleTo⁔ꞏtwin 2
        reflect_package Copyꞏtwin 2
        reflect_package DeepEqualꞏtwin 2
        reflect_package Equal⁔ꞏtwin 2
        reflect_package FieldByIndex⁔ꞏtwin 2
        reflect_package FieldByNameFunc⁔ꞏtwin 2
        reflect_package FieldByNameFunc⁔ꞏtwin 2
        reflect_package FieldByName⁔ꞏtwin 2
        reflect_package FieldByName⁔ꞏtwin 2
        reflect_package Fields⁔ꞏtwin 1
        reflect_package FuncOfꞏtwin 3
        reflect_package GoLinknameMakemapꞏtwin 2
        reflect_package GoLinknameMapaccessꞏtwin 3
        reflect_package GoLinknameMapassignꞏtwin 4
        reflect_package GoLinknameMapiterinitꞏtwin 5
        reflect_package GoLinknameMapiternextꞏtwin 3
        reflect_package GoLinknameTypedmemmoveꞏtwin 3
        reflect_package GoLinknameTypedslicecopyꞏtwin 5
        reflect_package GoLinknameUnsafeNewArrayꞏtwin 2
        reflect_package GoLinknameUnsafeNewꞏtwin 1
        reflect_package Indirectꞏtwin 1
        reflect_package MakeChanꞏtwin 2
        reflect_package MakeFuncꞏtwin 2
        reflect_package MakeMapWithSizeꞏtwin 2
        reflect_package MakeMapꞏtwin 1
        reflect_package MakeSliceꞏtwin 3
        reflect_package MapOfꞏtwin 2
        reflect_package NewAtꞏtwin 2
        reflect_package Newꞏtwin 1
        reflect_package PointerToꞏtwin 1
        reflect_package PtrToꞏtwin 1
        reflect_package Selectꞏtwin 1
        reflect_package Send⁔ꞏtwin 2
        reflect_package Seq2⁔ꞏtwin 1
        reflect_package Seq⁔ꞏtwin 1
        reflect_package SliceAtꞏtwin 3
        reflect_package SliceOfꞏtwin 1
        reflect_package StructOfꞏtwin 1
        reflect_package TrySend⁔ꞏtwin 2
        reflect_package TypeOfꞏtwin 1
        reflect_package VisibleFieldsꞏtwin 1
        reflect_package Zeroꞏtwin 1
        reflect_package arrayElementFaceꞏtwin 1
        reflect_package arrayOfLengthꞏtwin 3
        reflect_package arrayOnElementAtꞏtwin 4
        reflect_package arrayPointerAtꞏtwin 5
        reflect_package callMethodꞏtwin 4
        reflect_package callReflectꞏtwin 4
        reflect_package callVariadicꞏtwin 6
        reflect_package call⁔ꞏtwin 3
        reflect_package cvtBytesStringꞏtwin 2
        reflect_package cvtComplexꞏtwin 2
        reflect_package cvtDirectꞏtwin 2
        reflect_package cvtFloatIntꞏtwin 2
        reflect_package cvtFloatUintꞏtwin 2
        reflect_package cvtFloatꞏtwin 2
        reflect_package cvtI2Iꞏtwin 2
        reflect_package cvtIntFloatꞏtwin 2
        reflect_package cvtIntStringꞏtwin 2
        reflect_package cvtIntꞏtwin 2
        reflect_package cvtRunesStringꞏtwin 2
        reflect_package cvtSliceArrayPtrꞏtwin 2
        reflect_package cvtSliceArrayꞏtwin 2
        reflect_package cvtStringBytesꞏtwin 2
        reflect_package cvtStringRunesꞏtwin 2
        reflect_package cvtT2Iꞏtwin 2
        reflect_package cvtUintFloatꞏtwin 2
        reflect_package cvtUintStringꞏtwin 2
        reflect_package cvtUintꞏtwin 2
        reflect_package deepValueEqualBoxedꞏtwin 3
        reflect_package deepValueEqualꞏtwin 3
        reflect_package elementSysTypeOfꞏtwin 1
        reflect_package exactlyLikeꞏtwin 2
        reflect_package fieldByMatchꞏtwin 3
        reflect_package funcPositionCargoꞏtwin 1
        reflect_package groupAndSlotOfꞏtwin 2
        reflect_package initFuncTypesꞏtwin 1
        reflect_package isPaddedFieldꞏtwin 2
        reflect_package isRegularMemoryꞏtwin 1
        reflect_package linknameEntryWordꞏtwin 1
        reflect_package linknameMapꞏtwin 3
        reflect_package makeBytesꞏtwin 3
        reflect_package makeComplexꞏtwin 3
        reflect_package makeFloat32ꞏtwin 3
        reflect_package makeFloatꞏtwin 3
        reflect_package makeIntꞏtwin 3
        reflect_package makeRunesꞏtwin 3
        reflect_package makeStringꞏtwin 3
        reflect_package mapIterNextꞏtwin 1
        reflect_package mapIterStartꞏtwin 3
        reflect_package marshalCallArgꞏtwin 5
        reflect_package marshalMakeFuncResultꞏtwin 3
        reflect_package pointerAtꞏtwin 2
        reflect_package programStructShapeKeyꞏtwin 1
        reflect_package runtimeStructFieldꞏtwin 1
        reflect_package sourceTypeNameꞏtwin 1
        reflect_package steppedPointerAtꞏtwin 4
        reflect_package stringNonString⁔ꞏtwin 1
        reflect_package typedmemmoveTargetꞏtwin 4
        reflect_package typesMustMatchꞏtwin 3
        reflect_package walk⁔ꞏtwin 2
        reflect_package+Typeꞏtwin Alignꞏtwin 0
        reflect_package+Typeꞏtwin AssignableToꞏtwin 1
        reflect_package+Typeꞏtwin Bitsꞏtwin 0
        reflect_package+Typeꞏtwin CanSeq2ꞏtwin 0
        reflect_package+Typeꞏtwin CanSeqꞏtwin 0
        reflect_package+Typeꞏtwin ChanDirꞏtwin 0
        reflect_package+Typeꞏtwin Comparableꞏtwin 0
        reflect_package+Typeꞏtwin ConvertibleToꞏtwin 1
        reflect_package+Typeꞏtwin Elemꞏtwin 0
        reflect_package+Typeꞏtwin FieldAlignꞏtwin 0
        reflect_package+Typeꞏtwin FieldByIndexꞏtwin 1
        reflect_package+Typeꞏtwin FieldByNameFuncꞏtwin 1
        reflect_package+Typeꞏtwin FieldByNameꞏtwin 1
        reflect_package+Typeꞏtwin Fieldsꞏtwin 0
        reflect_package+Typeꞏtwin Fieldꞏtwin 1
        reflect_package+Typeꞏtwin Implementsꞏtwin 1
        reflect_package+Typeꞏtwin Insꞏtwin 0
        reflect_package+Typeꞏtwin Inꞏtwin 1
        reflect_package+Typeꞏtwin IsVariadicꞏtwin 0
        reflect_package+Typeꞏtwin Keyꞏtwin 0
        reflect_package+Typeꞏtwin Kindꞏtwin 0
        reflect_package+Typeꞏtwin Lenꞏtwin 0
        reflect_package+Typeꞏtwin MethodByNameꞏtwin 1
        reflect_package+Typeꞏtwin Methodsꞏtwin 0
        reflect_package+Typeꞏtwin Methodꞏtwin 1
        reflect_package+Typeꞏtwin Nameꞏtwin 0
        reflect_package+Typeꞏtwin NumFieldꞏtwin 0
        reflect_package+Typeꞏtwin NumInꞏtwin 0
        reflect_package+Typeꞏtwin NumMethodꞏtwin 0
        reflect_package+Typeꞏtwin NumOutꞏtwin 0
        reflect_package+Typeꞏtwin Outsꞏtwin 0
        reflect_package+Typeꞏtwin Outꞏtwin 1
        reflect_package+Typeꞏtwin OverflowComplexꞏtwin 1
        reflect_package+Typeꞏtwin OverflowFloatꞏtwin 1
        reflect_package+Typeꞏtwin OverflowIntꞏtwin 1
        reflect_package+Typeꞏtwin OverflowUintꞏtwin 1
        reflect_package+Typeꞏtwin PkgPathꞏtwin 0
        reflect_package+Typeꞏtwin Sizeꞏtwin 0
        reflect_package+Typeꞏtwin Stringꞏtwin 0
        reflect_package+Typeꞏtwin commonꞏtwin 0
        reflect_package+Typeꞏtwin uncommonꞏtwin 0
        reflect_package+Value SameWordsꞏtwin 2
        reflect_package+packIfaceValueIntoEmptyIface_typeꞏtwin Mꞏtwin 0
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.AssignableToꞏtwin 1
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.CanSeq2ꞏtwin 0
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.CanSeqꞏtwin 0
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.ConvertibleToꞏtwin 1
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.FieldByIndexꞏtwin 1
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.FieldByNameFuncꞏtwin 1
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.FieldByNameꞏtwin 1
        reflect_package+rtypeжType global::go.reflect_package.Typeꞏtwin.Implementsꞏtwin 1
        reflectᴛValue Addrꞏtwin 1
        reflectᴛValue CallSliceꞏtwin 2
        reflectᴛValue Callꞏtwin 2
        reflectᴛValue CanConvertꞏtwin 2
        reflectᴛValue Comparableꞏtwin 1
        reflectᴛValue Convertꞏtwin 2
        reflectᴛValue Equalꞏtwin 2
        reflectᴛValue FieldByNameFuncꞏtwin 2
        reflectᴛValue FieldByNameꞏtwin 2
        reflectᴛValue Fieldsꞏtwin 1
        reflectᴛValue Growꞏtwin 2
        reflectᴛValue IsZeroꞏtwin 1
        reflectᴛValue MapIndexꞏtwin 2
        reflectᴛValue Sendꞏtwin 2
        reflectᴛValue Seq2ꞏtwin 1
        reflectᴛValue Seqꞏtwin 1
        reflectᴛValue SetIterKeyꞏtwin 2
        reflectᴛValue SetIterValueꞏtwin 2
        reflectᴛValue SetMapIndexꞏtwin 3
        reflectᴛValue Setꞏtwin 2
        reflectᴛValue Stringꞏtwin 1
        reflectᴛValue TrySendꞏtwin 2
        reflectᴛValue UnsafeAddrꞏtwin 1
        reflectᴛValue callꞏtwin 3
        reflectᴛValue extendSliceꞏtwin 2
        reflectᴛValue sendꞏtwin 3
        reflectᴛValue stringNonStringꞏtwin 1
        reflectᴛfuncLookupCacheᴛ1ᴛxpkg Lockꞏtwin 1
        reflectᴛrtype AssignableToꞏtwin 2
        reflectᴛrtype CanSeq2ꞏtwin 1
        reflectᴛrtype CanSeqꞏtwin 1
        reflectᴛrtype ConvertibleToꞏtwin 2
        reflectᴛrtype FieldByIndexꞏtwin 2
        reflectᴛrtype FieldByNameFuncꞏtwin 2
        reflectᴛrtype FieldByNameꞏtwin 2
        reflectᴛrtype Implementsꞏtwin 2
        reflectᴛstructType FieldByIndexꞏtwin 2
        reflectᴛstructType FieldByNameFuncꞏtwin 2
        reflectᴛstructType FieldByNameꞏtwin 2
        reflectᴛvisibleFieldsWalker walkꞏtwin 2
        """;

    [TestMethod]
    public void EveryTwinOfTheLastReleaseIsStillThere()
    {
        const BindingFlags Declared = BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.Static | BindingFlags.Instance | BindingFlags.DeclaredOnly;

        Dictionary<string, int> built = typeof(go.reflect_package).Assembly.GetTypes()
            .SelectMany(type => type.GetMethods(Declared)
                .Where(method => method.Name.EndsWith("ꞏtwin", StringComparison.Ordinal))
                .Select(method => $"{NestedName(type)} {method.Name} {method.GetParameters().Length}"))
            .GroupBy(name => name, StringComparer.Ordinal)
            .ToDictionary(group => group.Key, group => group.Count(), StringComparer.Ordinal);

        // Two overloads can share a line, so each line is counted as often as it stands in the list.
        string[] lost = Published.Split('\n', StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries)
            .GroupBy(name => name, StringComparer.Ordinal)
            .Where(group => built.GetValueOrDefault(group.Key) < group.Count())
            .Select(group => group.Key)
            .ToArray();

        Assert.AreEqual(0, lost.Length, $"twins of 1.26.12.3 that reflect no longer has:\n{string.Join("\n", lost)}");
    }

    private static string NestedName(Type type) => type.DeclaringType is null ? type.Name : NestedName(type.DeclaringType) + "+" + type.Name;
}
