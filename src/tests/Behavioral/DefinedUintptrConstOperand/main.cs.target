namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct UP /*num:uintptr*/;
partial struct Outer /*num:uintptr*/;
partial struct U32 /*num:uint32*/;
partial struct U /*num:nuint*/;

internal static UP typed => /* 1<<34 - 1 */ unchecked((UP)17179869183UL);

internal static void show<T>(T v) {
    v = v.ΔCopy();

    fmt.Printf("%T %v;"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static void operators(UP x) {
    fmt.Println(x + ((UP)((uintptr)(4294967296L - 1))), x - ((UP)((uintptr)(4294967296L - 1))), x * ((UP)((uintptr)(4294967296L - 1))), x / ((UP)((uintptr)(4294967296L - 1))), x % ((UP)((uintptr)(4294967296L - 1))));
    fmt.Println(((UP)((uintptr)(4294967296L - 1))) + x, ((UP)((uintptr)(4294967296L - 1))) - x, ((UP)((uintptr)(4294967296L - 1))) * x, ((UP)((uintptr)(4294967296L - 1))) / x, ((UP)((uintptr)(4294967296L - 1))) % x);
    fmt.Println((UP)(x & ((UP)((uintptr)(4294967296L - 1)))), (UP)(x | ((UP)((uintptr)(4294967296L - 1)))), (UP)(x ^ ((UP)((uintptr)(4294967296L - 1)))), (UP)(x & ~(UP)((uintptr)(4294967296L - 1))));
    fmt.Println((UP)(((UP)((uintptr)(4294967296L - 1))) & x), (UP)(((UP)((uintptr)(4294967296L - 1))) | x), (UP)(((UP)((uintptr)(4294967296L - 1))) ^ x), (UP)(((UP)((uintptr)(4294967296L - 1))) & ~x));
    fmt.Println(x == ((UP)((uintptr)(4294967296L - 1))), x != ((UP)((uintptr)(4294967296L - 1))), x < ((UP)((uintptr)(4294967296L - 1))), x <= ((UP)((uintptr)(4294967296L - 1))), x > ((UP)((uintptr)(4294967296L - 1))), x >= ((UP)((uintptr)(4294967296L - 1))));
    fmt.Println(((UP)((uintptr)(4294967296L - 1))) == x, ((UP)((uintptr)(4294967296L - 1))) != x, ((UP)((uintptr)(4294967296L - 1))) < x, ((UP)((uintptr)(4294967296L - 1))) <= x, ((UP)((uintptr)(4294967296L - 1))) > x, ((UP)((uintptr)(4294967296L - 1))) >= x);
    fmt.Println(x - ((UP)((uintptr)(4294967296L - 1))), x >= ((UP)((uintptr)((2147483648L - 1) * 2))), ((UP)((uintptr)((2147483648L - 1) * 2))) - x, x + (UP)((uintptr)((1099511627777L) / 3)), x - ((UP)((uintptr)(4294967296L - 1))), typed - x, x - (unchecked((nuint)(9223372036854775807UL))));
}

internal static UP assigned(UP x) {
    x += (UP)((uintptr)(4294967296L - 1));
    x -= (UP)((uintptr)(2147483648L - 1));
    x *= (UP)((uintptr)(2147483648L + 1));
    x /= (UP)((uintptr)(4294967296L - 1));
    x %= (UP)((uintptr)(4294967296L - 1));
    x |= (UP)((uintptr)(1099511627776L + 1));
    x ^= (UP)((uintptr)(8589934592L - 1));
    x &= (UP)((uintptr)(1099511627776L - 1));
    x &= unchecked((UP)~(UP)((uintptr)(4294967296L - 1)));
    return x;
}

internal static void main() {
    operators(0x6D);
    operators((uintptr)(4294967296L - 1));
    operators((UP)((uintptr)1 << 35));
    fmt.Println(assigned(7), assigned((UP)((uintptr)1 << 35)));

    var p = (uintptr)7;
    var o = (Outer)7;
    U u = (U)7;
    fmt.Println(p - ((uintptr)(4294967296L - 1)), o - ((Outer)((uintptr)(4294967296L - 1))), ((Outer)((uintptr)(4294967296L - 1))) >= o, u - ((nuint)(4294967296L - 1)));

    show(assigned(9) - ((UP)((uintptr)(4294967296L - 1))));
    show(p - ((uintptr)(4294967296L - 1)));
    show(o - ((Outer)((uintptr)(4294967296L - 1))));
    show((UP)((uintptr)(((UP)1) + ((UP)((uintptr)(4294967296L - 1))))));
    show((UP)((uintptr)(typed + ((UP)((uintptr)(4294967296L - 1))))));
    show((U32)((uint32)(((U32)1) + ((uint32)(2147483648L - 1)))));
    show((U)(unchecked((nuint)(((U)1) + ((nuint)(4294967296L - 1))))));
    var z = (UP)((uintptr)(((UP)3) - 2 + ((UP)((uintptr)(4294967296L - 1)))));
    any e = z;
    fmt.Println(AreEqual(e, ((any)((UP)((uintptr)1 << 32)))));
}

} // end main_package
