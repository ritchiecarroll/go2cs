namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct hdr {
    internal array<nint> a = new(4);
    internal inner @in;
    internal ж<inner> p;
    internal array<array<@string>> m = new(2, () => new(3));
    internal arr nam;
    internal slice<nint> s;
}
partial struct inner {
    internal nint x;
    internal array<byte> b = new(5);
    internal /*[7]*/ ж<array<nint>> q;
}
partial struct arr /*[6]nint*/;
partial struct gen<T> {
    internal array<T> g = new(3);
}
partial struct emb {
    /*embed*/ internal ж<inner> inner;
}

internal static nint length(this ref hdr h) { return /* len(h.a) */ 4; }

internal static nint /*n*/ sum(this ref hdr h) {
    nint n = default;

    foreach (var i in range(/* h.a */ 4)) {
        n += i;
    }
    return n;
}

internal static partial nint /*n*/ after(ж<hdr> Ꮡh, bool first, ж<hdr> other) { nint n = default; GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer([GoFunc("after.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println("after", first, "n", n, r);
        }
    }, ref ᒐ);
    if (first) {
        n = len(h.s);
    }
    n += /* len(h.a) */ 4;
    if (Ꮡh != nil && len(h.s) == 0) {
        n += /* len(h.a) */ 4;
    } else {
        n += /* len(h.a) */ 4 * 10;
    }
    [GoFunc("after.func2")] nint f() => Ꮡh.Value.@in.x;
    n += /* len(h.in.b) */ 5;
    n += /* cap(h.in.b) */ 5;
    for (nint i = 0; i < 2; i++) {
        n += /* len(h.a) */ 4;
    }
    var evalᴛ1 = f();
    n += evalᴛ1;
    n += /* len(h.a) */ 4 * 100;
    Ꮡh = other; h = ref Ꮡh.DerefOrNull();
    n += /* len(h.a) */ 4 * 1000;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static nint skip(ж<hdr> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    nint n = 0;
    if (Ꮡh == nil) {
        goto done;
    }
    n = h.@in.x;
done:
    return n + /* len(h.a) */ 4;
}

internal static (nint, Func<nint>) guarded(ж<hdr> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    if (Ꮡh != nil && h.@in.x > 0 || Ꮡh == nil) {
        return (/* len(h.a) */ (nint)4, [GoFunc("guarded.func1")] () => /* len(h.nam) */ (nint)6);
    }
    nint n = h.@in.x;
    return (n, [GoFunc("guarded.func2")] () => len(Ꮡh.Value.nam));
}

internal static nint either(ж<hdr> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    if (Ꮡh != nil && h.@in.x > 0) {
        return -1;
    }
    return /* len(h.a) */ 4 + /* len(h.m[len(h.a)-3]) */ 3;
}

internal static bool first(ref hdr h) { return /* len(h.a) */ 4 == 4 && h.@in.x == 0 && /* len(h.in.b) */ 5 == 5; }

/*[3]*/ partial struct table /*[]array<nint>*/;

internal static ж<hdr> calls() {
    fmt.Print("called ");
    return default;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

/* [len(h.a) + 1]nint */
internal partial struct main_local /*[5]nint*/;

internal static partial void main() {
    ж<hdr> h = default;
    ж<array<nint>> pa = ж<array<nint>>.NilBoxOfDims(9L);
    ж<ж<hdr>> ph = default;
    ж<gen<@string>> g = default;
    ref var e = ref heap(new emb(), out var Ꮡe);
    table tab = default;
    map<@string, ж<hdr>> mp = default;
    any an = default;
    slice<ж<hdr>> hs = new slice<ж<hdr>>(1);
    var hʗ1 = h;
    @try("len", [GoFunc("main.func1")] () => {
        fmt.Println(/* len(h.a) */ (nint)4, /* cap(h.a) */ (nint)4, /* len((*h).a) */ (nint)4, /* len(h.in.b) */ (nint)5, /* len(h.m) */ (nint)2, /* len(h.m[0]) */ (nint)3, /* len(h.nam) */ (nint)6);
    });
    var hʗ2 = h;
    @try("range", [GoFunc("main.func2")] () => {
        foreach (var i in range(/* h.a */ 4)) {
            fmt.Print(i, " ");
        }
        fmt.Println();
    });
    var hʗ3 = h;
    @try("nested", [GoFunc("main.func3")] () => {
        nint n = 0;
        foreach (var i in range(/* h.in.b */ 5)) {
            n += i;
        }
        foreach (var _ᴛ1 in range(/* h.nam */ 6)) {
            n++;
        }
        foreach (var i in range(/* h.m[1] */ 3)) {
            n += i;
        }
        foreach (var i in range(/* h.a */ 4)) {
            n += i;
        }
        fmt.Println(n);
    });
    var paʗ1 = pa;
    @try("ptr", [GoFunc("main.func4")] () => {
        fmt.Println(/* len(pa) */ (nint)9, /* cap(pa) */ (nint)9, /* len(*pa) */ (nint)9);
        foreach (var i in range(paʗ1, 9)) {
            fmt.Print(i, " ");
        }
        foreach (var i in range(/* *pa */ 9)) {
            fmt.Print(i, " ");
        }
        fmt.Println();
    });
    var gʗ1 = g;
    @try("generic", [GoFunc("main.func5")] () => {
        fmt.Println(/* len(g.g) */ (nint)3);
    });
    var hʗ4 = h;
    @try("ptr field", [GoFunc("main.func6")] () => {
        fmt.Println(/* len(h.p.b) */ (nint)5);
    });
    var hʗ5 = h;
    @try("ptr field q", [GoFunc("main.func7")] () => {
        fmt.Println(/* len(h.p.q) */ (nint)7, /* len(*h.p.q) */ (nint)7);
    });
    var phʗ1 = ph;
    @try("double", [GoFunc("main.func8")] () => {
        fmt.Println(/* len((*ph).a) */ (nint)4, /* len((**ph).a) */ (nint)4);
    });
    var eʗ1 = e;
    @try("embedded", [GoFunc("main.func9")] () => {
        fmt.Println(/* len(e.b) */ (nint)5);
    });
    var hsʗ1 = hs;
    @try("elem", [GoFunc("main.func10")] () => {
        fmt.Println(/* len(hs[0].a) */ (nint)4, /* len(hs[5].a) */ (nint)4);
    });
    @try("call", [GoFunc("main.func11")] () => {
        fmt.Println(len(calls().a));
    });
    @try("range call", [GoFunc("main.func12")] () => {
        foreach (var i in range(len(calls().a))) {
            fmt.Print(i, " ");
        }
        fmt.Println();
    });
    var hʗ6 = h;
    @try("range value", [GoFunc("main.func13")] () => {
        foreach (var (i, v) in range(hʗ6.a.ΔRangeSnapshot())) {
            fmt.Print(i, v, " ");
        }
        fmt.Println();
    });
    var hʗ7 = h;
    @try("slice", [GoFunc("main.func14")] () => {
        fmt.Println(len(hʗ7.s));
    });
    var hʗ8 = h;
    @try("elemread", [GoFunc("main.func15")] () => {
        fmt.Println(len(hʗ8.a[1..2]));
    });
    const nint c = /* len(hdr{}.a) */ 4;
    const nint c2 = /* len([3]int{}) */ 3;
    fmt.Println((nint)(c), (nint)(c2));
    array<nint> arr2 = new(4); /* len(h.a) */
    array<byte> bytes = new(32); /* unsafe.Sizeof(arr2) */
    fmt.Println(len(arr2), new main_local(new nint[5].array()), len(bytes));
    var x = Ꮡ(new hdr());
    x.a[2] = 5;
    fmt.Println(len(x.a), x.a, len(x.@in.b), len(x.a[1..3]));
    foreach (var i in range(len(x.a))) {
        x.a[i]++;
    }
    fmt.Println(x.a);
    var hʗ9 = h;
    var xʗ1 = x;
    @try("receiver", [GoFunc("main.func16")] () => {
        fmt.Println(hʗ9.length(), hʗ9.sum(), xʗ1.length(), xʗ1.sum());
    });
    var anʗ1 = an;
    var mpʗ1 = mp;
    var tabʗ1 = tab;
    @try("table", [GoFunc("main.func17")] () => {
        fmt.Println(/* len(tab[0]) */ (nint)3, /* len(mp["a"].a) */ (nint)4, /* len(an.(*hdr).a) */ (nint)4);
    });
    @try("slice to array", [GoFunc("main.func18")] () => {
        fmt.Println(/* len([2]int([]int(nil))) */ (nint)2);
    });
    fmt.Println(after(x, true, nil), after(nil, false, x));
    fmt.Println(after(nil, true, x), skip(nil), skip(x), first(ref (x).DerefOrNull()));
    var (gn, gf) = guarded(nil);
    var (xn, xf) = guarded(x);
    fmt.Println(gn, gf(), xn, xf(), either(nil), either(x));
    @try("first", [GoFunc("main.func19")] () => {
        fmt.Println(first(ref ((ж<hdr>)default).DerefOrNull()));
    });
    one(Ꮡ(new nint[]{}.array(9)), 40, unchecked((nint)(1099511627776L)));
    one(ж<array<nint>>.NilBoxOfDims(9L), 3, 5);
    behindCalls();
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static T two<T>(T a, T b) {
    b = b.ΔCopy();

    return b;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case nint: {
        return "int";
    }
    case int32: {
        return "int32";
    }}

    return "?";
}

partial struct count /*num:nint*/;

internal static partial void one(/*[9]*/ ж<array<nint>> p, nuint sh, nint big) { GoFrame ᒐ = default; try {
    nint x = /* len(p) */ 9;
    fmt.Printf("%T %v\n"u8, x, x);
    x = (/* len(p) */ (nint)9).Lsh(sh);
    fmt.Println(x, (/* len(p) */ (nint)9).Lsh(sh), /* len(p) */ 9 * big, -(/* len(p) */ (nint)9) * big, /* len(p) */ 9 * /* len(p) */ 9 * big);
    nint y = (/* len(p) */ (nint)9).Lsh(sh);
    nint z = unchecked((nint)(90000000000L));
    any a = (/* len(p) */ (nint)9);
    fmt.Println(y, z, kind(a), kind(/* len(p) */ (nint)9), kind(id(/* len(p) */ (nint)9)));
    fmt.Printf("%T %T %T\n"u8, /* len(p) */ (nint)9, id(/* len(p) */ (nint)9), two(/* len(p) */ (nint)9, big));
    var s = slice<any>([/* len(p) */ (nint)9, /* cap(p) */ (nint)9]);
    fmt.Println(kind(s[0]), kind(s[1]), max(/* len(p) */ (nint)9, big), min(/* len(p) */ (nint)9, big));
    var m = new map<any, nint>{[/* len(p) */ (nint)9] = 1};
    fmt.Println(m[(nint)9], ((count)/* len(p) */ 9) << sh, ((uint64)/* len(p) */ 9).Lsh(sh), (int8)/* len(p) */ 9, (~(/* len(p) */ (nint)9)).Lsh(sh), (float64)/* len(p) */ 9 / 2D);
    [GoFunc("one.func1")] nint f() => /* len(p) */ (nint)9;
    [GoFunc("one.func2")] any g() => /* len(p) */ (nint)9;
    fmt.Println(f().Lsh(sh), kind(g()), (nint)((/* len(p) */ (nint)9) / 2), (nint)((/* len(p) */ (nint)9) % 4), /* len(p) */ 9 == 9, AreEqual(a, (/* len(p) */ (nint)9)), AreEqual(a, ((any)big)));
    nint n = /* len(p) */ (nint)9;
    nint k = /* cap(p) */ (nint)9;
    n.LshAssign(sh);
    fmt.Println(n, k.Lsh(sh));
    var q = slice<nint>([(/* len(p) */ (nint)9) - 1, /* len(p) */ 9 - big]);
    fmt.Println(q, (uint32)((/* len(p) */ (nint)9).Lsh(sh)), ((/* len(p) */ (nint)9).Lsh(sh)).Rsh(sh));
    array<nint> arr = new(9); /* len(p) */
    fmt.Println(len(arr));
    switch ((/* len(p) */ (nint)9)) {
    case var ᴛ when ᴛ == 9: {
        fmt.Println("nine");
        break;
    }}

    for (nint i = /* len(p) */ 9; i > 7; i--) {
        fmt.Printf("%T "u8, i);
    }
    const nint c = /* len(p) * 2 */ 18;
    fmt.Println((nint)(c));
    var ch = new channel<any>(1);
    ch.ᐸꟷ(/* len(p) */ (nint)9);
    fmt.Println(kind(ᐸꟷ(ch)));
    defer(() => fmt.Printf("%T\n"u8, /* len(p) */ (nint)9), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
