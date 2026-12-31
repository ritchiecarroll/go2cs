// UntypedIntUnsignedArithmeticTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Linq;
using System.Numerics;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// A Go untyped integer constant is an exact mathematical integer. golib's UntypedInt holds one above MaxInt64 as its
// uint64 bit pattern with an unsigned flag, and its comparisons already read that value; its arithmetic operators read
// the signed int64 payload instead, so `m >> 62` with m = 0xc6a4a7935bd1e995 was -1 where Go has 3, `m % 1000` -123
// where Go has 493, `m - 1 > 0` false, and a sum or product past MaxInt64 wrapped negative. Each operator must compute
// the mathematical value and keep it: signed where it fits int64, unsigned where it fits only uint64. Values are
// compared as text, which reads the representation the way Go prints the constant.
[TestClass]
public class UntypedIntUnsignedArithmeticTests
{
    private static readonly UntypedInt M = 0xc6a4a7935bd1e995UL; // 14313749767032793493

    private static readonly UntypedInt Two63 = 9223372036854775808UL;

    private static string Text(UntypedInt value) => value.ToString();

    [TestMethod]
    public void RightShiftOfAnUnsignedConstantIsLogical()
    {
        Assert.AreEqual("3", Text(M >> 62));
        Assert.AreEqual("12", Text(M >> 60));
        Assert.AreEqual("1", Text(Two63 >> 63));
        Assert.IsTrue(M >> 60 == 12);
    }

    [TestMethod]
    public void DivisionAndRemainderOfAnUnsignedConstantAreUnsigned()
    {
        Assert.AreEqual("3", Text(M / (UntypedInt)4611686018427387904L));
        Assert.AreEqual("493", Text(M % 1000));
        Assert.AreEqual("1", Text(M % 2));
        Assert.AreEqual("4771249922344264497", Text(M / 3));
        Assert.IsTrue(M % 2 == 1);
    }

    [TestMethod]
    public void SubtractionKeepsAValuePastMaxInt64()
    {
        Assert.AreEqual("14313749767032793492", Text(M - 1));
        Assert.IsTrue(M - 1 > 0);
        Assert.AreEqual("9223372036854775807", Text(Two63 - 1));
    }

    [TestMethod]
    public void NegationOf2To63IsMinInt64AndBack()
    {
        Assert.AreEqual("-9223372036854775808", Text(-Two63));
        Assert.AreEqual("9223372036854775808", Text(-(-Two63)));
    }

    [TestMethod]
    public void SumAndProductPastMaxInt64AreUnsigned()
    {
        Assert.AreEqual("9223372036854775808", Text((UntypedInt)9223372036854775807L + 1));
        Assert.AreEqual("9223372037000250000", Text((UntypedInt)3037000500L * 3037000500L));
        Assert.AreEqual("14313749767032793494", Text(M + 1));
    }

    // A constant shift the converter leaves to run (`half<<1 > half`) is exact; a shift by a variable count never reaches
    // the wrapper, since the converter casts its operand to the shift's type. A count of 64 or more leaves 0.
    [TestMethod]
    public void LeftShiftPastMaxInt64IsUnsignedAndACountOf64IsZero()
    {
        Assert.AreEqual("9223372036854775808", Text((UntypedInt)1 << 63));
        Assert.AreEqual("18446744073709551614", Text((UntypedInt)9223372036854775807L << 1));
        Assert.IsTrue(((UntypedInt)4611686018427387904L << 1) > 4611686018427387904L);
        Assert.AreEqual("0", Text((UntypedInt)1024 << 64));
        Assert.AreEqual("0", Text((UntypedInt)1 << 200));
    }

    [TestMethod]
    public void RightShiftByACountOf64OrMoreLeavesTheSign()
    {
        Assert.AreEqual("0", Text(M >> 64));
        Assert.AreEqual("0", Text((UntypedInt)1024 >> 200));
        Assert.AreEqual("-1", Text((UntypedInt)(-1024) >> 64));
        Assert.AreEqual("-1", Text((UntypedInt)(-1024) >> 200));
    }

    // &, |, ^ and the complement ~ over the value: without their own operators C# bound the int operator through the
    // implicit UntypedInt -> int conversion, which keeps 32 bits.
    [TestMethod]
    public void BitwiseOperatorsOfAnUnsignedConstantKeepAll64Bits()
    {
        Assert.AreEqual("14313749767032793495", Text(M | 2));
        Assert.IsTrue((M | 2) > Two63);
        Assert.AreEqual("149", Text(M & 0xff));
        Assert.AreEqual("14267403619509731328", Text(M & (UntypedInt)0xff00000000000000UL));
        Assert.AreEqual("14313749767032793492", Text(M ^ 1));
        Assert.AreEqual("0", Text(M ^ M));
        Assert.AreEqual("14313749767032793344", Text(M & ~(UntypedInt)0xff));
    }

    [TestMethod]
    public void SignedBitwiseOperatorsAreTwosComplement()
    {
        Assert.AreEqual("-1", Text(~(UntypedInt)0));
        Assert.AreEqual("-6", Text(~(UntypedInt)5));
        Assert.AreEqual("0", Text((UntypedInt)(-8) & 7));
        Assert.AreEqual("-5", Text((UntypedInt)(-8) | 3));
        Assert.AreEqual("5", Text((UntypedInt)6 ^ 3));
    }

    // Unary plus keeps the value: without its own operator C# bound int's through the implicit 32-bit conversion.
    [TestMethod]
    public void UnaryPlusKeepsAValuePastInt32()
    {
        UntypedInt bigc = 1099511627776L; // 1 << 40

        Assert.AreEqual("1099511627776", Text(+bigc));
        Assert.AreEqual("14313749767032793493", Text(+M));
    }

    // `huge + c`, a constant past 64 bits (a BigInteger) beside one that fits: the small one converts by value.
    [TestMethod]
    public void AConstantBesideABigOneConvertsByValue()
    {
        BigInteger huge = BigInteger.One << 100;

        Assert.AreEqual(huge - 1, huge + (UntypedInt)(-1));
        Assert.AreEqual(huge + ulong.MaxValue, (UntypedInt)ulong.MaxValue + huge);
        Assert.IsTrue((UntypedInt)5 < huge);
        Assert.IsTrue(huge != (UntypedInt)5);
    }

    // Controls: signed arithmetic inside int64 reads as it did.
    [TestMethod]
    public void SignedArithmeticIsUnchanged()
    {
        Assert.AreEqual("-3", Text((UntypedInt)(-7) / 2));
        Assert.AreEqual("-1", Text((UntypedInt)(-7) % 2));
        Assert.AreEqual("-4", Text((UntypedInt)(-8) >> 1));
        Assert.AreEqual("-15", Text((UntypedInt)(-5) * 3));
        Assert.AreEqual("40", Text((UntypedInt)5 << 3));
        Assert.AreEqual("-9223372036854775808", Text((UntypedInt)(-9223372036854775807L) - 1));
    }

    // Every operator has a direct way for operands and results that int64 holds and another for the rest, so the values
    // stand on both sides of each border. The expected numbers come from BigInteger.
    [TestMethod]
    public void EveryOperatorAgreesWithBigIntegerOnBothSidesOfEachBorder()
    {
        long[] signed = [0, 1, -1, 2, -2, 3, 7, 10, 63, 64, -64, int.MaxValue, int.MinValue, int.MaxValue + 1L, int.MinValue - 1L, 1L << 40, 3037000500, -3037000500, long.MaxValue, long.MaxValue - 1, long.MinValue, long.MinValue + 1];
        ulong[] unsigned = [0, 1, 2, 64, long.MaxValue, 1UL << 63, 0xc6a4a7935bd1e995, ulong.MaxValue - 1, ulong.MaxValue];
        (UntypedInt value, BigInteger number)[] all = [.. signed.Select(v => (new UntypedInt(v), new BigInteger(v))), .. unsigned.Select(v => (new UntypedInt(v), new BigInteger(v)))];

        foreach ((UntypedInt a, BigInteger x) in all)
        {
            Check(-a, -x, $"-({x})");
            Check(~a, -x - 1, $"~({x})");

            foreach (int count in (int[])[0, 1, 2, 31, 32, 33, 62, 63, 64, 100, 127, 128, 200])
            {
                Check(a << count, count >= 64 ? 0 : x << count, $"{x} << {count}");
                Check(a >> count, x >> count, $"{x} >> {count}");
            }

            foreach ((UntypedInt b, BigInteger y) in all)
            {
                Check(a + b, x + y, $"{x} + {y}");
                Check(a - b, x - y, $"{x} - {y}");
                Check(a & b, x & y, $"{x} & {y}");
                Check(a | b, x | y, $"{x} | {y}");
                Check(a ^ b, x ^ y, $"{x} ^ {y}");

                // Int128 holds a product up to 127 bits; past it only the low 64 are kept, as they are here
                Check(a * b, x * y, $"{x} * {y}");

                if (y.IsZero)
                    continue;

                Check(a / b, BigInteger.Divide(x, y), $"{x} / {y}");
                Check(a % b, BigInteger.Remainder(x, y), $"{x} % {y}");
            }
        }

        static void Check(UntypedInt actual, BigInteger expected, string text)
        {
            if (expected < long.MinValue || expected > ulong.MaxValue)
                expected = (long)(ulong)(expected & ulong.MaxValue);

            Assert.AreEqual(expected.ToString(), actual.ToString(), text);
        }
    }
}
