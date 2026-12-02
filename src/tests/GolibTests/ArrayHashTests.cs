// ArrayHashTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// An array map key hashes every element. .NET's IStructuralEquatable, which array&lt;T&gt; hashed through, reads only the
/// LAST eight elements (boxing each), so a <c>map[[16]byte]V</c> or <c>map[[12]int]V</c> whose keys differ only earlier
/// put every key in one bucket chain: a lookup walked all of them (59 µs at 4,096 keys, against 45 ns once spread). The
/// answers were right; the cost was quadratic. These rows count distinct hash codes over keys that differ only in their
/// first elements, and check the hash still agrees with equality where Go's == ignores bits (+0 and -0).
/// </summary>
[TestClass]
public class ArrayHashTests
{
    private static int DistinctHashes<T>(int count, System.Func<int, array<T>> key)
    {
        HashSet<int> hashes = [];

        for (int i = 0; i < count; i++)
            hashes.Add(key(i).GetHashCode());

        return hashes.Count;
    }

    [TestMethod]
    public void KeysThatDifferEarlyHashApart()
    {
        int bytes16 = DistinctHashes<byte>(4096, i => { byte[] b = new byte[16]; b[0] = (byte)i; b[1] = (byte)(i >> 8); return b; });
        int ints12 = DistinctHashes<nint>(4096, i => { nint[] v = new nint[12]; v[0] = i; return v; });
        int strings10 = DistinctHashes<@string>(1024, i => { @string[] v = new @string[10]; for (int j = 0; j < 10; j++) v[j] = ""; v[0] = (@string)i.ToString(); return v; });

        Assert.IsTrue(bytes16 > 4000, $"[16]byte: {bytes16} distinct hashes of 4096");
        Assert.IsTrue(ints12 > 4000, $"[12]int: {ints12} distinct hashes of 4096");
        Assert.IsTrue(strings10 > 1000, $"[10]string: {strings10} distinct hashes of 1024");
    }

    [TestMethod]
    public void TheHashAgreesWithGoEquality()
    {
        array<double> positive = new[] { 0.0, 1.0 }, negative = new[] { -0.0, 1.0 };
        Assert.IsTrue(positive == negative, "+0 == -0");
        Assert.AreEqual(positive.GetHashCode(), negative.GetHashCode(), "equal arrays hash alike");

        array<nint> a = new nint[] { 1, 2, 3 }, b = new nint[] { 1, 2, 3 };
        Assert.AreEqual(a.GetHashCode(), b.GetHashCode());

        array<float> f32 = new[] { 0.0f }, f32n = new[] { -0.0f };
        Assert.IsTrue(f32 == f32n, "float32 +0 == -0");
        Assert.AreEqual(f32.GetHashCode(), f32n.GetHashCode(), "float32");

        array<System.Numerics.Complex> c = new[] { new System.Numerics.Complex(0, 0) }, cn = new[] { new System.Numerics.Complex(-0.0, -0.0) };
        Assert.IsTrue(c == cn, "complex128 (+0+0i) == (-0-0i)");
        Assert.AreEqual(c.GetHashCode(), cn.GetHashCode(), "complex128");

        array<global::go.ж<nint>> nilNull = new global::go.ж<nint>[] { null! }, nilBox = new[] { global::go.ж<nint>.NilBox };
        Assert.IsTrue(nilNull == nilBox, "the two nils are one nil");
        Assert.AreEqual(nilNull.GetHashCode(), nilBox.GetHashCode(), "nil pointer");
    }
}
