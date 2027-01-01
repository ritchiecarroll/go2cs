// ArrayPointerLengthTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using Pointer = go.unsafe_package.Pointer;

namespace GolibTests;

/// <summary>
/// Go's <c>(*[N]E)(unsafe.Pointer(p))</c> where p points at an array of another length: N elements where they can be
/// shared, and a pointer that refuses by name where they cannot (<see cref="RefusedArrayBox{T}"/>). The behavioral row
/// ArrayPointerShorterView compares the first with Go; Go never refuses, so the second is tested here.
/// </summary>
[TestClass]
public class ArrayPointerLengthTests
{
    private static ж<array<array<byte>>> TwoOfThree() =>
        new StandardBox<array<array<byte>>>(new array<array<byte>>([new array<byte>([1, 2, 3]), new array<byte>([4, 5, 6])]));

    private static void Refuses(System.Action read, string source)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(read);
        StringAssert.StartsWith(panic.Message, $"go2cs: a pointer to {source} converted to a pointer to arrays of another length");
    }

    [TestMethod]
    public void AShorterArrayIsTheSourcePointerAtThatLength()
    {
        ж<array<byte>> k = new StandardBox<array<byte>>(new array<byte>([1, 2, 3, 4]));
        ж<array<byte>> v = Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 2);

        Assert.AreEqual(2, v.Value.Length);
        Assert.IsTrue(v == Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 2));
        Assert.AreSame(k, Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 4), "the same length is the pointer itself");
        Assert.AreEqual(k, Pointer.ToArray<byte>(Pointer.FromPinnedBox(v), 4), "converting back is the source");

        v.Assign(new array<byte>([9, 8]));
        CollectionAssert.AreEqual(new byte[] { 9, 8, 3, 4 }, k.Value.ToSpan().ToArray());

        // N past the end is Go's promise of a buffer no longer than it is: the array there is the answer.
        Assert.AreEqual(4, Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 1024).Value.Length);
    }

    [TestMethod]
    public void InnerArraysOfAnotherLengthAreRefusedAtTheFirstRead()
    {
        ж<array<array<byte>>> k = TwoOfThree();
        ж<array<array<byte>>> v = Pointer.ToArrayOf<array<byte>>(Pointer.FromPinnedBox(k), 3, 2);

        Assert.IsFalse(v.IsNilPointer);
        Assert.AreEqual((nuint)(uintptr)k, (nuint)(uintptr)v, "the address is the source's");
        Assert.IsTrue(v == Pointer.ToArrayOf<array<byte>>(Pointer.FromPinnedBox(k), 3, 2));
        Assert.AreEqual(k, Pointer.ToArrayOf<array<byte>>(Pointer.FromPinnedBox(v), 2, 3), "converting back is the source");
        Refuses(() => _ = v.Value.Length, "[2][3]uint8");
        Refuses(() => v.Assign(new array<array<byte>>(3, () => new array<byte>(2))), "[2][3]uint8");
    }

    [TestMethod]
    public void AnArrayPastTheEndOfAnInnerOneIsRefused()
    {
        ж<array<array<byte>>> k = TwoOfThree();

        // (*[6]byte)(unsafe.Pointer(&k)), (*[6]byte)(unsafe.Pointer(&k[0])) and (*[6]byte)(unsafe.Pointer(&k[0][0])).
        Refuses(() => _ = Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 6).Value.Length, "[2][3]uint8");
        Refuses(() => _ = Pointer.ToArray<byte>(Pointer.FromPinnedBox(k.at<array<byte>>(0)), 6).Value.Length, "[3]uint8");
        Refuses(() => _ = go.array<byte>.AliasPointer(k.at<array<byte>>(0).at<byte>(0), 6, outer: 2).Value.Length, "uint8");

        Assert.AreEqual(2, go.array<byte>.AliasPointer(k.at<array<byte>>(0).at<byte>(1), 2, outer: 2).Value.Length);
        Assert.AreEqual(3, Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 3).Value.Length);

        // An N past all of k is the promise of a buffer: the inner array there is the answer.
        Assert.AreEqual(3, Pointer.ToArray<byte>(Pointer.FromPinnedBox(k), 1024).Value.Length);
        Assert.AreEqual(3, Pointer.ToArray<byte>(Pointer.FromPinnedBox(k.at<array<byte>>(1)), 1024).Value.Length);
        Assert.AreEqual(3, go.array<byte>.AliasPointer(k.at<array<byte>>(0).at<byte>(0), 1024, outer: 2).Value.Length);
    }

    [TestMethod]
    public void ASliceOfArraysOfAnotherLengthIsRefused()
    {
        ж<slice<array<byte>>> s = new StandardBox<slice<array<byte>>>(new slice<array<byte>>([new array<byte>([1, 2, 3])]));

        Refuses(() => _ = s.ReinterpretOtherLengths().Value.Length, "[][3]uint8");
        Assert.IsTrue(((ж<slice<array<byte>>>?)null).ReinterpretOtherLengths().IsNilPointer);
        Assert.AreEqual(0, new StandardBox<slice<array<byte>>>(default(slice<array<byte>>)).ReinterpretOtherLengths().Value.Length, "no element to misread");
    }

    [TestMethod]
    public void AnArrayOfArraysOverOtherStorageIsItsMemory()
    {
        ж<array<byte>> flat = new StandardBox<array<byte>>(new array<byte>([1, 2, 3, 4, 5, 6]));

        // (*[2][3]byte)(unsafe.Pointer(&flat)). Its bytes were once read as an array<array<byte>>, a managed reference made of
        // content, and then the read was refused. Its rows lie over the bytes now, as in Go.
        ж<array<array<byte>>> v = Pointer.ToArrayOf<array<byte>>(Pointer.FromPinnedBox(flat), 2, 3);
        Assert.AreEqual(2, v.Value.Length);
        CollectionAssert.AreEqual(new byte[] { 4, 5, 6 }, v.Value[1].ToArray());

        v.Value[1][0] = 40;
        flat.Value[2] = 30;
        Assert.AreEqual(40, flat.Value[3]);
        Assert.AreEqual(30, v.Value[0][2]);
        Assert.AreEqual(v, Pointer.ToArrayOf<array<byte>>(Pointer.FromPinnedBox(flat), 2, 3));
        Assert.AreEqual(flat, Pointer.ToArray<byte>(Pointer.FromPinnedBox(v), 6), "converting back is the source");
    }

    [TestMethod]
    public void ANilPointerCarriesEveryLength()
    {
        ж<array<array<byte>>> v = Pointer.ToArrayOf<array<byte>>(null, 3, 2);

        Assert.IsTrue(v.IsNilPointer);
        CollectionAssert.AreEqual(new nint[] { 3, 2 }, GoReflect.PointeeArrayDims(v));
    }
}
