// NumericWrapperConversionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Numerics;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// golib's type-parameter conversions reach a NAMED numeric type through IGoNumericWrapper<T>, the members go2cs-gen
// gives every [GoType("num:…")] wrapper, and not through reflection. GenTests' NumericWrapperConversionTests runs the
// generated members; these rows hold golib's half: the dispatch, the refusal, and the trim contract.
[TestClass]
public class NumericWrapperConversionTests
{
    // Written as go2cs-gen writes a wrapper over uint8 (`type small uint8`).
    private readonly struct Small : IGoNumericWrapper<Small>
    {
        public readonly byte Value;

        public Small(byte value) => Value = value;

        Small IGoNumericWrapper<Small>.FromUInt64(ulong value) => new(builtin.ConvertToType<byte>(value));

        Small IGoNumericWrapper<Small>.FromInt64(long value) => new(builtin.ConvertToType<byte>(value));

        Small IGoNumericWrapper<Small>.FromFloat64(double value) => new(builtin.ConvertToType<byte>(value));

        ulong IGoNumericWrapper<Small>.ToUInt64(Small value) => builtin.ConvertToUInt64(value.Value);

        double IGoNumericWrapper<Small>.ToFloat64(Small value) => builtin.ConvertToFloat64(value.Value);

        float IGoNumericWrapper<Small>.ToFloat32(Small value) => builtin.ConvertToFloat32(value.Value);
    }

    // A struct with the Value-and-constructor shape the reflective probe used to read, and no interface.
    private readonly struct Bare
    {
        public readonly int Value;

        public Bare(int value) => Value = value;
    }

    [TestMethod]
    public void EachConversionReachesTheWrapper()
    {
        // Go truncates: small(300) is 44, and small(int64(-1)) is 255.
        Assert.AreEqual((byte)44, builtin.ConvertToType<Small>(300UL).Value);
        Assert.AreEqual((byte)255, builtin.ConvertToType<Small>(-1L).Value);
        Assert.AreEqual((byte)200, builtin.ConvertToType<Small>(200.7).Value);
        Assert.AreEqual(200UL, builtin.ConvertToUInt64(new Small(200)));
        Assert.AreEqual(7.0, builtin.ConvertToFloat64(new Small(7)));
        Assert.AreEqual(9f, builtin.ConvertToFloat32(new Small(9)));
    }

    // A float kind converts an integer by the SOURCE's signedness, as Go's float64(x) does: float64(uint64(1<<64-1))
    // is 1.8446744073709552e+19 and float64(int64(-2)) is -2. Before the signed overload kept its sign, both forwarded
    // through one ulong, so the second could only read as 1.8446744073709552e+19 too. uint64(f) of a float is gc's
    // float-to-integer conversion, the ConvertToType(double) overload's.
    [TestMethod]
    public void AFloatKindConvertsAnIntegerByItsSignedness()
    {
        Assert.AreEqual(18446744073709551615.0, builtin.ConvertToType<double>(ulong.MaxValue));
        Assert.AreEqual(-2.0, builtin.ConvertToType<double>(-2L));
        Assert.AreEqual(1.8446744E+19f, builtin.ConvertToType<float>(ulong.MaxValue));
        Assert.AreEqual(-2f, builtin.ConvertToType<float>(-2L));

        // uint64 to a float rounds ONCE, as Go's does. ulong.MaxValue reads 2^64 under either rounding; these do not.
        // 2^63+2^39+1 rounds to float as 2^63+2^40, where rounding through double first gives 2^63 (a tie, to even);
        // 2^63+2^10+1 rounds to double as 2^63+2^11.
        Assert.AreEqual(9223373136366403584UL, (ulong)builtin.ConvertToType<float>(9223372586610589697UL));
        Assert.AreEqual(9223372036854777856UL, (ulong)builtin.ConvertToType<double>(9223372036854776833UL));
        Assert.AreEqual(2UL, builtin.ConvertToUInt64(2.9));
        Assert.AreEqual(builtin.ConvertToType<ulong>(1e300), builtin.ConvertToUInt64(1e300));
        Assert.AreEqual(7UL, builtin.ConvertToUInt64(7.5f));

        // The named byte takes the same split: small(int64(-1)) wraps to 255, small(uint64(1<<64-1)) to 255.
        Assert.AreEqual((byte)255, builtin.ConvertToType<Small>(ulong.MaxValue).Value);
    }

    // Written as go2cs-gen writes a wrapper over complex64 (`type wave complex64`).
    private readonly struct Wave : IGoComplexWrapper<Wave>
    {
        public readonly complex64 Value;

        public Wave(complex64 value) => Value = value;

        Wave IGoComplexWrapper<Wave>.FromComplex(Complex value, complex64 complex64Value) => new(complex64Value);
    }

    // An untyped constant that meets a type parameter admitting a complex type: complex128 and complex64 themselves, and
    // a defined kind through IGoComplexWrapper. A real constant has a zero imaginary part; of the two-value forms'
    // values, a complex128 takes the first and a complex64 the second, which is the exact constant rounded once.
    [TestMethod]
    public void AComplexKindTakesARealOrComplexConstant()
    {
        Assert.AreEqual(new Complex(1, 0), builtin.ConvertToType<Complex>(1L));
        Assert.AreEqual(new Complex(18446744073709551615.0, 0), builtin.ConvertToType<Complex>(ulong.MaxValue));
        Assert.AreEqual(new Complex(0.1, 0), builtin.ConvertToType<Complex>(0.1));
        Assert.AreEqual(new Complex(1, -2), builtin.ConvertToType<Complex>(new Complex(1, -2)));
        Assert.AreEqual(new complex64(-1F, 0F), builtin.ConvertToType<complex64>(-1L));
        Assert.AreEqual(9223373136366403584F, builtin.ConvertToType<complex64>(9223372586610589697UL).Real);
        Assert.AreEqual(new complex64(0.1F, 0F), builtin.ConvertToType<complex64>(0.1));
        Assert.AreEqual(new complex64(0.1F, 0.2F), builtin.ConvertToType<complex64>(new Complex(0.1, 0.2)));
        Assert.AreEqual(new complex64(1F, 0F), builtin.ConvertToType<Wave>(1L).Value);
        Assert.AreEqual(new complex64(0F, 2F), builtin.ConvertToType<Wave>(new Complex(0, 2)).Value);

        Assert.AreEqual(new Complex(1, 0), builtin.ConvertToType<Complex>(1.0, 2F));
        Assert.AreEqual(new Complex(1, 0), builtin.ConvertToType<Complex>(1L, 2F));
        Assert.AreEqual(new Complex(1, 0), builtin.ConvertToType<Complex>(1UL, 2F));
        Assert.AreEqual(new Complex(1, 1), builtin.ConvertToType<Complex>(new Complex(1, 1), new complex64(2F, 2F)));
        Assert.AreEqual(new complex64(2F, 0F), builtin.ConvertToType<complex64>(1.0, 2F));
        Assert.AreEqual(new complex64(2F, 0F), builtin.ConvertToType<complex64>(1L, 2F));
        Assert.AreEqual(new complex64(2F, 0F), builtin.ConvertToType<Wave>(1UL, 2F).Value);
        Assert.AreEqual(new complex64(2F, 2F), builtin.ConvertToType<Wave>(new Complex(1, 1), new complex64(2F, 2F)).Value);

        // Go's checker lets no complex constant meet a real kind, so this overload has nothing to answer there.
        NotSupportedException refused = Assert.ThrowsException<NotSupportedException>(() => builtin.ConvertToType<double>(new Complex(1, 2)));
        Assert.AreEqual($"ConvertToType: no complex wrapper surface on {typeof(double)}", refused.Message);
    }

    [TestMethod]
    public void ATypeThatIsNotAWrapperIsRefusedByName()
    {
        NotSupportedException from = Assert.ThrowsException<NotSupportedException>(() => builtin.ConvertToType<Bare>(1UL));
        Assert.AreEqual($"ConvertToType: no numeric wrapper surface on {typeof(Bare)}", from.Message);

        NotSupportedException to = Assert.ThrowsException<NotSupportedException>(() => builtin.ConvertToUInt64(new Bare(1)));
        Assert.AreEqual($"ConvertToUInt64: no numeric wrapper surface on {typeof(Bare)}", to.Message);

        Assert.AreEqual($"ConvertToFloat64: no numeric wrapper surface on {typeof(Bare)}",
            Assert.ThrowsException<NotSupportedException>(() => builtin.ConvertToFloat64(new Bare(1))).Message);
        Assert.AreEqual($"ConvertToFloat32: no numeric wrapper surface on {typeof(Bare)}",
            Assert.ThrowsException<NotSupportedException>(() => builtin.ConvertToFloat32(new Bare(1))).Message);
    }

    // ConvertNumeric, U(x) between numeric type parameters, dispatches on the SOURCE kind: a float truncates toward
    // zero, a signed integer keeps its sign into a wrapper (-1 into a byte wrapper is 255, as Go wraps it), an
    // unsigned one wraps by width, and a named numeric source reports its own kind through its wrapper.
    [TestMethod]
    public void ConvertNumericFollowsTheSourceKind()
    {
        Assert.AreEqual((byte)200, builtin.ConvertNumeric<Small, double>(200.7).Value);
        Assert.AreEqual((byte)255, builtin.ConvertNumeric<Small, long>(-1L).Value);
        Assert.AreEqual((byte)44, builtin.ConvertNumeric<Small, ulong>(300UL).Value);
        Assert.AreEqual(-3L, builtin.ConvertNumeric<long, double>(-3.9));
        Assert.AreEqual(-1.0, builtin.ConvertNumeric<double, int>(-1));
        Assert.AreEqual(9.0, builtin.ConvertNumeric<double, Small>(new Small(9)));
    }

    // The trim contract: a converted generic function's type parameter flows into these methods, and the converter
    // writes no annotation on its own type parameters, so an annotation here is an IL2091 warning at every such call
    // site (37 of the 42 IL2091 across 10 behavioral projects at 4a56f17a3a) and a promise the trimmer then keeps for nothing.
    [TestMethod]
    public void NoConversionAsksTheTrimmerForMembers()
    {
        MethodInfo[] conversions = typeof(builtin).GetMethods(BindingFlags.Public | BindingFlags.Static)
            .Where(method => method.Name is "ConvertToType" or "ConvertToUInt64" or "ConvertToFloat64" or "ConvertToFloat32")
            .ToArray();

        Assert.AreEqual(11, conversions.Length, "the conversion set changed: " + string.Join(", ", conversions.Select(method => method.ToString())));

        string[] annotated = conversions
            .Where(method => method.GetGenericArguments().Any(parameter => parameter.IsDefined(typeof(DynamicallyAccessedMembersAttribute))))
            .Select(method => method.ToString()!)
            .ToArray();

        Assert.AreEqual(0, annotated.Length, "annotated type parameters: " + string.Join(", ", annotated));
    }
}
