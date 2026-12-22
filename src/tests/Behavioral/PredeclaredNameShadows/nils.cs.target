namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (bool, @string) early(ж<nint> p) {
    var isNil = p == nil;
    @string Δnil = "s";
    return (isNil, Δnil);
}

internal static (nint, bool) param(nint Δnilʗp, ж<nint> p) {
    ref var Δnil = ref heap(Δnilʗp, out var ᏑΔnil);

    return (Δnil + 1, p != ᏑΔnil);
}

internal static error /*Δnil*/ result() {
    error Δnil = default;

    if (AreEqual(Δnil, fmt.Errorf("x"u8))) {
        return Δnil;
    }
    return Δnil;
}

internal static nint constant() {
    UntypedInt Δnil = 4;
    return Δnil * 2;
}

internal static @string nilsInside(ж<nint> p) {
    @string s = "";
    for (nint Δnil = 0; Δnil < 2; Δnil++) {
        s += fmt.Sprint(Δnil);
    }
    {
        var (Δnil, ok) = new map<nint, nint>{[1] = 2}[1, ꟷ]; if (ok) {
            s += fmt.Sprint(Δnil);
        }
    }
    [GoFunc("nilsInside.func1")] nint f() {
        nint Δnil = 5;
        Δnil++;
        return Δnil;
    }
    if (p == nil) {
        s += "nil"u8;
    }
    return s + fmt.Sprint(f());
}

internal static nint boxed() {
    ref var Δnil = ref heap<nint>(1, out var ᏑΔnil);
    var q = ᏑΔnil;
    q.Value = 6;
    return Δnil;
}

internal static (bool, nint) boolean() {
    var t = true;
    nint @true = 3;
    return (t, @true);
}

internal static void nils() {
    var (ᴛ1, ᴛ2) = early(nil);
    fmt.Println(ᴛ1, ᴛ2);
    ref var x = ref heap<nint>(1, out var Ꮡx);
    var (ᴛ3, ᴛ4) = early(Ꮡx);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = param(3, Ꮡx);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(result() == nil, constant(), nilsInside(nil), boxed());
    var (ᴛ7, ᴛ8) = boolean();
    fmt.Println(ᴛ7, ᴛ8);
}

} // end main_package
