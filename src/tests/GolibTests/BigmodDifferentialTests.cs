using System;
using System.Collections.Generic;
using System.Numerics;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.crypto.@internal.fips140;
using bigmod = go.crypto.@internal.fips140.bigmod_package;

namespace GolibTests;

[TestClass]
public class BigmodDifferentialTests
{
    // crypto/internal/fips140/bigmod's Nat.montgomeryMul is hand-owned (manualConversionFuncs, bigmod/nat_impl.cs): one
    // body over spans in place of Go's four cases, which are assembly rows for the sizes of RSA. It is checked here against
    // an oracle with no dependency on this repository, System.Numerics.BigInteger.
    //
    // The function is internal; Mul reaches it. For an odd modulus x.Mul(y, m) multiplies twice (into the Montgomery domain
    // and out of it with y), and the result is x * y mod m, fully reduced. Exp reaches it with the output as both operands,
    // which is the aliased form a receiver must survive.
    //
    // The sizes are the ones where something changes: 16, 24 and 32 limbs have cases of their own in Go, 32 limbs is the
    // bound of the stack buffer, and their neighbours have neither. The moduli are the edges of a size: all ones, where the
    // sum before the last subtraction overflows the limbs, the smallest number of that size, and random ones.

    private static readonly int[] s_limbs = [1, 2, 3, 4, 5, 8, 15, 16, 17, 23, 24, 25, 31, 32, 33, 48, 64];

    private static slice<byte> encode(BigInteger v, int size)
    {
        byte[] be = new byte[size];
        byte[] bytes = v.ToByteArray(isUnsigned: true, isBigEndian: true);
        bytes.CopyTo(be, size - bytes.Length);

        return new slice<byte>(be);
    }

    private static BigInteger decode(slice<byte> b) => new(b.ToSpan(), isUnsigned: true, isBigEndian: true);

    private static BigInteger random(Random rng, int bytes)
    {
        byte[] buffer = new byte[bytes];
        rng.NextBytes(buffer);

        return new BigInteger(buffer, isUnsigned: true);
    }

    private static IEnumerable<BigInteger> moduli(Random rng, int limbs)
    {
        BigInteger size = BigInteger.One << (64 * limbs);

        yield return size - 1;
        yield return (size >> 1) + 1;
        yield return size - (BigInteger.One << 32) + 1;
        yield return random(rng, 8 * limbs) | (size >> 1) | 1;
        yield return random(rng, 8 * limbs) | (size >> 1) | 1;
    }

    private static ж<bigmod.Modulus> modulus(BigInteger m, int size)
    {
        var (result, err) = bigmod.NewModulus(encode(m, size));
        Assert.IsNull(err, $"NewModulus refused {m:X}");

        return result;
    }

    private static ж<bigmod.Nat> nat(BigInteger v, ж<bigmod.Modulus> m, int size)
    {
        var (result, err) = bigmod.NewNat().SetBytes(encode(v, size), m);
        Assert.IsNull(err, $"SetBytes refused {v:X}");

        return result;
    }

    [TestMethod]
    public void MulMatchesBigInteger()
    {
        Random rng = new(2048);
        int products = 0;

        foreach (int limbs in s_limbs)
        {
            int size = 8 * limbs;

            foreach (BigInteger m in moduli(rng, limbs))
            {
                ж<bigmod.Modulus> mod = modulus(m, size);
                BigInteger lowOnes = (BigInteger.One << (64 * limbs - 1)) - 1;
                BigInteger[] values = [0, 1, 2, m - 1, m - 2, lowOnes % m, ulong.MaxValue % m, random(rng, size) % m, random(rng, size) % m];

                foreach (BigInteger x in values)
                {
                    foreach (BigInteger y in values)
                    {
                        BigInteger product = decode(nat(x, mod, size).Mul(nat(y, mod, size), mod).Bytes(mod));
                        Assert.AreEqual(x * y % m, product, $"{limbs} limbs: {x:X} * {y:X} mod {m:X}");
                        products++;
                    }
                }

                ж<bigmod.Nat> own = nat(values[^1], mod, size);
                Assert.AreEqual(values[^1] * values[^1] % m, decode(own.Mul(own, mod).Bytes(mod)), $"{limbs} limbs: a Nat times itself");
            }
        }

        Assert.AreEqual(s_limbs.Length * 5 * 81, products, "VACUOUS: the sizes and edges did not enumerate");
    }

    [TestMethod]
    public void RandomProductsMatchBigInteger()
    {
        Random rng = new(4096);

        foreach (int limbs in s_limbs)
        {
            int size = 8 * limbs;

            for (int n = 0; n < 40; n++)
            {
                BigInteger m = random(rng, size) | (BigInteger.One << (64 * limbs - 1)) | 1;
                ж<bigmod.Modulus> mod = modulus(m, size);

                for (int k = 0; k < 10; k++)
                {
                    BigInteger x = random(rng, size) % m, y = random(rng, size) % m;
                    Assert.AreEqual(x * y % m, decode(nat(x, mod, size).Mul(nat(y, mod, size), mod).Bytes(mod)), $"{limbs} limbs, modulus {n}, pair {k}");
                }
            }
        }
    }

    [TestMethod]
    public void ExpMatchesBigInteger()
    {
        Random rng = new(1024);

        foreach (int limbs in s_limbs)
        {
            int size = 8 * limbs;

            foreach (BigInteger m in moduli(rng, limbs))
            {
                ж<bigmod.Modulus> mod = modulus(m, size);
                BigInteger x = random(rng, size) % m, e = random(rng, 9);
                BigInteger power = decode(bigmod.NewNat().Exp(nat(x, mod, size), encode(e, 9), mod).Bytes(mod));
                Assert.AreEqual(BigInteger.ModPow(x, e, m), power, $"{limbs} limbs: {x:X} ^ {e:X} mod {m:X}");
            }
        }
    }
}
