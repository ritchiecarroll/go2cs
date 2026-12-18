namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct rctr {
    internal nint n;
}

internal static void Inc(this ref rctr r) { r.n++; }

internal static partial nint elems(this ж<rctr> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var g = new slice<incr>(2){[1] = new rctrжincr(Ꮡr)};
    g[1].Inc();
    var h = slice<slice<incr>>([[new rctrжincr(Ꮡr)]]);
    h[0][0].Inc();
    var m = new map<@string, incr>{["k"] = new rctrжincr(Ꮡr)};
    m["k"].Inc();
    var a = array<incr>([new rctrжincr(Ꮡr)]);
    a[0].Inc();
    return r.n;
}

internal static partial nint decls(this ж<rctr> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    incr x = new rctrжincr(Ꮡr);
    x.Inc();
    ж<rctr> y = Ꮡr;
    y.n++;
    ж<rctr> z = Ꮡr;
    z.n++;
    any w = Ꮡr.OrTypedNil();
    w._<ж<rctr>>().n++;
    return r.n;
}

internal partial struct holders_t /*dyn*/ {
    internal any v;
}

internal static nint holders(this ж<rctr> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var s = slice<any>([Ꮡr.OrTypedNil()]);
    s[0]._<ж<rctr>>().n++;
    var m = new map<@string, ж<rctr>>{["k"] = Ꮡr};
    m["k"].n++;
    var k = new map<ж<rctr>, nint>{[Ꮡr] = 1};
    foreach (var (p, _) in k) {
        p.n++;
    }
    var t = new holders_t(Ꮡr.OrTypedNil());
    t.v._<ж<rctr>>().n++;
    return r.n;
}

internal static void foldRecv() {
    var r = Ꮡ(new rctr());
    nint e = r.elems();
    nint d = r.decls();
    nint h = r.holders();
    fmt.Println("receiver held", e, d, h, r.n);
}

} // end main_package
