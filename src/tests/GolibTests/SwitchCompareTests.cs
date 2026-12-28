// SwitchCompareTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// What a switch asks at every case: the operand of a type switch (<c>builtin.type</c>), and the compares of an untyped constant and
/// of a string. Each asks the cheap thing first, and has to give the answer that the whole question gives.
/// </summary>
[TestClass]
public class SwitchCompareTests
{
    [TestMethod]
    public void AnIntAndAStringAreTheirOwnOperand()
    {
        foreach (object value in new object[] { (nint)7, nint.MinValue, (@string)"text", (@string)"" })
            Assert.AreSame(value, value.type());

        // What is not one of the two exactly goes the long way, and a C# string comes out as Go's.
        Assert.AreEqual((@string)"text", "text".type());
        Assert.IsInstanceOfType("text".type(), typeof(@string));
        Assert.IsInstanceOfType(7.type(), typeof(int));
    }

    [TestMethod]
    public void UntypedConstantsCompareAsTheIntegersTheyAre()
    {
        UntypedInt[] values =
        [
            0, 1, -1, long.MinValue, long.MaxValue, 0ul, 1ul, (ulong)long.MaxValue, 1ul << 63, ulong.MaxValue
        ];

        Int128[] integers = [0, 1, -1, long.MinValue, long.MaxValue, 0, 1, long.MaxValue, (Int128)1 << 63, ulong.MaxValue];

        for (int i = 0; i < values.Length; i++)
        {
            for (int j = 0; j < values.Length; j++)
            {
                bool equal = integers[i] == integers[j];

                Assert.AreEqual(equal, values[i] == values[j], $"{integers[i]} == {integers[j]}");
                Assert.AreEqual(!equal, values[i] != values[j], $"{integers[i]} != {integers[j]}");
                Assert.AreEqual(equal, values[i].Equals(values[j]), $"{integers[i]}.Equals({integers[j]})");
            }
        }
    }

    [TestMethod]
    public void StringsCompareByLengthAndBytes()
    {
        @string text = "abcabc"u8;
        @string empty = default;

        Assert.IsTrue(text[..3] == text[3..], "two windows of one array");
        Assert.IsFalse(text[..3] == text[..2]);
        Assert.IsFalse(text[..3] == text[1..4]);
        Assert.IsTrue(empty == ""u8 && empty == text[2..2] && text[6..] == empty, "an empty string has no array, or one");
        Assert.IsFalse(empty == text);
        Assert.IsTrue(text.Equals((object)(@string)"abcabc"u8));
    }

    private interface ISpoken
    {
        string Text();
    }

    private sealed class Spoken(@string value) : ISpoken, IValueAdapter
    {
        public object? Value => value;

        public string Text() => value.ToString();
    }

    [TestMethod]
    public void AnInterfaceMeetsTheBytesOfALiteralAsItMeetsTheString()
    {
        byte[][] literals = ["get"u8.ToArray(), [], "gets"u8.ToArray(), "é"u8.ToArray()];

        object?[] values =
        [
            null, (@string)"get", (@string)"", default(@string), (@string)"é", ((@string)"xget")[1..], "get", (nint)3, true, 'g', 2.5D,
            new Spoken("get"), new Spoken("gets"), new slice<byte>("get"u8.ToArray()), Ꮡ((@string)"get"), new object()
        ];

        foreach (byte[] literal in literals)
        {
            foreach (object? value in values)
                Assert.AreEqual(AreEqual(value, (object)new @string(literal)), AreEqual(value, literal.AsSpan()), $"{value ?? "null"} == {literal.Length} bytes");
        }

        Assert.IsTrue(AreEqual(new Spoken("get"), "get"u8));
        Assert.IsTrue(AreEqual((@string)"get", "get"u8));
        Assert.IsFalse(AreEqual(null, ""u8));

        // `case nil:` is written with a default, which is the nil interface and no empty text; bytes held in a value stay one.
        Assert.IsTrue(AreEqual(null, default));
        Assert.IsFalse(AreEqual((object)(@string)"", default));
        Assert.IsFalse(AreEqual((object)(@string)"get", "get"u8.ToArray()));
    }

    [TestMethod]
    public void AStringLabelAllocatesNothing()
    {
        object value = (@string)"a text of some length";
        object other = (nint)3;
        bool any = false;

        for (int i = 0; i < 200; i++)
            any |= AreEqual(value, "another text of some length"u8) || AreEqual(other, "another text of some length"u8);

        long before = GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 1000; i++)
            any |= AreEqual(value, "another text of some length"u8) || AreEqual(other, "another text of some length"u8);

        Assert.AreEqual(0L, GC.GetAllocatedBytesForCurrentThread() - before);
        Assert.IsFalse(any);
    }
}
