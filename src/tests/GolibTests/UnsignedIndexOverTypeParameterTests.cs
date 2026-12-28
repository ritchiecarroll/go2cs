// UnsignedIndexOverTypeParameterTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// Guards the unsigned indexer of <see cref="IArray{T}"/> and <see cref="IByteSeq{T}"/>, which Go's <c>s[i]</c> reads
/// through when s is of a type parameter (<c>S ~[]E</c>) and i is a uint, uint32, uint64 or uintptr. An index past the
/// end is checked at its full value, and an implementer built before the member existed answers through its default body.
/// The converted form is held by the behavioral test TypeParamWideIndex.
/// </summary>
[TestClass]
public class UnsignedIndexOverTypeParameterTests
{
    // A named array as go2cs-gen would write it without the public ulong indexer.
    private readonly struct PreMemberArray(array<nint> held) : IArray<nint>
    {
        public nint[] Source => held.Source;

        Array? IArray.Source => held.Source;

        public nint Length => held.Length;

        public ref nint this[nint index] => ref held[index];

        object? IArray.this[nint index] { get => held[index]; set => held[index] = (nint)value!; }

        public Span<nint> ꓸꓸꓸ => held.ꓸꓸꓸ;

        public Span<nint> ToSpan() => held.ToSpan();

        public object Clone() => this;

        IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)held).GetEnumerator();

        IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)held).GetEnumerator();
    }

    // A named []byte without it.
    private readonly struct PreMemberBytes(slice<byte> value) : IByteSeq<PreMemberBytes, byte>
    {
        public nint Length => value.Length;

        public PreMemberBytes this[Range range] => new(value[range]);

        public PreMemberBytes slice(nint low) => new(value.slice(low));

        public PreMemberBytes slice(nint low, nint high) => new(value.slice(low, high));

        byte IByteSeq<byte>.this[nint index] => value[index];

        ReadOnlySpan<byte> IByteSeq<byte>.ꓸꓸꓸ => value.ToSpan();
    }

    private static T At<S, T>(S s, ulong i) where S : IArray<T> => s[i];

    private static void Set<S, T>(S s, ulong i, T value) where S : IArray<T> => s[i] = value;

    private static byte ByteAt<S>(S s, ulong i) where S : IByteSeq<S, byte> => s[i];

    private static string Panic(Action action) => Assert.ThrowsException<PanicException>(action).Message;

    [TestMethod]
    public void AnElementIsReadAndWrittenInPlace()
    {
        slice<nint> window = new nint[] { 1, 2, 3, 4 }.slice(1);
        Set(window, 2, (nint)9);
        Assert.AreEqual(9, window[2]);
        Assert.AreEqual(9, At<slice<nint>, nint>(window, 2));

        array<nint> whole = new nint[] { 1, 2, 3 }.array();
        Set(whole, 0, (nint)7);
        Assert.AreEqual(7, At<array<nint>, nint>(whole, 0));

        PreMemberArray older = new(new nint[] { 1, 2, 3 }.array());
        Set(older, 1, (nint)8);
        Assert.AreEqual(8, At<PreMemberArray, nint>(older, 1));
    }

    [TestMethod]
    public void AByteIsReadFromEachMemberOfTheUnion()
    {
        slice<byte> bytes = new byte[] { 97, 98, 99 }.slice();
        Assert.AreEqual((byte)99, ByteAt(bytes, 2));
        Assert.AreEqual((byte)99, ByteAt(new @string("abc"), 2));
        Assert.AreEqual((byte)99, ByteAt(new PreMemberBytes(bytes), 2));
    }

    [TestMethod]
    public void AnIndexPastTheEndIsReportedAtItsFullValue()
    {
        const ulong Index = (1UL << 63) + 5;
        const string Text = "index out of range [9223372036854775813] with length 3";

        nint[] three = [1, 2, 3];
        slice<byte> bytes = new byte[] { 97, 98, 99 }.slice();

        StringAssert.Contains(Panic(() => At<slice<nint>, nint>(three.slice(), Index)), Text);
        StringAssert.Contains(Panic(() => At<array<nint>, nint>(three.array(), Index)), Text);
        StringAssert.Contains(Panic(() => At<PreMemberArray, nint>(new PreMemberArray(three.array()), Index)), Text);
        StringAssert.Contains(Panic(() => ByteAt(bytes, Index)), Text);
        StringAssert.Contains(Panic(() => ByteAt(new @string("abc"), Index)), Text);
        StringAssert.Contains(Panic(() => ByteAt(new PreMemberBytes(bytes), Index)), Text);
    }

    // `s[i]` where the index's own type is the type parameter, as the converter writes it.
    private static nint AtIndex<I>(slice<nint> s, I i) where I : new() => s[global::go.golib.SliceBound.Index(i)];

    [TestMethod]
    public void AnIndexOfATypeParameterKeepsTheNumberAndTheSign()
    {
        const ulong Index = (1UL << 63) + 5;
        const string Unsigned = "index out of range [9223372036854775813] with length 3";
        const string Signed = "index out of range [-9223372036854775803]";

        slice<nint> s = new nint[] { 1, 2, 3 }.slice();

        Assert.AreEqual(3, AtIndex(s, 2UL));
        Assert.AreEqual(2, AtIndex(s, (byte)1));
        StringAssert.Contains(Panic(() => AtIndex(s, Index)), Unsigned);
        StringAssert.EndsWith(Panic(() => AtIndex(s, unchecked((long)Index))), Signed);
        StringAssert.EndsWith(Panic(() => _ = s[unchecked((nint)Index)]), Signed);
        StringAssert.Contains(Panic(() => AtIndex(s, new uintptr(unchecked((nuint)Index)))), Unsigned);
        StringAssert.EndsWith(Panic(() => _ = s[unchecked((nint)Index)]), Signed);
        StringAssert.Contains(Panic(() => AtIndex(s, 1L << 40)), "index out of range [1099511627776] with length 3");

        // An index that never came to its indexer says nothing of the next one.
        global::go.golib.SliceBound.Index(Index);
        StringAssert.EndsWith(Panic(() => AtIndex(s, unchecked((long)Index))), Signed);
    }

    [TestMethod]
    public void TheIndexBoxesNothing()
    {
        slice<nint> s = new nint[] { 1, 2, 3 }.slice();
        At<slice<nint>, nint>(s, 1);
        long before = GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 100; i++)
            At<slice<nint>, nint>(s, 1);

        Assert.AreEqual(0, GC.GetAllocatedBytesForCurrentThread() - before);
    }
}
