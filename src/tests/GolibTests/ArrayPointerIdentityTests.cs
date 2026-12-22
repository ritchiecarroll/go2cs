// ArrayPointerIdentityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Two pointers to one Go array are equal and hash alike, whichever box holds the header: a variable, a window on a slice,
/// a struct's field, an element of an array of arrays (ж.ArrayIdentity.cs). The converted forms are the
/// ArrayPointerIdentity behavioral row.
/// </summary>
[TestClass]
public class ArrayPointerIdentityTests
{
    private struct holder
    {
        internal nint k;
        internal array<nint> arr;
    }

    private struct pair
    {
        internal nint a;
        internal nint b;

        // Named as the generated accessor is: a field's Go offset is resolved from its name.
        internal static ref nint Ꮡb(ref pair instance) => ref instance.b;
    }

    private static slice<nint> Five() => new nint[] { 10, 20, 30, 40, 50 };

    private static ж<array<nint>> Window(slice<nint> s) => Ꮡ(go.array<nint>.Alias(s, 4));

    private static void OnePointer<T>(ж<T> p, ж<T> q)
    {
        Assert.IsTrue(p == q, "p == q");
        Assert.IsTrue(q == p, "q == p");
        Assert.IsTrue(p.Equals((object)q), "as objects");
        Assert.AreEqual(p.GetHashCode(), q.GetHashCode(), "equal pointers hash alike");
        Assert.AreEqual(p.PointerOrderToken, p.PointerOrderToken, "a token is stable");
    }

    private static void TwoPointers<T>(ж<T> p, ж<T> q)
    {
        Assert.IsFalse(p == q, "p == q");
        Assert.IsFalse(q == p, "q == p");
    }

    [TestMethod]
    public void WindowsOverOneSliceAreOnePointerAndOverItsNextElementAnother()
    {
        slice<nint> s = Five();

        OnePointer(Window(s), Window(s));
        TwoPointers(Window(s), Window(s[1..]));
        TwoPointers(Window(s), Window(Five()));
    }

    [TestMethod]
    public void AVariablesPointerIsItsSlicesArrayPointer()
    {
        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);

        OnePointer(Ꮡa, Window(a[..]));
        TwoPointers(Ꮡa, Ꮡ(a.Clone()));
    }

    [TestMethod]
    public void AFieldAndAnElementAreTheirArrays()
    {
        ref holder x = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡx);
        ж<array<nint>> field = Ꮡx.of((ref holder v) => ref v.arr);
        OnePointer(field, Window(x.arr[..]));

        slice<array<nint>> rows = new[] { new array<nint>(4), new array<nint>(4) };
        OnePointer(Ꮡ(rows, 1), Window(rows[1][..]));
        TwoPointers(Ꮡ(rows, 0), Window(rows[1][..]));
        TwoPointers(Ꮡ(rows, 0), field);
    }

    private static ж<T> Moved<T>(@unsafe.Pointer p, int by) => @unsafe.Pointer.To<T>(@unsafe.Add(p, by));

    // `(*int)(unsafe.Add(unsafe.Pointer(&t[1]), -8))` is &t[0]: a moved pointer is a place in the value it was moved in.
    [TestMethod]
    public void APointerMovedWithinAValueIsThePointerToThatPlace()
    {
        slice<nint> t = Five();
        OnePointer(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1)), -8), Ꮡ(t, 0));
        OnePointer(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Window(t[1..])), 16), Ꮡ(t, 3));
        TwoPointers(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1)), 8), Ꮡ(t, 1));
        TwoPointers(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1)), 8), Ꮡ(Five(), 2));

        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);
        OnePointer(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡa), 24), Ꮡa.at<nint>(3));

        ref pair v = ref heap(new pair(), out ж<pair> Ꮡv);
        OnePointer(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡv), 8), Ꮡv.of(pair.Ꮡb));
        slice<pair> vs = new pair[3];
        OnePointer(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(vs, 0)), 40), Ꮡ(vs, 2).of(pair.Ꮡb));

        Assert.IsTrue(AreEqual(Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 1)), 8), Ꮡ(t, 2)), "in interfaces");
        map<ж<nint>, nint> m = new() { [Ꮡ(t, 2)] = 7 };
        Assert.AreEqual((nint)7, m[Moved<nint>(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 0)), 16)]);
    }

    // C memory was derived from no Go value: its pointer is its address, and never a Go value's.
    [TestMethod]
    public void APointerToCMemoryKeepsItsAddressIdentity()
    {
        nint block = System.Runtime.InteropServices.Marshal.AllocHGlobal(16);

        try
        {
            ж<nint> p = new NativeBox<nint>((nuint)block);
            OnePointer(p, new NativeBox<nint>((nuint)block));
            Assert.AreEqual(((nuint)block).GetHashCode(), p.GetHashCode());
            TwoPointers(p, Ꮡ(Five(), 0));
            TwoPointers(p, go.ж<nint>.NilBox);
        }
        finally
        {
            System.Runtime.InteropServices.Marshal.FreeHGlobal(block);
        }
    }

    // One Go pointer type is held by boxes of several classes: an interface compares the pointers, not the classes.
    [TestMethod]
    public void InAnInterfaceAFieldsPointerIsItsSlicesArrayPointer()
    {
        ref holder x = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡx);
        ж<array<nint>> field = Ꮡx.of((ref holder v) => ref v.arr);
        ж<array<nint>> window = Window(x.arr[..]);

        Assert.AreNotEqual(field.GetType(), window.GetType(), "premise: two classes");
        Assert.IsTrue(AreEqual(field, window));
        Assert.IsTrue(AreEqual(window, field));
        Assert.IsFalse(AreEqual(field, Window(Five())));
        Assert.IsFalse(AreEqual(field, Ꮡx), "a pointer of another type");

        map<object, nint> m = new() { [field] = 1 };
        Assert.AreEqual((nint)1, m[window]);

        // *uintptr and unsafe.Pointer are two Go types, though one box class derives from the other.
        ж<uintptr> word = Ꮡ((uintptr)(nuint)0x1000);
        Assert.IsFalse(AreEqual(word, new @unsafe.Pointer((uintptr)(nuint)0x1000)));
    }

    // The start is the backing, so the hash holds across everything that changes what the array holds.
    [TestMethod]
    public void AKeyIsFoundAfterEveryKindOfStore()
    {
        slice<nint> s = Five();
        ж<array<nint>> p = Window(s);
        int hash = p.GetHashCode();

        p.ValueSlot.Assign(new array<nint>(new nint[] { 1, 2, 3, 4 }));
        Assert.AreEqual(hash, p.GetHashCode(), "a whole assignment");

        Assert.IsTrue(((IUntypedSlotAccess)p).TryStoreThrough(new array<nint>(new nint[] { 5, 6, 7, 8 })));
        Assert.AreEqual(hash, p.GetHashCode(), "an untyped store");
        Assert.AreEqual((nint)5, s[0], "which reaches the slice the array is a window on");

        ((IGoReflectBox)p).WriteBoxSlot(new array<nint>(new nint[] { 9, 9, 9, 9 }));
        Assert.AreEqual(hash, p.GetHashCode(), "reflect's store");
        Assert.AreEqual((nint)9, s[3]);
    }

    // A named array fills its backing on first use. The first question asked of its pointer fills the variable's own.
    [TestMethod]
    public void AZeroNamedArraysHashIsItsVariablesBacking()
    {
        ref FloorSmallMem local = ref heap(new FloorSmallMem(), out ж<FloorSmallMem> Ꮡlocal);
        int hash = Ꮡlocal.GetHashCode();

        local[3] = 7;

        Assert.AreEqual(hash, Ꮡlocal.GetHashCode(), "the first write kept the backing the hash was of");
        Assert.AreEqual((byte)7, Ꮡlocal.ValueSlot[3]);
        OnePointer(Ꮡlocal, Ꮡlocal);
    }

    [TestMethod]
    public void AnArrayAndItsFirstElementAreOneUnsafePointer()
    {
        ref array<nint> a = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡa);
        slice<nint> s = Five();

        Assert.IsTrue(@unsafe.Pointer.FromPinnedBox(Ꮡa) == @unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0)));
        Assert.IsTrue(@unsafe.Pointer.FromPinnedBox(Window(s[1..])) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)));
        Assert.IsFalse(@unsafe.Pointer.FromPinnedBox(Window(s[1..])) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)));
        Assert.AreEqual(@unsafe.Pointer.FromPinnedBox(Ꮡa).GetHashCode(), @unsafe.Pointer.FromPinnedBox(Ꮡa.at<nint>(0)).GetHashCode());
    }

    // An array of strings has no address: its number is its order token, which is its element 0's.
    [TestMethod]
    public void AnArrayOfStringsHasItsFirstElementsNumberAndBothResolve()
    {
        slice<@string> s = new @string[] { "a", "b", "c" };
        ж<array<@string>> w = Ꮡ(go.array<@string>.Alias(s[1..], 2));
        uintptr number = (uintptr)w;

        Assert.AreEqual(((uintptr)Ꮡ(s, 1)).Value, number.Value);
        Assert.AreEqual((@string)"b", ((ж<@string>)number).Value);
        Assert.AreEqual((@string)"c", ((ж<array<@string>>)number).Value[1]);
        Assert.AreEqual((@string)"c", ((ж<@string>)(uintptr)(number.Value + 16)).Value, "a number stepped by one string");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void NilAndAHeaderWithNoBackingKeepTheirIdentity()
    {
        ж<array<nint>> nil = go.ж<array<nint>>.NilBox;
        ж<array<nint>> bare = Ꮡ(default(array<nint>));

        Assert.IsTrue(nil == default(NilType));
        TwoPointers(nil, Window(Five()));
        TwoPointers(bare, Ꮡ(default(array<nint>)));
        OnePointer(bare, bare);
    }

    // Known issue "An array inside a struct or an array, and its own first element, are unequal as `unsafe.Pointer`": the
    // field is a place in its struct, which its first field must equal, and the element a place in the array's backing. A
    // cure turns the last two assertions red and retires the entry.
    [TestMethod]
    public void KnownIssueAnArrayFieldAndItsFirstElementAreUnequalAsUnsafePointersPinned()
    {
        ref holder x = ref heap(new holder { arr = new array<nint>(4) }, out ж<holder> Ꮡx);
        ж<array<nint>> field = Ꮡx.of((ref holder v) => ref v.arr);
        slice<array<nint>> rows = new[] { new array<nint>(4), new array<nint>(4) };

        Assert.IsTrue(field == Window(x.arr[..]), "typed, they are one pointer");
        Assert.IsFalse(@unsafe.Pointer.FromPinnedBox(field) == @unsafe.Pointer.FromPinnedBox(field.at<nint>(0)), "Go: true");
        Assert.IsFalse(@unsafe.Pointer.FromPinnedBox(Ꮡ(rows, 1)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(rows[1], 0)), "Go: true");
    }

    [TestMethod]
    public void APointerToAnythingElseKeepsItsOwnIdentity()
    {
        slice<nint> s = Five();

        TwoPointers(Ꮡ(s), Ꮡ(s));
        TwoPointers(Ꮡ((nint)1), Ꮡ((nint)1));
    }
}
