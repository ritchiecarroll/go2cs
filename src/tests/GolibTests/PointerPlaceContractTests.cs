// PointerPlaceContractTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The contract of pointer equality, over every way golib makes a pointer (COORD, 2026-12-22): two pointers are equal
/// exactly when Go's name one place, whichever is asked, and equal pointers hash alike, typed, in an interface and as a key.
/// </summary>
/// <remarks>
/// Each pointer is listed with the place Go says it names, and every pair is checked, so a new kind of box, or a new route
/// to an old one, is one line here.
/// </remarks>
[TestClass]
public class PointerPlaceContractTests
{
    private struct pair
    {
        internal nint a;
        internal nint b;

        internal static ref nint Ꮡa(ref pair instance) => ref instance.a;
        internal static ref nint Ꮡb(ref pair instance) => ref instance.b;
    }

    private struct holder
    {
        internal @string s;
        internal array<nint> arr;

        internal static ref array<nint> Ꮡarr(ref holder instance) => ref instance.arr;
    }

    private static ж<T> Moved<TFrom, T>(ж<TFrom> p, int by) => @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), by));

    private static void Contract<T>(List<(string place, string route, ж<T> pointer)> pointers)
    {
        foreach ((string place, string route, ж<T> p) in pointers)
        {
            foreach ((string otherPlace, string otherRoute, ж<T> q) in pointers)
            {
                string which = $"{place} by {route} against {otherPlace} by {otherRoute}";
                bool one = place == otherPlace;

                Assert.AreEqual(one, p == q, $"==: {which}");
                Assert.AreEqual(one, p.Equals((object)q), $"Equals(object): {which}");
                Assert.AreEqual(one, AreEqual(p, q), $"in interfaces: {which}");

                if (!one)
                    continue;

                Assert.AreEqual(p.GetHashCode(), q.GetHashCode(), $"hash: {which}");
                Assert.AreEqual((nint)1, new map<ж<T>, nint> { [p] = 1 }[q], $"map[*T]: {which}");
                Assert.AreEqual((nint)1, new map<object, nint> { [p] = 1 }[q], $"map[any]: {which}");
            }
        }

        foreach ((string place, string route, ж<T> p) in pointers)
            Assert.AreEqual(p.GetHashCode(), p.GetHashCode(), $"a hash that moves: {place} by {route}");
    }

    [TestMethod]
    public void PointersToWords()
    {
        slice<nint> t = new nint[] { 1, 2, 3, 4 };
        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);
        ref pair v = ref heap(new pair(), out ж<pair> Ꮡv);
        slice<pair> vs = new pair[3];
        ref holder h = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡh);
        slice<array<nint>> rows = new[] { new array<nint>(2), new array<nint>(2) };
        ref nint k = ref heap((nint)0, out ж<nint> Ꮡk);
        ref ulong bits = ref heap(0UL, out ж<ulong> Ꮡbits);
        slice<ulong> words = new ulong[4];
        ж<array<nint>> window = Ꮡ(go.array<nint>.Alias(t[1..], 3));
        ж<array<nint>> field = Ꮡh.of(holder.Ꮡarr);
        slice<nint> wordsAsInts = @unsafe.Slice(Moved<ulong, nint>(Ꮡ(words, 0), 8), 2);
        nint block = Marshal.AllocHGlobal(16);

        try
        {
            Contract<nint>(
            [
                ("t[1]", "&t[1]", Ꮡ(t, 1)),
                ("t[1]", "&t[1] again", Ꮡ(t, 1)),
                ("t[1]", "a re-slice", Ꮡ(t[1..], 0)),
                ("t[1]", "a window", window.at<nint>(0)),
                ("t[1]", "moved up from &t[0]", Moved<nint, nint>(Ꮡ(t, 0), 8)),
                ("t[1]", "moved down from &t[3]", Moved<nint, nint>(Ꮡ(t, 3), -16)),
                ("t[1]", "moved twice", Moved<nint, nint>(Moved<nint, nint>(Ꮡ(t, 0), 24), -16)),
                ("t[1]", "moved in a window", Moved<array<nint>, nint>(window, 0)),
                ("t[1]", "cast and back", Ꮡ(t, 1).Reinterpret<nint, ulong>().Reinterpret<ulong, nint>()),
                ("t[2]", "&t[2]", Ꮡ(t, 2)),
                ("t[2]", "moved in a window", Moved<array<nint>, nint>(window, 8)),
                ("a[0]", "&a[0]", Ꮡa.at<nint>(0)),
                ("a[0]", "a slice of a", Ꮡ(a[..], 0)),
                ("a[0]", "moved from &a", Moved<array<nint>, nint>(Ꮡa, 0)),
                ("a[3]", "&a[3]", Ꮡa.at<nint>(3)),
                ("a[3]", "moved from &a", Moved<array<nint>, nint>(Ꮡa, 24)),
                ("v.a", "&v.a", Ꮡv.of(pair.Ꮡa)),
                ("v.a", "moved from &v.b", Moved<nint, nint>(Ꮡv.of(pair.Ꮡb), -8)),
                ("v.b", "&v.b", Ꮡv.of(pair.Ꮡb)),
                ("v.b", "moved from &v", Moved<pair, nint>(Ꮡv, 8)),
                ("v.b", "unsafe.Slice over v", Ꮡ(@unsafe.Slice(Ꮡv.of(pair.Ꮡa), 2), 1)),
                ("t[1]", "unsafe.Slice over t", Ꮡ(@unsafe.Slice(Ꮡ(t, 0), 4), 1)),
                ("a[3]", "unsafe.Slice over a", Ꮡ(@unsafe.Slice(Ꮡa.at<nint>(1), 3), 2)),
                ("vs[1].a", "unsafe.Slice over vs", Ꮡ(@unsafe.Slice(Ꮡ(vs, 0).of(pair.Ꮡa), 6), 2)),
                ("vs[2].b", "&vs[2].b", Ꮡ(vs, 2).of(pair.Ꮡb)),
                ("vs[2].b", "moved from &vs[0]", Moved<pair, nint>(Ꮡ(vs, 0), 40)),
                ("vs[2].b", "moved from &vs[2].a", Moved<nint, nint>(Ꮡ(vs, 2).of(pair.Ꮡa), 8)),
                ("vs[1].a", "&vs[1].a", Ꮡ(vs, 1).of(pair.Ꮡa)),
                ("h.arr[1]", "&h.arr[1]", field.at<nint>(1)),
                ("h.arr[1]", "a slice of it", Ꮡ(h.arr[..], 1)),
                ("h.arr[1]", "moved from &h.arr", Moved<array<nint>, nint>(field, 8)),
                ("rows[1][0]", "&rows[1][0]", Ꮡ(rows[1], 0)),
                ("rows[1][0]", "moved from &rows[1]", Moved<array<nint>, nint>(Ꮡ(rows, 1), 0)),
                ("k", "&k", Ꮡk),
                ("k", "a slice of one", Ꮡ(@unsafe.Slice(Ꮡk, 1), 0)),
                ("bits", "(*int)(&bits)", Ꮡbits.Reinterpret<ulong, nint>()),
                ("bits", "the same cast again", Ꮡbits.Reinterpret<ulong, nint>()),
                ("words[2]", "(*int)(&words[2])", Ꮡ(words, 2).Reinterpret<ulong, nint>()),
                ("words[2]", "a view of words", Ꮡ(wordsAsInts, 1)),
                ("words[2]", "moved from &words[0]", Moved<ulong, nint>(Ꮡ(words, 0), 16)),
                ("bits", "rebuilt from its bytes", Moved<byte, nint>(Ꮡ(@unsafe.Slice(Ꮡbits.Reinterpret<ulong, byte>(), 8), 0), 0)),
                ("words[2]", "rebuilt from the bytes", Moved<byte, nint>(Ꮡ(@unsafe.Slice(Ꮡ(words, 0).Reinterpret<ulong, byte>(), 32), 16), 0)),
                ("v.b", "rebuilt from v's bytes", Moved<byte, nint>(Ꮡ(@unsafe.Slice(Ꮡv.Reinterpret<pair, byte>(), 16), 8), 0)),
                ("v.b", "cast from v's bytes", @unsafe.Pointer.To<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(@unsafe.Slice(Ꮡv.Reinterpret<pair, byte>(), 16), 8)))),
                ("vs[2].b", "rebuilt from the bytes", Moved<byte, nint>(Ꮡ(@unsafe.Slice(Ꮡ(vs, 0).Reinterpret<pair, byte>(), 48), 40), 0)),
                ("C", "its address", new NativeBox<nint>((nuint)block)),
                ("C", "its address again", new NativeBox<nint>((nuint)block)),
                ("C+8", "moved", Moved<nint, nint>(new NativeBox<nint>((nuint)block), 8)),
                ("nil", "nil", go.ж<nint>.NilBox)
            ]);

            Assert.AreEqual((nint)0, k + (nint)bits + v.a);
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    // The bytes of a value, as unsafe.Slice shares them: a view of an element of another size.
    [TestMethod]
    public void PointersToBytes()
    {
        ref ulong x = ref heap(0UL, out ж<ulong> Ꮡx);
        slice<ulong> words = new ulong[2];
        ref pair v = ref heap(new pair(), out ж<pair> Ꮡv);
        slice<byte> bytes = @unsafe.Slice(Ꮡx.Reinterpret<ulong, byte>(), 8);
        slice<byte> second = @unsafe.Slice(Ꮡ(words, 1).Reinterpret<ulong, byte>(), 8);
        slice<byte> all = @unsafe.Slice(Ꮡ(words, 0).Reinterpret<ulong, byte>(), 16);
        slice<byte> fields = @unsafe.Slice(Ꮡv.Reinterpret<pair, byte>(), 16);

        Contract<byte>(
        [
            ("x+0", "(*byte)(&x)", Ꮡx.Reinterpret<ulong, byte>()),
            ("x+0", "&bytes[0]", Ꮡ(bytes, 0)),
            ("x+2", "&bytes[2]", Ꮡ(bytes, 2)),
            ("x+2", "a re-slice", Ꮡ(bytes[1..], 1)),
            ("x+2", "a second view", Ꮡ(@unsafe.Slice(Ꮡx.Reinterpret<ulong, byte>(), 8), 2)),
            ("x+2", "a view from an element", Ꮡ(@unsafe.Slice(Ꮡ(bytes, 1), 4), 1)),
            ("x+2", "moved from &x", Moved<ulong, byte>(Ꮡx, 2)),
            ("x+2", "moved from &bytes[0]", Moved<byte, byte>(Ꮡ(bytes, 0), 2)),
            ("words+8", "&second[0]", Ꮡ(second, 0)),
            ("words+8", "&all[8]", Ꮡ(all, 8)),
            ("words+8", "moved from &words[0]", Moved<ulong, byte>(Ꮡ(words, 0), 8)),
            ("words+11", "&second[3]", Ꮡ(second, 3)),
            ("words+11", "&all[11]", Ꮡ(all, 11)),
            ("v+0", "(*byte)(&v)", Ꮡv.Reinterpret<pair, byte>()),
            ("v+0", "&fields[0]", Ꮡ(fields, 0)),
            ("v+8", "&fields[8]", Ꮡ(fields, 8)),
            ("v+8", "(*byte)(&v.b)", Ꮡv.of(pair.Ꮡb).Reinterpret<nint, byte>()),
            ("v+8", "moved from &v", Moved<pair, byte>(Ꮡv, 8)),
            ("nil", "nil", go.ж<byte>.NilBox)
        ]);

        Assert.AreEqual(0UL, x + words[0] + (ulong)v.a);
    }

    // unsafe.Pointer has one number for a struct and its first field, so an array inside a struct is a place in the struct and
    // not its elements' (Known issues); every other place is one pointer by every route.
    [TestMethod]
    public void UnsafePointers()
    {
        slice<nint> t = new nint[] { 1, 2, 3, 4 };
        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);
        ref pair v = ref heap(new pair(), out ж<pair> Ꮡv);
        ref holder h = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡh);
        ж<array<nint>> fields = @unsafe.ArrayPointer<nint>.Of(Ꮡv.of(pair.Ꮡa), 2);
        ж<array<nint>> window = Ꮡ(go.array<nint>.Alias(t[1..], 3));
        @unsafe.Pointer field = @unsafe.Pointer.FromPinnedBox(Ꮡh.of(holder.Ꮡarr));

        Contract<uintptr>(
        [
            ("t[1]", "&t[1]", @unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1))),
            ("t[1]", "a window", @unsafe.Pointer.FromPinnedBox(window)),
            ("t[1]", "moved from &t[0]", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 0)), 8)),
            ("t[1]", "a moved *int", @unsafe.Pointer.FromPinnedBox(Moved<nint, nint>(Ꮡ(t, 3), -16))),
            ("a", "&a", @unsafe.Pointer.FromPinnedBox(Ꮡa)),
            ("a", "&a[0]", @unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0))),
            ("v", "&v", @unsafe.Pointer.FromPinnedBox(Ꮡv)),
            ("v", "&v.a", @unsafe.Pointer.FromPinnedBox(Ꮡv.of(pair.Ꮡa))),
            ("v", "an array view of v", @unsafe.Pointer.FromPinnedBox(fields)),
            ("v", "its element 0", @unsafe.Pointer.FromPinnedBox(fields.at<nint>(0))),
            ("v.b", "&v.b", @unsafe.Pointer.FromPinnedBox(Ꮡv.of(pair.Ꮡb))),
            ("v.b", "element 1 of the view", @unsafe.Pointer.FromPinnedBox(fields.at<nint>(1))),
            ("v.b", "moved from &v", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡv), 8)),
            ("h.arr", "&h.arr", field),
            ("h.arr", "moved by nothing", @unsafe.Add(field, 0)),
            ("nil", "nil", new @unsafe.Pointer(nil))
        ]);

        Assert.AreEqual((nint)0, a[0] + v.a + h.arr[0]);
    }

    [TestMethod]
    public void PointersToArrays()
    {
        slice<nint> t = new nint[] { 1, 2, 3, 4, 5 };
        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);
        ref holder h = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡh);
        slice<array<nint>> rows = new[] { new array<nint>(4), new array<nint>(4) };

        Contract<array<nint>>(
        [
            ("t[0:4]", "(*[4]int)(t)", Ꮡ(go.array<nint>.Alias(t, 4))),
            ("t[0:4]", "again", Ꮡ(go.array<nint>.Alias(t, 4))),
            ("t[0:4]", "from &t[0]", go.array<nint>.AliasPointer(Ꮡ(t, 0), 4)),
            ("t[1:5]", "(*[4]int)(t[1:])", Ꮡ(go.array<nint>.Alias(t[1..], 4))),
            ("a", "&a", Ꮡa),
            ("a", "(*[4]int)(a[:])", Ꮡ(go.array<nint>.Alias(a[..], 4))),
            ("h.arr", "&h.arr", Ꮡh.of(holder.Ꮡarr)),
            ("h.arr", "(*[4]int)(h.arr[:])", Ꮡ(go.array<nint>.Alias(h.arr[..], 4))),
            ("rows[1]", "&rows[1]", Ꮡ(rows, 1)),
            ("rows[1]", "(*[4]int)(rows[1][:])", Ꮡ(go.array<nint>.Alias(rows[1][..], 4))),
            ("rows[0]", "&rows[0]", Ꮡ(rows, 0)),
            ("nil", "nil", go.ж<array<nint>>.NilBox)
        ]);
    }

    [TestMethod]
    public void PointersToStructs()
    {
        ref pair v = ref heap(new pair(), out ж<pair> Ꮡv);
        slice<pair> vs = new pair[3];
        slice<byte> bytes = @unsafe.Slice(Ꮡv.Reinterpret<pair, byte>(), 16);
        slice<byte> all = @unsafe.Slice(Ꮡ(vs, 0).Reinterpret<pair, byte>(), 48);

        Contract<pair>(
        [
            ("v", "&v", Ꮡv),
            ("v", "from its first field", Moved<nint, pair>(Ꮡv.of(pair.Ꮡa), 0)),
            ("v", "from its second field", Moved<nint, pair>(Ꮡv.of(pair.Ꮡb), -8)),
            ("v", "cast from its bytes", @unsafe.Pointer.To<pair>(@unsafe.Pointer.FromPinnedBox(Ꮡ(bytes, 0)))),
            ("v", "moved from its bytes", Moved<byte, pair>(Ꮡ(bytes, 3), -3)),
            ("v", "from the byte view", Ꮡv.Reinterpret<pair, byte>().Reinterpret<byte, pair>()),
            ("vs[1]", "cast from the bytes", @unsafe.Pointer.To<pair>(@unsafe.Pointer.FromPinnedBox(Ꮡ(all, 16)))),
            ("vs[1]", "cast from its own bytes", @unsafe.Pointer.To<pair>(@unsafe.Pointer.FromPinnedBox(Ꮡ(@unsafe.Slice(Ꮡ(vs, 1).Reinterpret<pair, byte>(), 16), 0)))),
            ("vs[1]", "&vs[1]", Ꮡ(vs, 1)),
            ("vs[1]", "moved from &vs[0]", Moved<pair, pair>(Ꮡ(vs, 0), 16)),
            ("vs[1]", "moved from &vs[2]", Moved<pair, pair>(Ꮡ(vs, 2), -16)),
            ("vs[2]", "&vs[2]", Ꮡ(vs, 2)),
            ("nil", "nil", go.ж<pair>.NilBox)
        ]);

        Assert.AreEqual((nint)0, v.a);
    }
}
