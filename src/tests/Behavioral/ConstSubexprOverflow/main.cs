namespace go;

using fmt = fmt_package;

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
    var (ᴛ1, ᴛ2) = func([GoFunc("shiftedSteps.func1")] (@string, uint32) () => {
        return ("returned", unchecked((uint32)(3221225472UL)));
    })();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(new map<uint32, uint64>{[unchecked((uint32)(4026531840UL))] = 8796093018112UL}, (nuint)((nuint)4096 << 18) << 7, slice<nuint>([unchecked((nuint)(137438953472UL))]));

    fmt.Println((nint)(0L), u >> (int)(0L), (uint64)w + 0UL, p + ((nuint)(0UL)), slice<uint8>([unchecked((uint8)(0UL))]), f + 0D);

    fmt.Println(x == (uint32)(2147483648L - 1), slice<uint32>([(uint32)3 << 30, 1024 * 3 << 4]), w > (uint64)1 << 40, (uint64)(w & ((uint64)(1099511627776L - 1))), (nint)((1099511627776L >> 38)));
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
