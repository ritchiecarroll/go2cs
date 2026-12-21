// UnsafeSliceReinterpretAliasTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>unsafe.Slice((*B)(unsafe.Pointer(&amp;s[i])), n)</c> with B another element type of the same size: in Go the result
/// shares s's array, so a write through either is seen through the other. The cast is a reinterpret view of the element,
/// and unsafe.Slice read n elements through it into a fresh array: reads were exact, and writes reached neither side. It
/// aliases now wherever the layout rule admits the pair and the two are one size. An element of another size already
/// aliased (the pinned address route), and the array-pointer form <c>(*[n]B)(unsafe.Pointer(&amp;s[0]))[:]</c> already did.
/// Elements that hold references alias where the rule admits the pair and are still refused by name where it does not.
/// Each case writes through the view and reads back through the source, and the reverse, with the values Go prints for
/// the same program.
/// </summary>
[TestClass]
public class UnsafeSliceReinterpretAliasTests
{
    private struct PointA
    {
        public int X, Y;
    }

    private struct PointB
    {
        public int A, B;
    }

    // Go's `type Named struct{ S string }` over a []string: one field that carries the whole layout, so the layout rule
    // admits the pair although the elements hold references.
    private struct Named
    {
        public @string S;
    }

    // One size, references in another order: no layout the rule admits.
    private struct PointerFirst
    {
        public ж<nint> P;
        public long N;
    }

    private struct NumberFirst
    {
        public long N;
        public ж<nint> P;
    }

    [TestMethod]
    public void BytesReadAsInt8FromTheFirstElementShareTheArray()
    {
        slice<byte> b = new(new byte[] { 1, 2, 3, 4, 5, 6, 7, 8 });
        slice<sbyte> v = @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, sbyte>(), len(b));

        v[0] = -1;
        b[1] = 200;

        Assert.AreEqual((byte)255, b[0], "a write through the view did not reach the source");
        Assert.AreEqual((sbyte)-56, v[1], "a write to the source is not seen through the view");
        Assert.AreEqual((nint)8, len(v));
        Assert.AreEqual((nint)8, cap(v));
    }

    [TestMethod]
    public void BytesReadAsInt8ThroughSliceDataShareTheArray()
    {
        slice<byte> c = new(new byte[] { 1, 2, 3, 4 });
        slice<sbyte> w = @unsafe.Slice(@unsafe.SliceData(c).Reinterpret<byte, sbyte>(), len(c));

        w[2] = -3;
        c[3] = 251;

        Assert.AreEqual((byte)253, c[2], "a write through the view did not reach the source");
        Assert.AreEqual((sbyte)-5, w[3], "a write to the source is not seen through the view");
    }

    [TestMethod]
    public void AnInteriorElementStartsTheWindowWhereGoDoes()
    {
        slice<byte> b = new(new byte[] { 0, 1, 2, 3, 4, 5 });
        slice<sbyte> v = @unsafe.Slice(Ꮡ(b, 2).Reinterpret<byte, sbyte>(), 3);

        v[2] = -7;
        b[2] = 130;

        Assert.AreEqual((byte)249, b[4], "a write through the view did not reach the source");
        Assert.AreEqual((sbyte)-126, v[0], "a write to the source is not seen through the view");
        Assert.AreEqual((byte)5, b[5], "the view reached past its length");
        Assert.AreEqual((nint)3, len(v));
        Assert.AreEqual((nint)3, cap(v));
    }

    [TestMethod]
    public void StructsOfOneLayoutShareTheArray()
    {
        slice<PointA> ps = new(new PointA[] { new() { X = 1, Y = 2 }, new() { X = 3, Y = 4 } });
        slice<PointB> qs = @unsafe.Slice(Ꮡ(ps, 0).Reinterpret<PointA, PointB>(), len(ps));

        qs[1].A = 30;
        ps[0].Y = 20;

        Assert.AreEqual(30, ps[1].X, "a write through the view did not reach the source");
        Assert.AreEqual(20, qs[0].B, "a write to the source is not seen through the view");
    }

    [TestMethod]
    public void SignedWordsReadAsUnsignedShareTheArray()
    {
        slice<long> @is = new(new long[] { -1, 2 });
        slice<ulong> us = @unsafe.Slice(Ꮡ(@is, 0).Reinterpret<long, ulong>(), 2);

        us[1] = 1UL << 63;
        @is[0] = 5;

        Assert.AreEqual(long.MinValue, @is[1], "a write through the view did not reach the source");
        Assert.AreEqual(5UL, us[0], "a write to the source is not seen through the view");
    }

    [TestMethod]
    public void AnArraysElementsShareTheArray()
    {
        ж<array<ushort>> arr = new StandardBox<array<ushort>>(new array<ushort>(4));
        slice<short> av = @unsafe.Slice(arr.at<ushort>(0).Reinterpret<ushort, short>(), 4);

        av[2] = -1;
        arr.Value[3] = 9;

        Assert.AreEqual((ushort)65535, arr.Value[2], "a write through the view did not reach the source");
        Assert.AreEqual((short)9, av[3], "a write to the source is not seen through the view");
    }

    // A control, unchanged by the alias arm: an element of another size takes the pinned address route, which already
    // shares the bytes.
    [TestMethod]
    public void WordsOverBytesStillShareTheBytes()
    {
        slice<byte> d = new(16);
        slice<ulong> u = @unsafe.Slice(Ꮡ(d, 0).Reinterpret<byte, ulong>(), 2);

        u[0] = 0x0807060504030201UL;
        d[8] = 9;

        Assert.AreEqual((byte)1, d[0]);
        Assert.AreEqual((byte)8, d[7]);
        Assert.AreEqual(9UL, u[1]);
    }

    [TestMethod]
    public void AOneFieldWrapperOverStringsSharesTheArray()
    {
        slice<@string> s = new(new @string[] { "a", "b" });
        slice<Named> ns = @unsafe.Slice(Ꮡ(s, 0).Reinterpret<@string, Named>(), 2);

        ns[1].S = "y";
        s[0] = "x";

        Assert.AreEqual("y", s[1].ToString(), "a write through the view did not reach the source");
        Assert.AreEqual("x", ns[0].S.ToString(), "a write to the source is not seen through the view");
    }

    [TestMethod]
    public void ElementsThatHoldReferencesInAnotherLayoutAreStillRefusedByName()
    {
        slice<PointerFirst> s = new(new PointerFirst[2]);

        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(Ꮡ(s, 0).Reinterpret<PointerFirst, NumberFirst>(), 2));
    }
}
