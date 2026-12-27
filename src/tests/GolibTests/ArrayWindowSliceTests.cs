// ArrayWindowSliceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

/// <summary>
/// A slice made from an array shares its elements when the array is a window over part of a longer backing, what
/// <c>(*[8]byte)(b[40:])</c> points to: through the constructors, and through reflect's Slice and Slice3
/// (<see cref="GoReflect.SliceWindow(object, System.Type, nint, nint)"/>). The converted forms are in the
/// SliceToArrayPointerAlias behavioral row.
/// </summary>
[TestClass]
public class ArrayWindowSliceTests
{
    private static (slice<int> buffer, array<int> window) WindowOfFour()
    {
        slice<int> buffer = new int[] { 0, 1, 2, 3, 4, 5, 6, 7, 8, 9 };

        return (buffer, ~go.array<int>.AliasPointer(buffer[3..], 4));
    }

    private static void Shares(slice<int> buffer, slice<int> made, nint at, nint length, nint capacity)
    {
        Assert.AreEqual(length, made.Length);
        Assert.AreEqual(capacity, made.Capacity);
        made[0] = 70;
        Assert.AreEqual(70, buffer[at]);
        buffer[at] = 71;
        Assert.AreEqual(71, made[0]);
    }

    [TestMethod]
    public void ConstructorsShareAWindow()
    {
        (slice<int> buffer, array<int> window) = WindowOfFour();

        Shares(buffer, new slice<int>(window), 3, 4, 4);
        Shares(buffer, new slice<int>(window, 1), 4, 3, 3);
        Shares(buffer, new slice<int>(window, 1, 3), 4, 2, 3);
    }

    [TestMethod]
    public void ReflectSharesAWindow()
    {
        (slice<int> buffer, array<int> window) = WindowOfFour();

        Shares(buffer, (slice<int>)GoReflect.SliceWindow(window, typeof(int), 1, 3), 4, 2, 3);
        Shares(buffer, (slice<int>)GoReflect.SliceWindow(window, typeof(int), 1, 2, 3), 4, 1, 2);
    }

    [TestMethod]
    public void AWholeArrayIsSharedAsBefore()
    {
        array<int> whole = new(new int[] { 1, 2, 3 });
        slice<int> made = new(whole);

        made[1] = 9;
        Assert.AreEqual(9, whole[1]);
        Assert.AreEqual(3, made.Capacity);
        Assert.AreEqual(0, new slice<int>(default(array<int>)).Length);
    }

    [TestMethod]
    public void ABoundPastTheWindowPanicsAsForAnArray()
    {
        (_, array<int> window) = WindowOfFour();

        PanicException high = Assert.ThrowsException<PanicException>(() => new slice<int>(window, 1, 5));
        StringAssert.Contains(high.Message, "slice bounds out of range [:5] with length 4");
        Assert.ThrowsException<PanicException>(() => new slice<int>(window, 3, 2));
    }
}
