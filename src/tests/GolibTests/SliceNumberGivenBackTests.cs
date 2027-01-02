// SliceNumberGivenBackTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using @unsafe = go.unsafe_package;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// The number that reflect's <c>Value.Pointer</c> gives for a slice or a string, given back as a pointer in one expression as
/// Go allows (<c>unsafe.Pointer(v.Pointer())</c>), and an array pointer over a slice's elements. The behavioral row
/// ReflectArrayOverSlice compares the reads and writes with Go; here are the edges a Go program cannot be compared on: a
/// number that nothing holds any more, one past the storage, and one that never named a slice.
/// </summary>
[TestClass]
public class SliceNumberGivenBackTests
{
    private static uintptr numberOf(slice<@string> s) => reflect.ValueOf(s).Pointer();

    [TestMethod]
    public void TheNumberNamesTheSlicesOwnElement()
    {
        slice<@string> s = new[] { (@string)"a", (@string)"b", (@string)"c" };

        ж<@string> first = @unsafe.Pointer.To<@string>((@unsafe.Pointer)numberOf(s));
        first.Value = "z";

        Assert.AreEqual("z", (string)s[0]);
        Assert.IsTrue(first == Ꮡs(s, 0), "&s[0] and the pointer of its number are one pointer");

        ж<@string> next = @unsafe.Pointer.To<@string>((@unsafe.Pointer)(uintptr)(numberOf(s) + 16));
        Assert.AreEqual("b", (string)next.Value);
        Assert.IsTrue(next == Ꮡs(s, 1));
    }

    [TestMethod]
    public void ANumberPastTheStorageNamesNothing()
    {
        slice<@string> s = new[] { (@string)"a", (@string)"b" };

        Assert.IsNull(((@unsafe.Pointer)(uintptr)(numberOf(s) + 32)).RetainedSource);
        GC.KeepAlive(s);
    }

    [TestMethod]
    public void TheNumberOfACollectedSliceNamesNothing()
    {
        uintptr number = numberOfDeadSlice();

        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, true, true);
            GC.WaitForPendingFinalizers();
        }

        Assert.IsNull(((@unsafe.Pointer)number).RetainedSource, "the number keeps nothing alive");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static uintptr numberOfDeadSlice() => numberOf(new[] { (@string)"dead", (@string)"slice" });

    [TestMethod]
    public void TheNumberOfAMapOrAChannelNamesNoElement()
    {
        map<@string, nint> m = new() { ["a"] = 1 };
        channel<nint> c = new(1);

        Assert.IsNull(((@unsafe.Pointer)reflect.ValueOf(m).Pointer()).RetainedSource);
        Assert.IsNull(((@unsafe.Pointer)reflect.ValueOf(c).Pointer()).RetainedSource);
    }

    [TestMethod]
    public void AnArrayLongerThanTheStorageHasTheElementsThereAre()
    {
        slice<nint> s = new nint[] { 1, 2, 3 };
        reflect.Value v = reflect.ValueOf(s);

        // `(*[1 << 20]int)(p)[:n:n]` is a promise that at least n are there, as over &s[0].
        ж<array<nint>> all = @unsafe.Pointer.ToArray<nint>(v.UnsafePointer(), 1 << 20);
        all.Value[2] = 9;

        Assert.AreEqual((nint)9, s[2]);
    }

    [TestMethod]
    public void APointerValueCarriesItsBox()
    {
        ж<@string> p = Ꮡ((@string)"a");
        @unsafe.Pointer word = reflect.ValueOf(p).UnsafePointer();

        Assert.AreSame(p, word.RetainedSource);
        Assert.AreEqual((uintptr)@unsafe.Pointer.FromPinnedBox(p), (uintptr)word, "under the number unsafe.Pointer(p) has");
    }

    private static ж<T> Ꮡs<T>(slice<T> s, nint index) => builtin.Ꮡ(s, index);

    private static ж<T> Ꮡ<T>(T value) => builtin.Ꮡ(value);
}
