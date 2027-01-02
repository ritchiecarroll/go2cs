global using ui = go.uintptr;
global using ni = nint;
global using nu = nuint;
global using u64 = ulong;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct np /*num:uintptr*/;

partial struct nw /*num:nuint*/;

partial struct n64 /*num:uint64*/;

partial struct h32 /*num:uint32*/;

partial struct s32 /*num:int32*/;

internal static UntypedInt shift => 4;

internal static ui top(nint l) { return (ui)(((ui)l) & ~(ui)15); }

internal static np topNamed(nint l) { return (np)(((np)(uintptr)l) & ~(np)15); }

internal static void masks(u64 w, n64 y, nw x, ui p) {
    fmt.Println((u64)(w & ~(u64)(7)), (u64)(w & ~(u64)((1 << 3) - 1)), (u64)(w & ~((u64)(8 | 1))), (u64)(w & ~(u64)(1099511627776L - 1)), max(w, (u64)(w & ~(u64)((1 << 3) - 1))));
    fmt.Println((n64)(y & ~(uint64)(7)), (n64)(y & ~(uint64)((1 << 3) - 1)), (n64)(y & ~(uint64)((1 << (int)(shift)) - 1)), (n64)(y & ~((n64)((uint64)1 << (int)(shift)))));
    fmt.Println((nw)(x & ~(nuint)(7)), (nw)(x & ~(nuint)((1 << 3) - 1)), (nw)(x & ~unchecked((nuint)(unchecked((nuint)(1099511627776L - 1))))), (n64)(y & ~(uint64)((uint64)(1099511627776L - 1))), (ui)(p & ~(ui)(1099511627776L - 1)), (ui)(p & ~(ui)((1 << 3) - 1)));
    w &= unchecked((u64)~(u64)((1 << 3) - 1));
    fmt.Println(w);
}

internal static void named32(h32 h, s32 s) {
    fmt.Println(h + ((uint32)(2147483648L - 1)), h - ((uint32)(2147483648L - 1)), h * ((uint32)(2147483648L - 3)), s - ((int32)(2147483648L - 1)), s + ((int32)(2147483648L - 1)), -s - ((int32)(2147483648L - 2)));
    h -= (uint32)(2147483648L - 1);
    s -= (int32)(2147483648L - 1);
    var hs = slice<s32>([s, (int32)(2147483648L - 1), (int32)(-(2147483648L - 1))]);
    fmt.Println(h, s, hs, h == (uint32)(2147483648L - 1), AreEqual(((any)(s - ((int32)(2147483648L - 1)))), ((any)((s32)1))));
}

internal static void main() {
    masks(1003, 1003, 1003, 1003);
    named32(7, -9);

    fmt.Println(top(37), top(16), top(0));

    ui a = 1000;
    a &= unchecked((ui)~(ui)(7));
    fmt.Println(a);

    var b = (ui)0xFFFF;
    fmt.Println((ui)(b & ~(ui)((1 << (int)(shift)) - 1)), (ui)(b & (ui)((1 << (int)(shift)) - 1)), (ui)(b | (ui)((uintptr)1 << (int)(shift))));

    ni n = -37;
    fmt.Println((ni)(n & ~(ni)15), (ni)(n & ~(ni)(-16)));

    nu u = 0xABCD;
    fmt.Println((nu)(u & ~(nu)0xFF), (nu)(u & ~(nu)((1 << (int)(shift)) - 1)));

    u64 w = ~((u64)0);
    fmt.Println((u64)(w & ~(u64)1), (u64)(w & ~(u64)((uint64)1 << 63)));
    w &= unchecked((u64)~(u64)(0xF0));
    fmt.Println(w);

    fmt.Println(topNamed(37), topNamed(16));

    nw x = (nw)0xABCD;
    fmt.Println((nw)(x & ~(nuint)0xFF), (nw)(x & ~(nuint)1));

    var y = ~((n64)((n64)0));
    fmt.Println((n64)(y & ~(uint64)1), (n64)(y & ~(uint64)0xFFFF));
}

} // end main_package
