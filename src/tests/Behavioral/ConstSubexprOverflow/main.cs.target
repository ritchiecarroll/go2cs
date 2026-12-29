namespace go;

using fmt = fmt_package;
using ꓸꓸꓸint8 = variadic<int8>;

partial class main_package {

internal static void main() {
    var i32 = slice<int32>([0, 1, (int32)(1 << 20), (1 << 20) + 1, (int32)(2147483648L - 2), (int32)(2147483648L - 1)]);

    var i64 = slice<int64>([1152921504606846976L, 4611686018427387905L, 9223372036854775807L]);

    var i16 = slice<int16>([(int16)((1 << 15) - 1)]);
    var u32 = slice<uint32>([unchecked((uint32)(4294967295UL))]);
    var u64 = slice<uint64>([(uint64)(1099511627776L + 1), 18446744073709551615UL]);
    var ptr = slice<uintptr>([(uintptr)(1099511627776L + 1)]);
    var ints = slice<nint>([(nint)(2147483648L - 1)]);

    int32 n32 = (int32)(2147483648L - 1);
    var c32 = (int32)(2147483648L - 1);
    uintptr nptr = (uintptr)(1099511627776L + 1);

    foreach (var (_, v) in range(i32)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(i64)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(i16)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(u32)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(u64)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(ptr)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(ints)) {
        fmt.Println(v);
    }

    fmt.Println(n32, c32, nptr);
    showInt32((int32)(2147483648L - 2));
    showUint32(unchecked((uint32)(4294967295UL)));

    var words = slice<Word>([unchecked((nuint)(9223372036854775809UL)), unchecked((nuint)(9223372036854775807UL))]);
    var wide = slice<uintptr>([unchecked((nuint)(9223372036854775809UL)), unchecked((nuint)(9223372036854775807UL))]);
    var uns = slice<nuint>([unchecked((nuint)(9223372036854775809UL))]);

    var u64wide = slice<uint64>([9223372036854775809UL]);

    foreach (var (_, v) in range(words)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(wide)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(uns)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(u64wide)) {
        fmt.Println(v);
    }

    var negs = slice<int32>([(int32)(-(2147483648L - 1)), (int32)(-(2147483648L - 2)), (int32)(~(2147483648L - 1))]);
    var negInts = slice<nint>([(nint)(-(2147483648L - 1))]);

    var neg16 = slice<int16>([(int16)(-((1 << 15) - 1))]);

    var deep = slice<int32>([(int32)((2147483648L - 1) - 1)]);
    var deeper = slice<int32>([(int32)((1099511627776L >> 20) - 1)]);

    int32 negAssign = (int32)(-(2147483648L - 1));
    var negConv = (int32)(-(2147483648L - 1));
    var rows = slice<row>([new("-2147483647", (int32)(-(2147483648L - 1)))]);

    foreach (var (_, v) in range(negs)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(negInts)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(neg16)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(deep)) {
        fmt.Println(v);
    }

    foreach (var (_, v) in range(deeper)) {
        fmt.Println(v);
    }

    fmt.Println(negAssign, negConv, rows);
    showInt32((int32)(-(2147483648L - 1)));
    showInt32((int32)((2147483648L - 1) - 2));
    shiftedSteps(4026531840U, 4026531840U, 4026531840U, unchecked((nuint)549755813888UL), 7516192768D);
    literalsPastInt32(1, 0xF000000FU, 0xF000000FU, 5, 9);
    constSteps(7, 7, 7, 7);
    var (ᴛ1, ᴛ2) = narrowSteps(0x7f);
    fmt.Println(ᴛ1, ᴛ2);
    countsWithAType(1.5D, 9, 9, 9);
    stepsOutOfReach(2D, 0.5D, 3F.i(), 7);
    wholeFloats(100, 8000);
    fmt.Println(narrowWithNames(1));
}

internal static void shiftedSteps(uint32 x, nuint u, uint64 w, uintptr p, float64 f) {
    fmt.Println(x == unchecked((uint32)(4026531840UL)), x < unchecked((uint32)(4026531840UL)), x >= unchecked((uint32)(3221225472UL)), u == (nuint)(4026531840UL), w == 4026531840UL);
    fmt.Println((uint32)(x & (unchecked((uint32)(4026531840UL)))), x - unchecked((uint32)(3221225472UL)), w + 547608330240UL, p == unchecked((nuint)(549755813888UL)), f == 7516192768D);

    switch (x) {
    case var ᴛ when ᴛ == unchecked((uint32)(4026531840UL)): {
        fmt.Println("the constant");
        break;
    }
    default: {
        fmt.Println("another");
        break;
    }}

    x -= unchecked((uint32)(2147483648UL));
    showUint32(x);
    showUint32(unchecked((uint32)(4026531840UL)));
    var (ᴛ3, ᴛ4) = func([GoFunc("shiftedSteps.func1")] (@string, uint32) () => {
        return ("returned", unchecked((uint32)(3221225472UL)));
    })();
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(new map<uint32, uint64>{[unchecked((uint32)(4026531840UL))] = 8796093018112UL}, (nuint)((nuint)4096 << 18) << 7, slice<nuint>([unchecked((nuint)(137438953472UL))]));

    fmt.Println((nint)(0L), u >> (int)(0L), (uint64)w + 0UL, p + ((nuint)(0UL)), slice<uint8>([unchecked((uint8)(0UL))]), f + 0D);

    fmt.Println(x == (uint32)(2147483648L - 1), slice<uint32>([(uint32)3 << 30, 1024 * 3 << 4]), w > (uint64)1 << 40, (uint64)(w & ((uint64)(1099511627776L - 1))), (nint)((1099511627776L >> 38)));
}

internal static UntypedInt lowBits => 0x0F;

partial struct mode /*num:uint32*/;

internal static void literalsPastInt32(uint32 x, nuint u, uint64 w, uintptr p, int64 i) {
    showUint64((uint64)(0xF0000000U | (uint64)lowBits));
    showUint64(0xF0000000U % 1000);
    fmt.Println(w == (uint64)(0xF0000000U | (uint64)lowBits), w == 0xF0000000U / 16, (uint64)(w & ((uint64)0xF0000000U >> 4)), (uint64)((uint64)34359738368L | (uint64)lowBits) == w);
    fmt.Println(u == (nuint)((nuint)0xF0000000U | (nuint)lowBits), x == (uint32)(0xF0000000U ^ (uint32)lowBits), ((mode)x) == (mode)(0xF0000000U & 0xffff0000U), p == (uintptr)((uintptr)0xF0000000U | (uintptr)lowBits));
    fmt.Println(slice<uint64>([(uint64)(0xF0000000U | 1), (uint64)(0xF0000000U & ~(uint64)lowBits), (uint64)(4294967296L | 0x80000000U), (uint64)((uint64)lowBits | (uint64)34359738368L)]), slice<uint32>([(uint32)(0xF0000000U | 1), 0xF0000000U % 7]));

    fmt.Println(i == (int64)4026531855L, (int64)(i | (4026531841L)), (nint)(unchecked((nint)0xF0000000L) % 1000));

    switch (x) {
    case var ᴛ when ᴛ == 0xF0000000U / 16: {
        fmt.Println("a quotient");
        break;
    }
    case var ᴛ when ᴛ == 7 % 0x80000000U / 7: {
        fmt.Println("one");
        break;
    }}

    w = 0xF0000000U / 7;
    showUint64(w);
}

internal static UntypedInt far => /* 1<<40 + 4 */ 1099511627780;

partial struct small /*num:uint8*/;

partial struct index /*num:int32*/;

internal static void constSteps(uint32 x, int32 s, uint8 b, uint64 w) {
    showInt32((int32)(7L));
    fmt.Println(s | (int32)(16384L), slice<int32>([(int32)(15L)]), ((index)s) * ((index)(9L)));

    showUint32((uint32)(6UL));
    showUint64(6UL);
    fmt.Println((uint8)(b * ((uint8)(6UL))), (nuint)w * ((nuint)(3UL)));

    fmt.Println((uint8)(b + (uint8)(8UL)), ((small)b) + (uint8)((small)(2UL)), ((mode)x) + (uint32)((mode)(0UL)), s + (int32)(0L));

    showUint64(0UL);
    fmt.Println(w == 7UL, x + ((uint32)(0UL)), ((mode)x) * ((mode)(3UL)));

    fmt.Println(x * (uint32)((uint32)(3UL)), (uint8)(b * (uint8)((uint8)(3UL))), ((index)s) * (int32)((index)(3L)), w + (uint64)((uint64)lowBits & ~(uint64)((uint64)(1099511627779L))));

    fmt.Println(x * (uint32)((uint32)lowBits >> 2), (uint8)(b * (uint8)((uint8)((uint8)lowBits & 3))), s * ((int32)(1024 >> 3 | 1)), x * (uint32)((uint32)((uint32)far & 7)), w + (uint64)((uint64)far >> 9));
}

partial struct level /*num:uint8*/;

internal static level top => 5;

internal static (uint8, error) narrowSteps(int16 x) {
    const int16 typed = 300;
    int16 a = (int16)((((int16)7).Rsh((uint64)30)) - (int16)3);
    int8 b = (int8)(-(((int8)7).Rsh((uint64)9)) * 2);
    var c = slice<uint16>([(uint16)((((uint16)9).Rsh((uint64)16) + 3) % 2), (uint16)(((uint16)9).Rsh((uint64)16) | 4)]);
    a += (int16)((typed.Rsh((uint64)16)) + 2);
    x &= unchecked((int16)~(int16)((typed.Rsh((uint64)16)) + 1));
    fmt.Println(a, b, c, x, (int16)(x + ((typed.Rsh((uint64)16)) + 2)), (int8)(~(((int8)3).Rsh((uint64)8))));
    uint8 d = (uint8)((uint8)top + 1), e = (uint8)(((uint8)((level)127) >> 3));
    int8 f = (int8)((int8)len("abc") - 9);
    d += (uint8)((uint8)top * 2);
    var g = slice<int16>([(int16)((int16)top - 9), (int16)((int16)min((uint8)top, (uint8)1) * 3)]);
    fmt.Println(d, e, f, g, (uint8)((uint8)top + 11) == d);
    return ((uint8)((((uint8)200).Rsh((uint64)9) + 1) * 2), default);
}

internal static level bits => 40;
internal const nuint wideBits = 40;
internal static uintptr ptrBits => 3;

partial struct size /*num:uint64*/;

internal static void countsWithAType(float64 f, uint8 b, uint32 x, uint64 w) {
    float64 a = 1099511627776D;
    f += 1099511627775D;
    fmt.Println(a, f, f < 1099511627776D, slice<float32>([1099511627776F]), (float64)(3298534883328D), (complex128)(1099511627776D));

    uint32 c = (uint32)(3 + ((uint32)1 << (int)(top))), d = (uint32)(9UL);
    x |= (uint32)((uint32)((uint32)1 << (int)(top) | (uint32)1 << (int)(ptrBits)));
    b -= (uint8)((1 << (int)(ptrBits)) - 1);
    fmt.Println(c, d, x, b, w == (uint64)(((uint64)1 << (int)(ptrBits)) + 1), ((size)w) * ((uint64)(((uint64)1 << (int)(top)) - 1)), slice<uint16>([(uint16)((2 * 3 << (int)(top)) + 1)]), min(w, (uint64)(((uint64)1 << (int)(ptrBits)) + 4)));

    uint8 e = (uint8)(((uint8)128 >> (int)((nuint)(~(nint)(-3)))));
    fmt.Println(e, slice<uint8>([(uint8)(((uint8)200 >> (int)((nint)((nint)(nint)7 & ~(nint)5)))), (uint8)(3 + (1 << (int)((nuint)((nuint)(nuint)7 & ~(nuint)4))))]));

    fmt.Println((nint)((nint)(1 << (int)(top)) | 1), (int64)(7 + (1 << 5)), x + 3 + ((uint32)1 << 5));
}

internal static UntypedFloat page => 4e3;
internal static UntypedInt wide => /* 1 << 63 */ 9223372036854775808;
internal static UntypedInt two => 2;
internal const int8 third = 3;

internal static UntypedFloat odd => /* 1<<62 + 3.0 */ 4.611686018427388e+18;

partial struct address /*num:uintptr*/;

partial struct ratio /*num:float64*/;

internal static void stepsOutOfReach(float64 f, ratio r, complex64 z, uint32 u) {
    fmt.Println(f + /* far << 40 */ 1.2089258196190272e+24D, f * /* (two + 1<<64) */ 1.8446744073709552e+19D, f / /* (two - 1<<64) */ -1.8446744073709552e+19D, r + /* (far<<30 - 0.5) */ 1.1805916207217063e+21D, z + ((complex64)(/* far << 40 */ 1.2089258e+24F)), (float32)(/* -far << 30 */ -1.1805916e+21F));
    r -= ((ratio)(/* 3.0 << 31 */ 6.442450944e+09D));
    f -= /* max(two, 100) << 64 */ 1.8446744073709552e+21D;
    fmt.Println(r, f, (ratio)(float64)(/* ^(255 + wide) */ (-9.223372036854776e+18D)), r + ((ratio)(/* ^(1<<64 - 1) */ -1.8446744073709552e+19D)), max((nint)(two), (nint)4294967296L), max((nint)(two), (nint)(min((nint)8589934592L, (nint)(far)))));
    fmt.Println(u + (uint32)(/* two / (1 << 63) * 3 */ 0UL), (complex64)(/* 1<<64 - 1 */ 1.8446744e+19F), complex(/* two / (1<<64 - 1) */ 0D, /* far << 40 */ 1.2089258196190272e+24D), real((complex128)((4611686018427387904D) * page)), z - (complex64)(/* page * 0.1 * 0.1 */ 40F));
    fmt.Println((int64)u + (int64)(/* odd */ 4611686018427387907L), (int64)u - (int64)(/* -odd */ -4611686018427387907L), u << (int)((nuint)(/* ('a' << (two & 31)) >> 41 */ 0UL)), (float64)4.294967296e+09D * f);
    fmt.Println(f + /* 1 << (two & 7) */ 4D, f + /* 7 &^ two */ 5D, r * /* (two ^ 6) */ 4D, (nint)(/* (far << 30) >> 40 */ 1073741824L));
}

internal static void wholeFloats(address a, uintptr p) {
    fmt.Println(a + (address)(nuint)page, p - (uintptr)(nuint)page, (address)(nuint)page * a, p / (uintptr)(nuint)page, (address)(a & ~(address)(nuint)page), p < (uintptr)(nuint)page, a == (address)(nuint)page, a + (address)((nuint)(/* page + 64 */ 4064UL)), p - (uintptr)((nuint)(/* page * 2 */ 8000UL)));
    a += (nuint)page;
    p -= (nuint)page;
    uintptr q = (nuint)page;
    fmt.Println(a, p, q, slice<address>([(nuint)page, two]), new map<address, uintptr>{[(nuint)page] = (nuint)page});
}

partial struct cell {
    internal int8 a;
    internal uint16 c;
}

internal static int8 narrowWithNames(int8 n) {
    var all = new map<@string, int8>{["a"] = (int8)(third * (int8)two), ["b"] = (int8)((int8)two - third)};
    all["c"] = (int8)(third + (int8)two);
    var c = new channel<int8>(1);
    c.ᐸꟷ((int8)(third * (int8)two));
    int8 v = (int8)((int8)two * third);
    fmt.Println(all, ᐸꟷ(c), v, slice<cell>([new((int8)(third * (int8)two), two)]), new map<int8, cell>{[(int8)(third * (int8)two)] = new(a: (int8)((int8)two * third))}, slice<map<@string, int8>>([new map<@string, int8>{["d"] = (int8)(third * (int8)two)}]));
    variadic((int8)(third * (int8)two), (int8)(third + (int8)two));
    return (int8)(third * (int8)two);
}

internal static void variadic(params ꓸꓸꓸint8 valuesʗp) {
    var values = valuesʗp.slice();

    fmt.Println(values);
}

internal static void showUint64(uint64 v) {
    fmt.Println(v);
}

partial struct row {
    internal @string @in;
    internal int32 @out;
}

partial struct Word /*num:uintptr*/;

internal static UntypedInt _W => 64;
internal static readonly GoBigConst _B = /* 1 << _W */
    GoBigConst.Parse("18446744073709551616");
internal static UntypedInt _M => /* _B - 1 */ 18446744073709551615;

internal static void showInt32(int32 v) {
    fmt.Println(v);
}

internal static void showUint32(uint32 v) {
    fmt.Println(v);
}

} // end main_package
