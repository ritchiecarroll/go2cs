// StructConversionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// <c>builtin.structcast</c>, Go's conversion between two struct types of identical fields where a generic one leaves
/// no C# type to declare the operator. It reads the operand's storage as the other type, so it must answer the fields
/// for every kind of field, leave the operand its own (the result is a copy), and refuse a pair that does not hold its
/// fields alike instead of reading it wrong.
/// </summary>
[TestClass]
public class StructConversionTests
{
    private struct A<T>
    {
        public T V;
        public @string Name;
        public nint N;
    }

    private struct B<T>
    {
        public T V;
        public @string Name;
        public nint N;
    }

    // B's fields with the reference and the number changed over: the CLR's offsets are free to agree, the types do not.
    private struct Other<T>
    {
        public @string Name;
        public T V;
        public nint N;
    }

    private struct Narrow
    {
        public byte V;
    }

    [TestMethod]
    public void TheResultHoldsTheOperandsFields()
    {
        A<double> numeric = builtin.structcast<B<double>, A<double>>(new B<double> { V = 1.5, Name = "n", N = 7 });
        Assert.AreEqual((1.5, "n", (nint)7), (numeric.V, numeric.Name.ToString(), numeric.N));

        slice<nint> shared = new nint[] { 1, 2 };
        A<slice<nint>> reference = builtin.structcast<B<slice<nint>>, A<slice<nint>>>(new B<slice<nint>> { V = shared, Name = "s", N = 8 });
        reference.V[0] = 9;
        Assert.AreEqual((nint)9, shared[0], "a slice field is the operand's slice, as in Go");
        Assert.AreEqual(("s", (nint)8), (reference.Name.ToString(), reference.N));
    }

    [TestMethod]
    public void TheResultIsACopy()
    {
        B<nint> operand = new() { V = 1, Name = "b", N = 2 };
        A<nint> result = builtin.structcast<B<nint>, A<nint>>(operand);

        result.V = 5;
        operand.N = 6;

        Assert.AreEqual((nint)1, operand.V);
        Assert.AreEqual((nint)2, result.N);
    }

    [TestMethod]
    public void APairWithOtherFieldsIsRefusedByName()
    {
        NotSupportedException narrow = Assert.ThrowsException<NotSupportedException>(() => builtin.structcast<Narrow, A<nint>>(default));
        StringAssert.Contains(narrow.Message, "Narrow");

        Assert.ThrowsException<NotSupportedException>(() => builtin.structcast<Other<nint>, A<nint>>(default));
    }
}
