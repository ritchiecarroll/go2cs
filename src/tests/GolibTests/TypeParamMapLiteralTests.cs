// TypeParamMapLiteralTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// builtin.MapToType<M, K, V> and make<T>, which a map literal of a type parameter's own type converts to. The
// defined-map instances need go2cs-gen's wrapper, so the behavioral project TypeParamCompositeLit covers them.
[TestClass]
public class TypeParamMapLiteralTests
{
    [TestMethod]
    public void AMapInstanceTakesTheLiteralAsItIs()
    {
        map<@string, nint> literal = new() { ["a"] = 1 };

        map<@string, nint> result = MapToType<map<@string, nint>, @string, nint>(literal);
        result["b"] = 2;

        Assert.AreEqual((nint)2, len(literal), "no copy is made of a literal nothing else names");
    }

    [TestMethod]
    public void MakeGivesNoNilValue()
    {
        Assert.IsFalse(make<map<nint, nint>>() == nil, "make(M)");
        Assert.IsFalse(make<slice<nint>>(0) == nil, "make(S, 0)");
        Assert.AreEqual((nint)0, cap(make<channel<nint>>()), "make(C)");
    }
}
