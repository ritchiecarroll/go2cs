// StructFromFirstElementTests.cs - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The pointer to an array's first element is the pointer to each struct that begins with the array, as in Go:
/// <c>(*holder)(unsafe.Pointer(&amp;h.arr[0])) == h</c> (golib's <c>PointerNumbers.StartsIn</c>).
/// </summary>
/// <remarks>
/// The array is an object of its own here. The cast read the struct out of the array's elements: the pointer was not h, a field
/// after the array answered whatever came after the array's object, and a write to it was lost or damaged that, in silence.
/// The behavioral program StructFromFirstElement has the forms that answer as Go does. Here are those that go2cs refuses.
/// </remarks>
[TestClass]
public class StructFromFirstElementTests
{
    [StructLayout(LayoutKind.Auto)]
    private struct holder
    {
        internal array<int> arr = new(4);
        internal nint n;

        public holder() { }

        internal static ref array<int> Ꮡarr(ref holder instance) => ref instance.arr;
        internal static ref nint Ꮡn(ref holder instance) => ref instance.n;
    }

    private struct outer
    {
        internal holder r = new();
        internal @string s;

        public outer() { }

        internal static ref holder Ꮡr(ref outer instance) => ref instance.r;
    }

    private static ж<holder> Holder() => new StandardBox<holder>(new holder { arr = new int[] { 1, 2, 3, 4 }.array(4), n = 9 });

    [TestMethod]
    public void TheFirstElementsPointerIsTheStructs()
    {
        ж<holder> r = Holder();
        ж<int> first = r.of(holder.Ꮡarr).at<int>(0);

        Assert.AreSame(r, first.Reinterpret<int, holder>());
        Assert.AreSame(r, @unsafe.Pointer.To<holder>(@unsafe.Pointer.FromPinnedBox(first)));
        Assert.AreSame(r, go.array<int>.AliasPointer(first, 2).Reinterpret<array<int>, holder>());

        // Any other element's pointer is not.
        Assert.IsFalse(r.of(holder.Ꮡarr).at<int>(1).Reinterpret<int, holder>() == r);
    }

    [TestMethod]
    public void AnEnclosingStructsPointerIsFoundToo()
    {
        ж<outer> o = new StandardBox<outer>(new outer { r = Holder().Value, s = "s" });
        ж<int> first = o.of(outer.Ꮡr).of(holder.Ꮡarr).at<int>(0);

        Assert.AreSame(o, first.Reinterpret<int, outer>());
        Assert.IsTrue(first.Reinterpret<int, holder>() == o.of(outer.Ꮡr));
    }

    // A slice of the array holds the array's storage and not the struct. The struct's other fields are not in that storage.
    [TestMethod]
    public void ThroughASliceTheFieldAfterTheArrayIsRefused()
    {
        ж<holder> r = Holder();
        slice<int> s = r.Value.arr[..];
        ж<holder> view = Ꮡ(s, 0).Reinterpret<int, holder>();

        Assert.IsFalse(view == r);

        ж<nint> n = view.of(holder.Ꮡn);
        const string Outside = "moved outside the Go array or variable it was made from cannot be read or written";

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = n.Value).Message, Outside);
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => n.Value = 5).Message, Outside);
        Assert.AreEqual((nint)9, r.Value.n);

        // A buffer that is long enough for the struct is read as the struct, as before.
        slice<int> buffer = new int[] { 1, 2, 3, 4, 7, 0 };
        Assert.AreEqual((nint)7, Ꮡ(buffer, 0).Reinterpret<int, holder>().of(holder.Ꮡn).Value);
    }

    // The element's pointer remembers the array's pointer in a field it had: it is not larger, and it costs what it cost.
    [TestMethod]
    public void TheElementsPointerIsAsLargeAsBefore()
    {
        ж<array<int>> field = Holder().of(holder.Ꮡarr);

        long first = Bytes(() => field.at<int>(0)), second = Bytes(() => field.at<int>(1));

        Assert.AreEqual(second, first);
    }

    private static long Bytes(Func<object> make)
    {
        GC.KeepAlive(make());
        long before = GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 100; i++)
            GC.KeepAlive(make());

        return GC.GetAllocatedBytesForCurrentThread() - before;
    }
}
