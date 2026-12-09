// FieldElemMapKeyDimsTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.@internal;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;

namespace GolibTests;

// P1-FIELD-ELEM-MAPKEY-DIMS's golib half. A slice, array or channel has no key of its own, so its descriptor's key dims
// are the key of the first map its element chain reaches: Elem() hands them down until that map consumes them, and the
// type's NAME renders them where the map is, through an array and a channel as through a slice and a pointer. The
// ReflectFieldElemMapKeyDims behavioral row is the end-to-end proof (a struct field's record carries the dims).
[TestClass]
public class FieldElemMapKeyDimsTests
{
    [TestMethod]
    public void AContainersNameRendersTheKeyDimsOfTheMapItsElementReaches()
    {
        Assert.AreEqual("[]map[[2]int]bool", GoReflect.GoTypeName(typeof(slice<map<array<nint>, bool>>), null, (GoChanDir[]?)null, new nint[] { 2 }));
        Assert.AreEqual("[2]map[[4]int]bool", GoReflect.GoTypeName(typeof(array<map<array<nint>, bool>>), new nint[] { 2 }, (GoChanDir[]?)null, new nint[] { 4 }));
        Assert.AreEqual("chan map[[7]int]bool", GoReflect.GoTypeName(typeof(channel<map<array<nint>, bool>>), null, (GoChanDir[]?)null, new nint[] { 7 }));
        Assert.AreEqual("[][2][3]map[[2][5]int]string",
            GoReflect.GoTypeName(typeof(slice<array<array<map<array<array<nint>>, @string>>>>), new nint[] { 2, 3 }, (GoChanDir[]?)null, new nint[] { 2, 5 }));
    }

    [TestMethod]
    public void ElemHandsAContainersKeyDimsDownToTheMap()
    {
        foreach ((System.Type type, nint[]? dims) in new (System.Type, nint[]?)[]
                 {
                     (typeof(slice<map<array<nint>, bool>>), null),
                     (typeof(array<map<array<nint>, bool>>), new nint[] { 2 }),
                     (typeof(channel<map<array<nint>, bool>>), null),
                     (typeof(slice<slice<map<array<nint>, bool>>>), null)
                 })
        {
            ж<abi.Type> t = abi.synthType(type, dims, null, (GoChanDir[]?)null, new nint[] { 6 });

            while (t.Value.Kind() != abi.Map)
                t = t.Elem();

            Assert.AreEqual((nint)6, t.Key().Len(), type.ToString());
        }
    }
}
