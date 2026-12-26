// InlineSliceStorageTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using go;
using go.arrays;
using static go.builtin;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The storage <see cref="ж{T}.ΔInlineSlice{TElem}"/> slices (go-winio Part 2, P3's review 2026-11-15, items 3a and 3b).
/// A slice of an inline array aliases the array's own bytes, so the storage must hold still for as long as the slice
/// lives: managed storage that can be pinned is pinned through its box; NATIVE storage already holds still and needs no
/// pin; managed storage that GCHandle does not pin (a root that holds a managed reference) is held by FieldHold.
/// </summary>
[TestClass]
public class InlineSliceStorageTests
{
    // win.GUID as an admitting package emits it: Data4 is an inline array (a go.arrays member), so the struct holds no
    // managed reference and can sit in C memory.
    private struct Guid
    {
        public uint Data1;
        public ushort Data2;
        public ushort Data3;
        public array8<byte> Data4;

        internal static ref ushort ᏑData3(ref Guid g) => ref g.Data3;
        internal static ref array8<byte> ᏑData4(ref Guid g) => ref g.Data4;
    }

    // P3's 3b shape: `type P struct { ID guid.GUID; name string }`. The string makes the root reference-bearing.
    private struct Holder
    {
        public Guid ID;
        public @string name;

        internal static ref Guid ᏑID(ref Holder h) => ref h.ID;
    }

    // 3a: a field of a struct in C memory needs no pin, and the slice is a window over that memory: a write through the
    // slice is read through the memory, and back. READ GREEN BEFORE ANY CHANGE (2026-11-15): ж.of over a native root
    // hands out a NativeBox at the field's Go address (FieldRefBox.NativeFieldBox), whose NativeAddress is that
    // address, so ΔInlineSlice's refusal does not fire. The native-rooted FieldRefBox P3 read survives only where the
    // field's Go offset cannot be resolved, which an emitted accessor (Ꮡ<field>) always resolves. Kept as the guard.
    [TestMethod]
    public unsafe void AFieldOfAStructInNativeMemorySlicesOverThatMemory()
    {
        nint block = Marshal.AllocHGlobal(sizeof(Guid));

        try
        {
            NativeMemory.Clear((void*)block, (nuint)sizeof(Guid));

            var native = (ж<Guid>)(uintptr)(nuint)block;
            ж<array8<byte>> field = native.of((FieldRefFunc<Guid, array8<byte>>)Guid.ᏑData4);

            slice<byte> s = field.ΔInlineSlice<byte>();

            Assert.AreEqual((nint)8, s.Length);
            Assert.AreEqual((nint)8, s.Capacity);

            s[0] = 0xAB;
            Assert.AreEqual((byte)0xAB, ((byte*)block)[8], "a write through the slice reaches the native struct's Data4[0]");

            ((byte*)block)[15] = 0xCD;
            Assert.AreEqual((byte)0xCD, s[7], "a write to the native struct's Data4[7] is read through the slice");
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    // The control for 3a: the managed, reference-free root slices as it did (the box is pinned and the slice aliases it).
    [TestMethod]
    public void AFieldOfAReferenceFreeManagedStructSlicesItsOwnBytes()
    {
        var box = new StandardBox<Guid>(new Guid());
        ж<array8<byte>> field = box.of((FieldRefFunc<Guid, array8<byte>>)Guid.ᏑData4);

        slice<byte> s = field.ΔInlineSlice<byte>();
        s[1] = 7;
        Assert.AreEqual((byte)7, box.Value.Data4[1]);

        box.Value.Data4[2] = 9;
        Assert.AreEqual((byte)9, s[2]);
    }

    // 3b: a root holding a managed reference is held as unsafe.Slice holds one for a number field (FieldHold.cs), and the
    // slice keeps the hold.
    [TestMethod]
    public void AFieldOfAReferenceBearingRootSlicesItsOwnBytes()
    {
        var box = new StandardBox<Holder>(new Holder { name = "beside the GUID" });
        ж<array8<byte>> field = box.of((FieldRefFunc<Holder, Guid>)Holder.ᏑID).of((FieldRefFunc<Guid, array8<byte>>)Guid.ᏑData4);

        slice<byte> s = field.ΔInlineSlice<byte>();
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
        s[1] = 7;
        Assert.AreEqual((byte)7, box.Value.ID.Data4[1]);

        box.Value.ID.Data4[2] = 9;
        Assert.AreEqual((byte)9, s[2]);
        Assert.AreEqual("beside the GUID", (string)box.Value.name);
    }

    // A pointer moved out of the array to the field beside it is that field's pointer, from the array's pointer, from an
    // element's and from an element of a slice of it, and hashes as it, so that a map keyed by one finds the other.
    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void APointerMovedOutOfTheArrayIsTheOneBesideIt(bool besideAReference)
    {
        ж<Guid> root = besideAReference
            ? new StandardBox<Holder>(new Holder { name = "beside the GUID" }).of((FieldRefFunc<Holder, Guid>)Holder.ᏑID)
            : new StandardBox<Guid>(new Guid());
        ж<array8<byte>> field = root.of((FieldRefFunc<Guid, array8<byte>>)Guid.ᏑData4);
        ж<array<byte>> array = field.ΔInlineArray<byte>();
        slice<byte> s = field.ΔInlineSlice<byte>();

        var start = @unsafe.Pointer.FromPinnedBox(root);
        var beside = @unsafe.Pointer.FromPinnedBox(root.of((FieldRefFunc<Guid, ushort>)Guid.ᏑData3));

        foreach ((object pointer, int at) in new (object, int)[]
        {
            (@unsafe.Pointer.FromPinnedBox(array), 0),
            (@unsafe.Pointer.FromPinnedBox(array.at<byte>(0)), 0),
            (@unsafe.Pointer.FromPinnedBox(array.at<byte>(3)), 3),
            (@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 5)), 5),
        })
        {
            var from = (@unsafe.Pointer)pointer;

            foreach ((@unsafe.Pointer moved, @unsafe.Pointer expected) in new[]
            {
                (@unsafe.Add(from, -8 - at), start),
                (@unsafe.Add(from, -2 - at), beside),
                (@unsafe.Add(from, -at), @unsafe.Pointer.FromPinnedBox(array)),
            })
            {
                Assert.IsTrue(moved == expected, $"from element {at}");
                Assert.AreEqual(expected.GetHashCode(), moved.GetHashCode(), $"the hash, from element {at}");
            }
        }
    }
}
