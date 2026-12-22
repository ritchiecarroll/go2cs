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

internal static (nint, /*[5]*/ array<nint>) constant() {
    UntypedInt Δnil = 4;
    return (Δnil * 2, new golib.SparseArray<nint>{[Δnil] = 7}.array(5));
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

partial struct keyed {
    internal nint nil;
}

internal static @string keys(nint Δnil) {
    var one = new keyed(nil: Δnil);
    var many = slice<keyed>([new(nil: Δnil + 1), new(nil: 7)]);
    var by = new map<@string, ж<keyed>>{["a"] = Ꮡ(new keyed(nil: Δnil + 2))};
    var other = new elsewhere(nil: Δnil + 3, list: new elsewheres(new elsewhere[]{new(nil: 9)}.slice()));
    return fmt.Sprint(one, many, by["a"].Value, other, new map<nint, @string>{[Δnil] = "x"});
}

internal partial struct localType_nil /*dyn*/ {
    internal nint v;
}

internal static any localType() {
    return new localType_nil(4);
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
    fmt.Println(result() == nil, nilsInside(nil), boxed());
    var (ᴛ7, ᴛ8) = constant();
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = boolean();
    fmt.Println(ᴛ9, ᴛ10);
    fmt.Println(keys(3));
    fmt.Printf("%T %+v\n"u8, localType(), localType());
}

} // end main_package
