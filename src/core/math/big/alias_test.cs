// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.math;

using cryptorand = crypto.rand_package;
using big = go.math.big_package;
using Δrand = go.math.rand_package;
using reflect = reflect_package;
using testing = testing_package;
using quick = go.testing.quick_package;
using go.math;
using go.testing;
using io = io_package;
using static go.math.big_internal_test_package;

partial class big_test_package {

internal static bool equal(ж<big.Int> z, ж<big.Int> x) {
    return z.Cmp(x) == 0;
}

partial struct bigInt {
    /*embed*/ public ж<go.math.big_package.Int> Int;
}

internal static ж<big.Int> generatePositiveInt(ж<Δrand.Rand> Ꮡrand, nint size) {
    ref var randΔ1 = ref Ꮡrand.DerefOrNull();

    var n = big.NewInt(1);
    n.Lsh(n, (nuint)randΔ1.Intn(size * 8));
    n.Rand(Ꮡrand, n);
    return n;
}

internal static reflect.Value Generate⁔(/*this*/ bigInt _, ж<Δrand.Rand> Ꮡrand, nint size) {
    ref var randΔ1 = ref Ꮡrand.DerefOrNull();

    var n = generatePositiveInt(Ꮡrand, size);
    if (randΔ1.Intn(4) == 0) {
        n.Neg(n);
    }
    return reflect.ValueOf(new bigInt(n));
}

partial struct notZeroInt {
    /*embed*/ public ж<go.math.big_package.Int> Int;
}

internal static reflect.Value Generate⁔(/*this*/ notZeroInt _, ж<Δrand.Rand> Ꮡrand, nint size) {
    ref var randΔ1 = ref Ꮡrand.DerefOrNull();

    var n = generatePositiveInt(Ꮡrand, size);
    if (randΔ1.Intn(4) == 0) {
        n.Neg(n);
    }
    if (n.Sign() == 0) {
        n.SetInt64(1);
    }
    return reflect.ValueOf(new notZeroInt(n));
}

partial struct positiveInt {
    /*embed*/ public ж<go.math.big_package.Int> Int;
}

internal static reflect.Value Generate⁔(/*this*/ positiveInt _, ж<Δrand.Rand> randΔ1, nint size) {
    var n = generatePositiveInt(randΔ1, size);
    return reflect.ValueOf(new positiveInt(n));
}

partial struct prime {
    /*embed*/ public ж<go.math.big_package.Int> Int;
}

internal static reflect.Value Generate⁔(/*this*/ prime _, ж<Δrand.Rand> Ꮡr, nint size) {
    ref var r = ref Ꮡr.DerefOrNull();

    var (n, err) = cryptorand.Prime(new big_test_package.rand_RandжReader(Ꮡr), r.Intn(size * 8 - 2) + 2);
    if (err != nil) {
        throw panic(err);
    }
    return reflect.ValueOf(new prime(n));
}

partial struct zeroOrOne {
    /*embed*/ internal nuint @uint;
}

internal static reflect.Value Generate⁔(/*this*/ zeroOrOne _, ж<Δrand.Rand> Ꮡrand, nint size) {
    ref var randΔ1 = ref Ꮡrand.DerefOrNull();

    return reflect.ValueOf(new zeroOrOne((nuint)randΔ1.Intn(2)));
}

partial struct smallUint {
    /*embed*/ internal nuint @uint;
}

internal static reflect.Value Generate⁔(/*this*/ smallUint _, ж<Δrand.Rand> Ꮡrand, nint size) {
    ref var randΔ1 = ref Ꮡrand.DerefOrNull();

    return reflect.ValueOf(new smallUint((nuint)randΔ1.Intn(1024)));
}

// checkAliasingOneArg checks if f returns a correct result when v and x alias.
//
// f is a function that takes x as an argument, doesn't modify it, sets v to the
// result, and returns v. It is the function signature of unbound methods like
//
//	func (v *big.Int) m(x *big.Int) *big.Int
//
// v and x are two random Int values. v is randomized even if it will be
// overwritten to test for improper buffer reuse.
internal static bool checkAliasingOneArg(ж<testing.T> t, Func<ж<big.Int>, ж<big.Int>, ж<big.Int>> f, ж<big.Int> v, ж<big.Int> x) {
    var (x1, v1) = (@new<big.Int>().Set(x), @new<big.Int>().Set(x));

    // Calculate a reference f(x) without aliasing.
    {
        var @out = f(v, x); if (@out != v) {
            return false;
        }
    }

    // Test aliasing the argument and the receiver.
    {
        var @out = f(v1, v1); if (@out != v1 || !equal(v1, v)) {
            t.Logf("f(v, x) != f(x, x)");
            return false;
        }
    }

    // Ensure the arguments was not modified.
    return equal(x, x1);
}

// checkAliasingTwoArgs checks if f returns a correct result when any
// combination of v, x and y alias.
//
// f is a function that takes x and y as arguments, doesn't modify them, sets v
// to the result, and returns v. It is the function signature of unbound methods
// like
//
//	func (v *big.Int) m(x, y *big.Int) *big.Int
//
// v, x and y are random Int values. v is randomized even if it will be
// overwritten to test for improper buffer reuse.
internal static bool checkAliasingTwoArgs(ж<testing.T> t, Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>> f, ж<big.Int> v, ж<big.Int> x, ж<big.Int> y) {
    var (x1, y1, v1) = (@new<big.Int>().Set(x), @new<big.Int>().Set(y), @new<big.Int>().Set(v));

    // Calculate a reference f(x, y) without aliasing.
    {
        var @out = f(v, x, y); if (@out == nil) {
            // Certain functions like ModInverse return nil for certain inputs.
            // Check that receiver and arguments were unchanged and move on.
            return equal(x, x1) && equal(y, y1) && equal(v, v1);
        } else if (@out != v) {
            return false;
        }
    }

    // Test aliasing the first argument and the receiver.
    v1.Set(x);
    {
        var @out = f(v1, v1, y); if (@out != v1 || !equal(v1, v)) {
            t.Logf("f(v, x, y) != f(x, x, y)");
            return false;
        }
    }
    // Test aliasing the second argument and the receiver.
    v1.Set(y);
    {
        var @out = f(v1, x, v1); if (@out != v1 || !equal(v1, v)) {
            t.Logf("f(v, x, y) != f(y, x, y)");
            return false;
        }
    }

    // Calculate a reference f(y, y) without aliasing.
    // We use y because it's the one that commonly has restrictions
    // like being prime or non-zero.
    v1.Set(v);
    var y2 = @new<big.Int>().Set(y);
    {
        var @out = f(v, y, y2); if (@out == nil) {
            return equal(y, y1) && equal(y2, y1) && equal(v, v1);
        } else if (@out != v) {
            return false;
        }
    }

    // Test aliasing the two arguments.
    {
        var @out = f(v1, y, y); if (@out != v1 || !equal(v1, v)) {
            t.Logf("f(v, y1, y2) != f(v, y, y)");
            return false;
        }
    }
    // Test aliasing the two arguments and the receiver.
    v1.Set(y);
    {
        var @out = f(v1, v1, v1); if (@out != v1 || !equal(v1, v)) {
            t.Logf("f(v, y1, y2) != f(y, y, y)");
            return false;
        }
    }

    // Ensure the arguments were not modified.
    return equal(x, x1) && equal(y, y1);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string issue72043aˢ => ref issue72043aˢᵇ;
private static readonly @string issue72043aˢᵇ = "Issue72043a"u8;
internal static ref readonly @string issue72043bˢ => ref issue72043bˢᵇ;
private static readonly @string issue72043bˢᵇ = "Issue72043b"u8;
internal static ref readonly @string issue72043cˢ => ref issue72043cˢᵇ;
private static readonly @string issue72043cˢᵇ = "Issue72043c"u8;

public static void TestAliasing(ж<testing.T> t) {





















    foreach (var (name, f) in new map<@string, any>{
        ["Abs"] = [GoFunc("TestAliasing.func1")] bool (bigInt v, bigInt x) => checkAliasingOneArg(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Abs)), v.Int, x.Int),
        ["Add"] = [GoFunc("TestAliasing.func2")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Add)), v.Int, x.Int, y.Int),
        ["And"] = [GoFunc("TestAliasing.func3")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.And)), v.Int, x.Int, y.Int),
        ["AndNot"] = [GoFunc("TestAliasing.func4")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.AndNot)), v.Int, x.Int, y.Int),
        ["Div"] = [GoFunc("TestAliasing.func5")] bool (bigInt v, bigInt x, notZeroInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Div)), v.Int, x.Int, y.Int),
        ["Exp-XY"] = [GoFunc("TestAliasing.func6")] bool (bigInt v, bigInt x, bigInt y, notZeroInt z) => {
            var zʗ1 = z;
            return checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func6.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1, ж<big.Int> yΔ1) => vΔ1.Exp(xΔ1, yΔ1, zʗ1.Int), v.Int, x.Int, y.Int);
        },
        ["Exp-XZ"] = [GoFunc("TestAliasing.func7")] bool (bigInt v, bigInt x, bigInt y, notZeroInt z) => {
            var yʗ1 = y;
            return checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func7.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1, ж<big.Int> zΔ1) => vΔ1.Exp(xΔ1, yʗ1.Int, zΔ1), v.Int, x.Int, z.Int);
        },
        ["Exp-YZ"] = [GoFunc("TestAliasing.func8")] bool (bigInt v, bigInt x, bigInt y, notZeroInt z) => {
            var xʗ1 = x;
            return checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func8.1")] (ж<big.Int> vΔ1, ж<big.Int> yΔ1, ж<big.Int> zΔ1) => vΔ1.Exp(xʗ1.Int, yΔ1, zΔ1), v.Int, y.Int, z.Int);
        },
        ["GCD"] = [GoFunc("TestAliasing.func9")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func9.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1, ж<big.Int> yΔ1) => vΔ1.GCD(nil, nil, xΔ1, yΔ1), v.Int, x.Int, y.Int),
        ["GCD-X"] = [GoFunc("TestAliasing.func10")] bool (bigInt v, bigInt x, bigInt y) => {
            var (a, b) = (@new<big.Int>(), @new<big.Int>());
            var aʗ1 = a;
            var bʗ1 = b;
            return checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func10.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1, ж<big.Int> yΔ1) => {
                aʗ1.GCD(vΔ1, bʗ1, xΔ1, yΔ1);
                return vΔ1;
            }, v.Int, x.Int, y.Int);
        },
        ["GCD-Y"] = [GoFunc("TestAliasing.func11")] bool (bigInt v, bigInt x, bigInt y) => {
            var (a, b) = (@new<big.Int>(), @new<big.Int>());
            var aʗ2 = a;
            var bʗ2 = b;
            return checkAliasingTwoArgs(t, [GoFunc("TestAliasing.func11.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1, ж<big.Int> yΔ1) => {
                aʗ2.GCD(bʗ2, vΔ1, xΔ1, yΔ1);
                return vΔ1;
            }, v.Int, x.Int, y.Int);
        },
        ["Lsh"] = [GoFunc("TestAliasing.func12")] bool (bigInt v, bigInt x, smallUint n) => {
            var nʗ1 = n;
            return checkAliasingOneArg(t, [GoFunc("TestAliasing.func12.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1) => vΔ1.Lsh(xΔ1, nʗ1.@uint), v.Int, x.Int);
        },
        ["Mod"] = [GoFunc("TestAliasing.func13")] bool (bigInt v, bigInt x, notZeroInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Mod)), v.Int, x.Int, y.Int),
        ["ModInverse"] = [GoFunc("TestAliasing.func14")] bool (bigInt v, bigInt x, notZeroInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.ModInverse)), v.Int, x.Int, y.Int),
        ["ModSqrt"] = [GoFunc("TestAliasing.func15")] bool (bigInt v, bigInt x, prime p) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.ModSqrt)), v.Int, x.Int, p.Int),
        ["Mul"] = [GoFunc("TestAliasing.func16")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Mul)), v.Int, x.Int, y.Int),
        ["Neg"] = [GoFunc("TestAliasing.func17")] bool (bigInt v, bigInt x) => checkAliasingOneArg(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Neg)), v.Int, x.Int),
        ["Not"] = [GoFunc("TestAliasing.func18")] bool (bigInt v, bigInt x) => checkAliasingOneArg(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Not)), v.Int, x.Int),
        ["Or"] = [GoFunc("TestAliasing.func19")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Or)), v.Int, x.Int, y.Int),
        ["Quo"] = [GoFunc("TestAliasing.func20")] bool (bigInt v, bigInt x, notZeroInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Quo)), v.Int, x.Int, y.Int),
        ["Rand"] = [GoFunc("TestAliasing.func21")] bool (bigInt v, bigInt x, int64 seed) => checkAliasingOneArg(t, [GoFunc("TestAliasing.func21.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1) => {
                var rnd = Δrand.New(Δrand.NewSource(seed));
                return vΔ1.Rand(rnd, xΔ1);
            }, v.Int, x.Int),
        ["Rem"] = [GoFunc("TestAliasing.func22")] bool (bigInt v, bigInt x, notZeroInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Rem)), v.Int, x.Int, y.Int),
        ["Rsh"] = [GoFunc("TestAliasing.func23")] bool (bigInt v, bigInt x, smallUint n) => {
            var nʗ2 = n;
            return checkAliasingOneArg(t, [GoFunc("TestAliasing.func23.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1) => vΔ1.Rsh(xΔ1, nʗ2.@uint), v.Int, x.Int);
        },
        ["Set"] = [GoFunc("TestAliasing.func24")] bool (bigInt v, bigInt x) => checkAliasingOneArg(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Set)), v.Int, x.Int),
        ["SetBit"] = [GoFunc("TestAliasing.func25")] bool (bigInt v, bigInt x, smallUint i, zeroOrOne b) => {
            var bʗ3 = b;
            var iʗ1 = i;
            return checkAliasingOneArg(t, [GoFunc("TestAliasing.func25.1")] (ж<big.Int> vΔ1, ж<big.Int> xΔ1) => vΔ1.SetBit(xΔ1, (nint)iʗ1.@uint, bʗ3.@uint), v.Int, x.Int);
        },
        ["Sqrt"] = [GoFunc("TestAliasing.func26")] bool (bigInt v, positiveInt x) => checkAliasingOneArg(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Sqrt)), v.Int, x.Int),
        ["Sub"] = [GoFunc("TestAliasing.func27")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Sub)), v.Int, x.Int, y.Int),
        ["Xor"] = [GoFunc("TestAliasing.func28")] bool (bigInt v, bigInt x, bigInt y) => checkAliasingTwoArgs(t, ((Func<ж<big.Int>, ж<big.Int>, ж<big.Int>, ж<big.Int>>)(global::go.math.bigᴛInt.Xor)), v.Int, x.Int, y.Int)
    }) {
        var fʗ1 = f;
        t.Run(name, [GoFunc("TestAliasing.func29")] (ж<testing.T> tΔ1) => {
            ref var scale = ref heap<float64>(1.0D, out var Ꮡscale);
            var nameᴛ1 = name;
            switch (ᐧ) {
            case {} when nameᴛ1 == "ModInverse"u8 || nameᴛ1 == "GCD-Y"u8 || nameᴛ1 == "GCD-X"u8: {
                scale /= 5D;
                break;
            }
            case {} when nameᴛ1 == "Rand"u8: {
                scale /= 10D;
                break;
            }
            case {} when nameᴛ1 == "Exp-XZ"u8 || nameᴛ1 == "Exp-XY"u8 || nameᴛ1 == "Exp-YZ"u8: {
                scale /= 50D;
                break;
            }
            case {} when nameᴛ1 == "ModSqrt"u8: {
                scale /= 500D;
                break;
            }}
            var err = quick.Check(fʗ1, Ꮡ(new quick.Config(
                MaxCountScale: scale
            ))); if (err != nil) {
                tΔ1.Error(err);
            }
        });
    }

    t.Run(issue72043aˢ, [GoFunc("TestAliasing.func30")] (ж<testing.T> tΔ2) => {
        var v = @new<big.Int>().SetBytes([0x4b, 0xd2, 0x7a, 0x6c, 0xb3, 0x16, 0x5a, 0xf3, 0xa0, 0x45, 0x2b, 0xbe, 0x38, 0xba, 0x18, 0xb8, 0x70, 0xbb, 0xde, 0xd2, 0x20, 0xe9, 0xb9, 0x9d, 0x1d, 0xc6, 0x3e, 0xa, 0xa5, 0x60, 0x11, 0xcc, 0xb8, 0xff, 0x8e, 0x62]);
        var x = @new<big.Int>().SetBytes([0xb, 0x40, 0x70, 0x8b, 0x64, 0x78, 0x29, 0x9e, 0xd0]);
        var y = @new<big.Int>().SetBytes([0x1]);
        var z = @new<big.Int>().SetBytes([0xe, 0x91, 0x4d, 0xaa, 0x69, 0x60, 0x51, 0x42, 0x9, 0xa1, 0xf6, 0xfa, 0x5, 0x97, 0x1c, 0x5e, 0x18, 0xaa, 0x91, 0x87, 0x1f, 0xe4, 0x70, 0x84, 0x54, 0x97, 0x3a, 0xc9, 0xe1, 0x92, 0xd4, 0xf3, 0xdf, 0x79, 0x90, 0x18, 0xdd, 0xdf, 0x19, 0x44, 0xf3, 0xf, 0x9d, 0xa6, 0xf, 0xd9]);
        v.Exp(x, y, z);
    });

    t.Run(issue72043bˢ, [GoFunc("TestAliasing.func31")] (ж<testing.T> tΔ3) => {
        var v = @new<big.Int>().SetBytes([0x1, 0x6b, 0x8a, 0x26, 0x2, 0x1d, 0x3b, 0x4, 0x8d, 0x81, 0x85, 0xdb, 0x78, 0x4e, 0x81, 0xb7, 0xa7, 0xc0, 0x6e, 0xe7, 0xa0, 0xa, 0x54, 0x39, 0x3e, 0xa8, 0xb1, 0xe0, 0x0, 0xdb, 0x5a, 0x45, 0xde, 0xbf, 0xe2, 0xc8, 0x4d, 0x2b, 0x80, 0x65, 0x73, 0x5d, 0x6d, 0x65, 0x40, 0x50, 0xd4, 0x8]);
        var x = @new<big.Int>().SetBytes([0x7, 0xd6, 0x79, 0xc5, 0x30, 0xc2, 0x1f, 0x39, 0x5e, 0x3d, 0xd2, 0x52, 0xc6, 0xfb, 0xa7, 0xe2, 0x8a, 0x37, 0xdd]);
        var y = @new<big.Int>().SetBytes([0x1]);
        var z = @new<big.Int>().SetBytes([0x1c, 0x44, 0xba, 0x75, 0xfa, 0xe5, 0x3a, 0x56, 0xc0, 0x94, 0xa, 0x1e, 0x8f, 0xbd, 0xad, 0xdb, 0x17, 0xb8, 0x2b, 0x46, 0xf8, 0x69, 0xc1, 0x54, 0x25, 0x68, 0x53, 0xb5, 0xd5, 0x89, 0x6c, 0x16, 0xef, 0xf2, 0x83, 0x3e, 0x55, 0xa7, 0x54, 0x32, 0xbd, 0xa7, 0x70, 0x13, 0xa4, 0xfa]);
        v.Exp(x, y, z);
    });

    t.Run(issue72043cˢ, [GoFunc("TestAliasing.func32")] (ж<testing.T> tΔ4) => {
        var v = @new<big.Int>().SetBytes([0x2, 0x2a, 0xfc, 0x65, 0xc2, 0x66, 0xb1, 0x63, 0x56, 0xaf, 0x5c, 0x6, 0x4a, 0x19, 0x82, 0x6b, 0xaa, 0x90, 0x57, 0xd9, 0xd0, 0x3e, 0x83, 0xc8, 0x2a, 0x85, 0xe0]);
        var x = @new<big.Int>().SetBytes([0x8, 0x6f, 0xc5, 0x74, 0x83, 0x56, 0xa5, 0x6e, 0xfe, 0x7b, 0x32, 0xfb, 0x69, 0x4, 0x3, 0x51, 0xf5, 0x2c, 0x41, 0x7, 0xf7, 0xbb, 0x89, 0x8e]);
        var y = @new<big.Int>().SetBytes([0x1]);
        var z = @new<big.Int>().SetBytes([0x34, 0xe1, 0x5f, 0xd0, 0xa7, 0xf8, 0x34, 0x7c, 0x3c, 0x63, 0x82, 0x1e, 0xc3, 0x84, 0x9f, 0xa, 0x70, 0x22, 0xd3, 0xc8, 0x24, 0x64, 0x2b, 0xd7, 0x59, 0x20, 0xf2, 0xdd, 0xb5, 0xb2, 0xfa, 0x11, 0x2e, 0x98, 0x95]);
        v.Exp(x, y, z);
    });
}

} // end big_test_package
