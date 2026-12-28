// AtomicPointerOverNilVariableTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using atomic = go.sync.atomic_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// sync/atomic's LoadPointer, StorePointer, SwapPointer and CompareAndSwapPointer over a variable whose pointer is nil. Go reads and writes the
/// variable; only a nil ADDRESS panics. They reached the slot through <c>.Value</c>, which refuses a box that HOLDS nil, so
/// <c>var p unsafe.Pointer; atomic.StorePointer(&amp;p, q)</c> panicked as a nil dereference. CompareAndSwapPointer already
/// read the slot itself. The second form, over a <c>*T</c> variable, is what the converter emits for a cast to
/// <c>*unsafe.Pointer</c>.
/// </summary>
[TestClass]
public class AtomicPointerOverNilVariableTests
{
    private static readonly @unsafe.Pointer s_value = new((uintptr)0x1234);

    [TestMethod]
    public void StorePointerWritesAVariableThatHoldsNil()
    {
        heap(default(@unsafe.Pointer)!, out ж<@unsafe.Pointer> slot);
        atomic.StorePointer(slot, s_value);
        Assert.AreSame(s_value, slot.ValueSlot);
    }

    [TestMethod]
    public void SwapPointerAnswersNilAndWritesAVariableThatHoldsNil()
    {
        heap(default(@unsafe.Pointer)!, out ж<@unsafe.Pointer> slot);
        Assert.IsTrue(atomic.SwapPointer(slot, s_value) == nil);
        Assert.AreSame(s_value, slot.ValueSlot);
    }

    [TestMethod]
    public void LoadPointerAnswersNilForAVariableThatHoldsNil()
    {
        heap(default(@unsafe.Pointer)!, out ж<@unsafe.Pointer> slot);
        Assert.IsTrue(atomic.LoadPointer(slot) == nil);
    }

    [TestMethod]
    public void APointerVariableThatHoldsNilIsLoadedAndStored()
    {
        heap((nint)7, out ж<nint> target);
        heap(default(ж<nint>)!, out ж<ж<nint>> slot);

        Assert.IsTrue(atomic.LoadPointer(slot) == nil);
        atomic.StorePointer(slot, target);
        Assert.AreSame(target, slot.ValueSlot);
        Assert.AreSame(target, @unsafe.Pointer.To<nint>(atomic.LoadPointer(slot)), "the load is the Pointer that retains the box");
    }

    // SwapPointer and CompareAndSwapPointer over a *T variable, the converter's emission for the cast to *unsafe.Pointer
    // (`atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), x)`). The old value comes back as the Pointer that
    // retains it, and the compare is Go pointer equality on the boxes.
    [TestMethod]
    public void APointerVariableIsSwappedFromNilAndBack()
    {
        heap((nint)7, out ж<nint> target);
        heap(default(ж<nint>)!, out ж<ж<nint>> slot);

        Assert.IsTrue(atomic.SwapPointer(slot, target) == nil, "the old value of a variable that holds nil is nil");
        Assert.AreSame(target, slot.ValueSlot);
        Assert.AreSame(target, @unsafe.Pointer.To<nint>(atomic.SwapPointer(slot, global::go.ж<nint>.NilBox)), "the old value retains its box");
        Assert.IsTrue(slot.ValueSlot == nil);
    }

    [TestMethod]
    public void APointerVariableIsComparedAndSwappedByPointerEquality()
    {
        heap((nint)7, out ж<nint> first);
        heap((nint)8, out ж<nint> second);
        heap(default(ж<nint>)!, out ж<ж<nint>> slot);

        Assert.IsTrue(atomic.CompareAndSwapPointer(slot, global::go.ж<nint>.NilBox, first), "nil old against a variable that holds nil");
        Assert.AreSame(first, slot.ValueSlot);
        Assert.IsFalse(atomic.CompareAndSwapPointer(slot, global::go.ж<nint>.NilBox, second), "a second swap from nil fails");
        Assert.IsFalse(atomic.CompareAndSwapPointer(slot, second, second), "another pointer as old does not swap");
        Assert.AreSame(first, slot.ValueSlot);
        Assert.IsTrue(atomic.CompareAndSwapPointer(slot, first, global::go.ж<nint>.NilBox), "the held pointer as old swaps to nil");
        Assert.IsTrue(slot.ValueSlot == nil);
        Assert.ThrowsException<PanicException>(() => atomic.SwapPointer(global::go.ж<global::go.ж<nint>>.NilBox, first));
        Assert.ThrowsException<PanicException>(() => atomic.CompareAndSwapPointer(global::go.ж<global::go.ж<nint>>.NilBox, global::go.ж<nint>.NilBox, first));
    }

    [TestMethod]
    public void ANilAddressStillPanicsAndKeepsTheSharedNilBoxNil()
    {
        ж<@unsafe.Pointer> none = global::go.ж<@unsafe.Pointer>.NilBox;

        Assert.ThrowsException<PanicException>(() => atomic.StorePointer(none, s_value));
        Assert.ThrowsException<PanicException>(() => atomic.SwapPointer(none, s_value));
        Assert.ThrowsException<PanicException>(() => atomic.LoadPointer(none));
        Assert.ThrowsException<PanicException>(() => atomic.StorePointer(global::go.ж<global::go.ж<nint>>.NilBox, global::go.ж<nint>.NilBox));
        Assert.ThrowsException<PanicException>(() => atomic.LoadPointer(global::go.ж<global::go.ж<nint>>.NilBox));
        Assert.ThrowsException<PanicException>(() => _ = none.ValueSlot, "the process-wide nil box has no slot a store could reach");
    }
}
