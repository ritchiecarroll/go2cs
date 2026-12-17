// PointerWordViewTests.cs - Gbtc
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
/// Two unsafe views of a pointer's own storage (COORD 165611Z, the reviewer's RD9 and RD6 probes).
/// <para>
/// The WORD VIEW: <c>w := (*uintptr)(unsafe.Pointer(&amp;p))</c>, then <c>q := (**int)(unsafe.Pointer(w))</c>, is <c>&amp;p</c>
/// again in Go. A pointer slot holds a reference here and has no address, so <c>w</c> is a box over the slot's ORDER TOKEN,
/// and its reinterpret resolves the token to the box it names. A native box over the token read a nil reference instead.
/// </para>
/// <para>
/// The SLICE VIEW: <c>unsafe.Slice((**int)(unsafe.Pointer(&amp;s[0])), n)</c> over a <c>[]PT</c> with <c>type PT *int</c>. A
/// span over reference-bearing elements cannot be made, and the CLR's refusal is an ArgumentException that no recover
/// reaches, which ended the program. It is refused by name. Go aliases the elements; that stays open.
/// </para>
/// </summary>
[TestClass]
public class PointerWordViewTests
{
    // Stand-in for go2cs-gen's defined pointer type `type PT *int`: a struct whose one field is the box.
    private struct PT
    {
        internal ж<nint> m_value;
    }

    [TestMethod]
    public void APointerSlotReadAsAWordAndBackIsTheSlot()
    {
        nint n = 7, m = 8;
        ж<nint> bn = Ꮡ(n), bm = Ꮡ(m);
        ж<ж<nint>> ip = Ꮡ(bn);

        ж<uintptr> w = ip.Reinterpret<ж<nint>, uintptr>();
        ж<ж<nint>> q = w.Reinterpret<uintptr, ж<nint>>();

        Assert.AreEqual((nint)7, q.Value.Value);
        q.Value = bm;
        Assert.AreSame(bm, ip.Value, "the write through the word view reaches the slot");
    }

    [TestMethod]
    public void AnUnsafeSliceOverReferenceElementsOfAnotherTypeIsRefusedByName()
    {
        nint n = 7, m = 8;
        slice<PT> s = slice<PT>([new PT { m_value = Ꮡ(n) }, new PT { m_value = Ꮡ(m) }]);
        ж<ж<nint>> first = Ꮡ(s, 0).Reinterpret<PT, ж<nint>>();

        try
        {
            _ = @unsafe.Slice(first, 2);
            Assert.Fail("no panic");
        }
        catch (PanicException panic)
        {
            StringAssert.Contains(panic.Message, "elements that hold references cannot be viewed through another element type");
        }
    }
}
