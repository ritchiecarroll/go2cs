namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Limit /*num:float64*/;

partial struct ratio /*num:float32*/;

partial struct Count /*num:nint*/;

internal static UntypedInt pkgRate => 3;

internal static @string newLimiter(Limit r, nint b) { return fmt.Sprintf("limit=%v burst=%d"u8, r, b); }

internal static ratio shrink(ratio r) { return r / 4F; }

internal static Count scale(Count c) { return c * 2; }

internal static @string both(Limit r, Count c) { return fmt.Sprintf("%v/%d"u8, r, c); }

internal static Limit every() {
    UntypedInt tick = 25;
    return tick;
}

internal static Limit halfOf() {
    UntypedFloat h = 0.5;
    return h;
}

internal static void uncast() {
    UntypedInt limit = 3;
    UntypedFloat half = 0.5;
    Limit l = 10D;
    ratio r = 10F;
    fmt.Println(l < half, limit > l, l == limit, l != half);
    l *= half;
    r /= limit;
    fmt.Println(l, r);
    var s = slice<Limit>([limit, half]);
    var a = array<Limit>([limit, half]);
    var m = new map<Limit, ratio>{[half] = limit};
    fmt.Println(s, a.Clone(), m[half], len(m));
}

internal static void main() {
    UntypedInt limit = 1;
    UntypedInt burst = 5;
    fmt.Println(newLimiter(limit, burst));

    UntypedInt rate = 100;
    fmt.Println(newLimiter(rate, 1));

    UntypedFloat half = 0.5;
    fmt.Println(newLimiter(half, 2));

    UntypedFloat exp = 1e3;
    fmt.Println(newLimiter(exp, 3));

    UntypedInt third = 1;
    fmt.Println(shrink(third));

    UntypedFloat quarter = 0.25;
    fmt.Println(shrink(quarter));

    fmt.Println(newLimiter(pkgRate, 4));

    fmt.Println(every());
    fmt.Println(halfOf());

    Limit l = limit;
    l += rate;
    fmt.Println(l, l == /* rate + limit */ 101D);

    UntypedInt n = 7;
    fmt.Println(scale(n));
    fmt.Println(both(limit, burst));

    uncast();
}

} // end main_package
