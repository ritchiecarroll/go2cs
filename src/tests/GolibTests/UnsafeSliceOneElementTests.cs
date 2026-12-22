// UnsafeSliceOneElementTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>unsafe.Slice</c> over ONE element that no slice or array holds: a variable, <c>unsafe.Slice(&amp;k, 1)</c>, or a field,
/// <c>unsafe.Slice(&amp;st.b, 1)</c> (COORD 063714Z, SF1 and NOTE 4).
/// <para>
/// Go's slice aliases the element: a write through <c>s[0]</c> reaches it, a write to it is read through <c>s[0]</c>, and
/// <c>&amp;s[0]</c> and <c>unsafe.SliceData(s)</c> are its pointer. A field's slice was a snapshot, and a variable's slice
/// element was a pointer of its own, unequal to <c>&amp;k</c>. A field of a struct that holds references is held still by a pin
/// that takes such an object (FieldHoldTests). A Go array element is refused by name: a go2cs array cannot share it (NIT 2).
/// </para>
/// </summary>
[TestClass]
public class UnsafeSliceOneElementTests
{
    private struct pair
    {
        internal nint a;
        internal nint b;
    }

    private struct holds
    {
        internal ж<nint> p;
        internal nint k;
    }

    [TestMethod]
    public void ASliceOfOneFieldIsTheField()
    {
        ref pair st = ref heap(new pair { a = 1, b = 2 }, out ж<pair> Ꮡst);
        ж<nint> pb = Ꮡst.of((ref pair p) => ref p.b);

        slice<nint> s = @unsafe.Slice(pb, 1);

        s[0] = 9;
        Assert.AreEqual((nint)9, st.b, "a write through s[0] reaches st.b");
        Assert.AreEqual((nint)1, st.a, "and no other field");
        st.b = 4;
        Assert.AreEqual((nint)4, s[0], "a write to st.b is read through s[0]");
        Assert.IsTrue(Ꮡ(s, 0) == pb, "&s[0] == &st.b");
        Assert.IsTrue(@unsafe.SliceData(s) == pb, "unsafe.SliceData(s) == &st.b");
    }

    [TestMethod]
    public void ASliceOfOneVariableIsTheVariable()
    {
        ref nint k = ref heap((nint)1, out ж<nint> Ꮡk);

        slice<nint> s = @unsafe.Slice(Ꮡk, 1);

        s[0] = 9;
        Assert.AreEqual((nint)9, k, "a write through s[0] reaches k");
        k = 11;
        Assert.AreEqual((nint)11, s[0], "a write to k is read through s[0]");
        Assert.IsTrue(Ꮡ(s, 0) == Ꮡk, "&s[0] == &k");
        Assert.IsTrue(@unsafe.SliceData(s) == Ꮡk, "unsafe.SliceData(s) == &k");
        Assert.AreEqual((uintptr)Ꮡk, (uintptr)Ꮡ(s, 0), "one address");
    }

    [TestMethod]
    public void ASliceOfOneFieldOfAStructThatHoldsReferencesIsTheField()
    {
        nint n = 7;
        ref holds h = ref heap(new holds { p = Ꮡ(n), k = 1 }, out ж<holds> Ꮡh);
        ж<nint> pk = Ꮡh.of((ref holds x) => ref x.k);

        slice<nint> s = @unsafe.Slice(pk, 1);

        s[0] = 9;
        Assert.AreEqual((nint)9, h.k, "a write through s[0] reaches h.k");
        h.k = 4;
        Assert.AreEqual((nint)4, s[0], "a write to h.k is read through s[0]");
        Assert.AreEqual((nint)7, h.p.Value, "and the pointer beside it is as it was");
        Assert.IsTrue(Ꮡ(s, 0) == pk, "&s[0] == &h.k");
        Assert.IsTrue(@unsafe.SliceData(s) == pk, "unsafe.SliceData(s) == &h.k");
    }

    [TestMethod]
    public void AnArrayVariableIsRefusedNamingArrays()
    {
        ж<array<nint>> pa = Ꮡ(new array<nint>(2));

        try
        {
            _ = @unsafe.Slice(pa, 1);
            Assert.Fail("no panic");
        }
        catch (PanicException panic)
        {
            StringAssert.Contains(panic.Message, "unsafe.Slice of [?]int: elements that are arrays are viewed only in a Go slice or array");
        }
    }
}
