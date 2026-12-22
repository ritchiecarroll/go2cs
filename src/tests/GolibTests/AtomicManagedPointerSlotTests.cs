// AtomicManagedPointerSlotTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using atomic = go.sync.atomic_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// sync/atomic's StorePointer, SwapPointer and CompareAndSwapPointer over a typed pointer slot, ж&lt;ж&lt;T&gt;&gt;: the
/// overloads the converter emits for `(*unsafe.Pointer)(unsafe.Pointer(p))` with p a **T. They write the slot p names,
/// and CompareAndSwapPointer compares Go POINTERS: two boxes over one element (`&amp;arr[1]` spelled twice) are one
/// pointer, so the swap happens, and a null slot and a nil box are one nil. A reference comparison would see two boxes.
/// </summary>
[TestClass]
public class AtomicManagedPointerSlotTests
{
    private static ж<nint> box(nint value)
    {
        heap(value, out ж<nint> Ꮡvalue);
        return Ꮡvalue;
    }

    [TestMethod]
    public void StorePointerWritesTheSlot()
    {
        ж<nint> Ꮡx = box(1);
        ж<nint>? slot = null;
        heap(slot, out ж<ж<nint>> Ꮡslot);

        atomic.StorePointer(Ꮡslot, Ꮡx);

        Assert.AreSame(Ꮡx, Ꮡslot.ValueSlot, "the slot holds the stored pointer");
        Assert.AreSame(Ꮡx, @unsafe.Pointer.To<nint>(atomic.LoadPointer(Ꮡslot)), "and (*T)(LoadPointer) reads it back");
    }

    [TestMethod]
    public void SwapPointerReturnsTheOldPointerAndWritesTheSlot()
    {
        ж<nint> Ꮡx = box(1);
        ж<nint> Ꮡy = box(2);
        heap(Ꮡx, out ж<ж<nint>> Ꮡslot);

        @unsafe.Pointer old = atomic.SwapPointer(Ꮡslot, Ꮡy);

        Assert.AreSame(Ꮡx, @unsafe.Pointer.To<nint>(old), "(*T)(old) is the pointer the slot held");
        Assert.AreSame(Ꮡy, Ꮡslot.ValueSlot, "the slot holds the new pointer");
    }

    [TestMethod]
    public void SwapPointerFromNilReturnsNil()
    {
        ж<nint> Ꮡy = box(2);
        ж<nint>? slot = null;
        heap(slot, out ж<ж<nint>> Ꮡslot);

        @unsafe.Pointer old = atomic.SwapPointer(Ꮡslot, Ꮡy);

        Assert.IsTrue(@unsafe.Pointer.To<nint>(old) == nil, "the slot held nil");
        Assert.AreSame(Ꮡy, Ꮡslot.ValueSlot);
    }

    // The red arm for a reference comparison: &arr[1] spelled twice is two boxes over one element.
    [TestMethod]
    public void CompareAndSwapPointerTakesOneAddressSpelledTwice()
    {
        heap(new array<nint>(3), out ж<array<nint>> Ꮡarr);
        heap(Ꮡarr.at<nint>(1), out ж<ж<nint>> Ꮡslot);
        ж<nint> sameElement = Ꮡarr.at<nint>(1);
        ж<nint> installed = Ꮡarr.at<nint>(2);

        Assert.AreNotSame(Ꮡslot.ValueSlot, sameElement, "two boxes over one element: the shape under test");

        Assert.IsTrue(atomic.CompareAndSwapPointer(Ꮡslot, sameElement, installed), "Go compares pointers: both name arr[1]");
        Assert.AreSame(installed, Ꮡslot.ValueSlot, "and a reported swap swapped");
    }

    [TestMethod]
    public void CompareAndSwapPointerRefusesAnotherAddress()
    {
        heap(new array<nint>(3), out ж<array<nint>> Ꮡarr);
        ж<nint> stored = Ꮡarr.at<nint>(1);
        heap(stored, out ж<ж<nint>> Ꮡslot);

        Assert.IsFalse(atomic.CompareAndSwapPointer(Ꮡslot, Ꮡarr.at<nint>(0), Ꮡarr.at<nint>(2)));
        Assert.AreSame(stored, Ꮡslot.ValueSlot, "the slot keeps its pointer");
    }

    [TestMethod]
    public void CompareAndSwapPointerFromNil()
    {
        ж<nint> Ꮡx = box(1);
        ж<nint>? slot = null;
        heap(slot, out ж<ж<nint>> Ꮡslot);

        Assert.IsTrue(atomic.CompareAndSwapPointer(Ꮡslot, default(ж<nint>), Ꮡx), "a null slot holds Go's nil");
        Assert.AreSame(Ꮡx, Ꮡslot.ValueSlot);
        Assert.IsFalse(atomic.CompareAndSwapPointer(Ꮡslot, default(ж<nint>), box(2)), "and then it does not");
        Assert.AreSame(Ꮡx, Ꮡslot.ValueSlot);
    }

    [TestMethod]
    public void TheWritesPanicOnANilAddress()
    {
        ж<ж<nint>>? nilAddress = null;

        Assert.ThrowsException<PanicException>(() => atomic.StorePointer(nilAddress!, box(1)));
        Assert.ThrowsException<PanicException>(() => atomic.SwapPointer(nilAddress!, box(1)));
        Assert.ThrowsException<PanicException>(() => atomic.CompareAndSwapPointer(nilAddress!, default(ж<nint>), box(1)));
    }
}
