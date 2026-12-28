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
}
