namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct bdistance /*num:int32*/;

internal static void bshow(@string what, any v) { fmt.Printf("%s %T %v\n"u8, what, v, v); }

internal static @string btype<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
}

internal static void bitConstants() {
    var i64 = (int64)25;
    nint i = 25;
    var u8 = (uint8)25;
    var f = 2.5D;
    var d = (bdistance)25;
    nuint u = (nuint)9;
    var a = (int64)(-((UntypedInt)(3 & ~1))) + i64;
    bshow("negated", a);
    var b = i64 + (int64)(-((UntypedInt)(3 | 8)));
    bshow("on the right", b);
    var c = (int64)(-((UntypedInt)(3 & 1))) - i64;
    bshow("in parentheses", c);
    var e = (int64)(-((UntypedInt)(3 ^ 1)) * 2) + i64;
    bshow("multiplied", e);
    var g = (int32)(-((UntypedInt)(3 | 1))) * d;
    bshow("defined type", g);
    var h = (uint8)((uint8)(((UntypedInt)(3 | 1)) * 2) + u8);
    bshow("uint8", h);
    var j = (float64)(((UntypedInt)(3 & ~1)) * 3D) + f;
    bshow("float64", j);
    nuint k = (nuint)(((UntypedInt)(7 | 8)) << 2) - u;
    bshow("shifted", k);
    nint l = (nint)(~((UntypedInt)(3 ^ 1))) + i;
    bshow("complement", l);
    bshow("argument", (int64)(-((UntypedInt)(5 & ~1))) + i64);
    fmt.Println(btype((int64)(-((UntypedInt)(3 & ~1))) + i64), btype((int32)(((UntypedInt)(3 | 1)) * 2) + d), slice<any>([(int64)(-((UntypedInt)(3 & 1))) + i64]), new map<@string, any>{["k"] = (int64)(-((UntypedInt)(3 & ~1))) * i64});
    var switchᴛ1 = ((any)((int64)(-((UntypedInt)(6 | 1))) + i64));
    switch (switchᴛ1.type()) {
    case int64 v: {
        fmt.Println("int64", v);
        break;
    }
    default: {
        var v = switchᴛ1;
        fmt.Printf("%T\n"u8, v);
        break;
    }}

    var w = (uint64)90;
    fmt.Println(w & ~(uint64)(+((UntypedInt)(14 & 51))), (uint64)(w & ~((uint64)(((UntypedInt)(60 ^ 3)) & ~unchecked((uint64)(-((UntypedInt)(5 | 1))))))), u & ~(nuint)(+((UntypedInt)(3 | 4))));
    fmt.Println((int64)(-((UntypedInt)(3 & ~1))) == i64, (int64)(-((UntypedInt)(3 | 24))) + i64 < 0, i64 / ((int64)(6 | 1)) % ((int64)(3 | 4)));
}

} // end main_package
