// GenericPointerArgumentLookupTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

// The struct lookups unbox a POINTER request (`ж<Box<T>>` names Box) and nothing else. A value type whose type
// ARGUMENT is a box, `Box<ж<nint>>` (Go's Box[*int]), names Box: read as the first `ж<` anywhere, the request became
// the argument `nint`, no struct resolved, and a struct embedding `*Box[*int]` promoted Box's members with Box's own
// unbound T (CS0246; behavioral row ForeignGenericPointerEmbed, NOTE 4 of the same-name follow-up review).
[TestClass]
public class GenericPointerArgumentLookupTests
{
    [TestMethod]
    public void AValueTypeWithABoxedArgumentKeepsItsName()
    {
        Assert.AreEqual("global::go.p_package.Box<global::go.ж<nint>>",
            GeneratorExecutionContextExtensions.GetUnderlyingTypeName("global::go.p_package.Box<global::go.ж<nint>>"));
        Assert.AreEqual("Box<ж<nint>>", GeneratorExecutionContextExtensions.GetUnderlyingTypeName("Box<ж<nint>>"));
    }

    [TestMethod]
    public void APointerRequestIsUnboxedOnceAtTheTop()
    {
        Assert.AreEqual("global::go.p_package.Box<global::go.ж<nint>>",
            GeneratorExecutionContextExtensions.GetUnderlyingTypeName("global::go.ж<global::go.p_package.Box<global::go.ж<nint>>>"));
        Assert.AreEqual("Box<T>", GeneratorExecutionContextExtensions.GetUnderlyingTypeName("ж<Box<T>>"));
        Assert.AreEqual("Plain", GeneratorExecutionContextExtensions.GetUnderlyingTypeName("Plain"));
    }

    // A name that only CONTAINS the glyph is not a box (crypto/elliptic's `P256PointжnistPoint` proxy).
    [TestMethod]
    public void AnIdentifierCarryingTheGlyphIsNotABox()
    {
        Assert.AreEqual("nistCurve<P256PointжnistPoint>", GeneratorExecutionContextExtensions.GetUnderlyingTypeName("nistCurve<P256PointжnistPoint>"));
    }
}
