// ArrayOwnersTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// ArrayOwners ties the storage of an object's arrays to the object (J438). These count its work: a registration on each element of one
/// slice walked the whole slice each time, so 8,000 cleanups took 82 seconds (J488).
/// </summary>
[TestClass]
public class ArrayOwnersTests
{
    private struct Record()
    {
        [GoArrayDims(4)] public array<nint> A = new(4);
        public nint N = 0;
    }

    private static slice<Record> records(int count)
    {
        slice<Record> all = new slice<Record>(count);

        for (int i = 0; i < count; i++)
            all[i] = new Record();

        return all;
    }

    [TestMethod]
    [DataRow(500)]
    [DataRow(20_000)]
    public void ARegistrationOnEachElementLooksAtEachArrayTwiceAtMost(int count)
    {
        slice<Record> all = records(count);

        long visited = 0;

        for (int i = 0; i < count; i++)
            visited += ArrayOwners.TieCounted(new ElemRefBox<Record>(all, i));

        // Once for the element that is named, and once for the slice's share.
        Assert.IsTrue(visited <= 2L * count, $"{visited} arrays looked at for {count} registrations");
    }

    [TestMethod]
    public void OneRegistrationOnALongSliceLooksAtOneShare()
    {
        slice<Record> all = records(200_000);

        Assert.AreEqual(1 + ArrayOwners.Share, ArrayOwners.TieCounted(new ElemRefBox<Record>(all, 0)));
        Assert.AreEqual(1 + ArrayOwners.Share, ArrayOwners.TieCounted(new ElemRefBox<Record>(all, 0)), "the next one goes on");
    }

    // A weak pointer lives as long as what KeyOf names: the storage of an array, which every pointer to the array shares, but the variable
    // itself where it is exempt (unique.Make([4]int{...}), whose array a stack slot may still have).
    [TestMethod]
    [DataRow(true)]
    [DataRow(false)]
    public void AnExemptArrayIsKeyedByItsVariable(bool exempt)
    {
        ж<array<nint>> box = Ꮡ(new nint[] { 1, 2 }.array());

        if (exempt)
            ArrayOwners.Exempt(box);

        Assert.AreSame(exempt ? box : box.Value.Source, KeptPointers.KeyOf(box));
        Assert.AreEqual(exempt, ReferenceEquals(box, KeptPointers.Keep(box)));
    }

    [TestMethod]
    [DataRow(true)]
    [DataRow(false)]
    public void AnExemptVariableIsNotKeptByTheStorageOfItsArray(bool exempt)
    {
        (WeakReference variable, nint[] storage) = one(exempt);

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        Assert.AreEqual(!exempt, variable.IsAlive);
        GC.KeepAlive(storage);

        [MethodImpl(MethodImplOptions.NoInlining)]
        static (WeakReference, nint[]) one(bool exempt)
        {
            ж<Record> box = Ꮡ(new Record());

            if (exempt)
                ArrayOwners.Exempt(box);

            ArrayOwners.Tie(box);
            return (new WeakReference(box), box.Value.A.Source);
        }
    }

    [TestMethod]
    public void AnArrayOfAnyElementOfAShortSliceKeepsTheSlice()
    {
        (WeakReference storage, slice<nint> held) = tied();

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        Assert.IsTrue(storage.IsAlive, "a slice of the array of an element that no registration named");
        GC.KeepAlive(held.Source);

        [MethodImpl(MethodImplOptions.NoInlining)]
        static (WeakReference, slice<nint>) tied()
        {
            slice<Record> all = records(100);
            ArrayOwners.Tie(new ElemRefBox<Record>(all, 3));

            return (new WeakReference(((ж<Record>)new ElemRefBox<Record>(all, 0)).ReferentObject), all[77].A[..2]);
        }
    }
}
