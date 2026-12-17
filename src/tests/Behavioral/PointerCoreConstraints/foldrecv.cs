namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct rctr {
    internal nint n;
}

internal static void Inc(this ref rctr r) { r.n++; }

internal static nint elems(this ref rctr r) {
    var g = new slice<incr>(2){[1] = new rctrжincr(r)};
    g[1].Inc();
    var h = slice<slice<incr>>([[new rctrжincr(r)]]);
    h[0][0].Inc();
    var m = new map<@string, incr>{["k"] = new rctrжincr(r)};
    m["k"].Inc();
    var a = array<incr>([new rctrжincr(r)]);
    a[0].Inc();
    return r.n;
}

internal static nint decls(this ref rctr r) {
    incr x = new rctrжincr(r);
    x.Inc();
    ж<rctr> y = r;
    y.n++;
    ж<rctr> z = r;
    z.n++;
    any w = r.OrTypedNil();
    w._<ж<rctr>>().n++;
    return r.n;
}

internal partial struct holders_t /*dyn*/ {
    internal any v;
}

internal static nint holders(this ref rctr r) {
    var s = slice<any>([r.OrTypedNil()]);
    s[0]._<ж<rctr>>().n++;
    var m = new map<@string, ж<rctr>>{["k"] = r};
    m["k"].n++;
    var k = new map<ж<rctr>, nint>{[r] = 1};
    foreach (var (p, _) in k) {
        p.n++;
    }
    var t = new holders_t(r.OrTypedNil());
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
