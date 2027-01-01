namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface incr {
    nint Inc();
}

partial struct ctr {
    internal nint n;
}

internal static nint Inc(this ref ctr c) {
    c.n++;
    return c.n;
}

internal static map<incr, @string> asKey(this ж<ctr> Ꮡc) { return new map<incr, @string>{[new ctrжincr(Ꮡc)] = "key"}; }
internal static map<@string, incr> asVal(this ж<ctr> Ꮡc) { return new map<@string, incr>{["v"] = new ctrжincr(Ꮡc)}; }
internal static map<incr, incr> asBoth(this ж<ctr> Ꮡc) { return new map<incr, incr>{[new ctrжincr(Ꮡc)] = new ctrжincr(Ꮡc)}; }
internal static map<incr, @string> paramKey(ж<ctr> p) { return new map<incr, @string>{[new ctrжincr(p)] = "param"}; }
internal static map<incr, incr> paramBoth(ж<ctr> p) { return new map<incr, incr>{[new ctrжincr(p)] = new ctrжincr(p)}; }
internal static map<any, nint> anyKey(ж<ctr> p) { return new map<any, nint>{[p.OrTypedNil()] = 7}; }

internal static slice<incr> sliceOf(this ж<ctr> Ꮡc) { return [new ctrжincr(Ꮡc)]; }
internal static slice<incr> indexed(this ж<ctr> Ꮡc) { return new slice<incr>(2){[1] = new ctrжincr(Ꮡc)}; }

internal static nint look(this ж<ctr> Ꮡc, map<incr, nint> m) { return m[new ctrжincr(Ꮡc)]; }
internal static void store(this ж<ctr> Ꮡc, map<incr, nint> m) { m[new ctrжincr(Ꮡc)] = 9; }

internal static bool has(this ж<ctr> Ꮡc, map<incr, nint> m) {
    var (_, ok) = m[new ctrжincr(Ꮡc), ꟷ];
    return ok;
}

internal static void drop(this ж<ctr> Ꮡc, map<incr, nint> m) { delete(m, new ctrжincr(Ꮡc)); }
internal static nint lookAny(this ж<ctr> Ꮡc, map<any, nint> m) { return m[Ꮡc.OrTypedNil()]; }
internal static void storeAny(this ж<ctr> Ꮡc, map<any, nint> m) { m[Ꮡc.OrTypedNil()] = 8; }

internal static map<incr, nint> copyKey(this ж<ctr> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    ref var d = ref heap<ctr>(c, out var Ꮡd);
    return new map<incr, nint>{[new ctrжincr(Ꮡd)] = 1, [new ctrжincr(Ꮡc)] = 2};
}

internal static nint lookP(map<incr, nint> m, ж<ctr> p) { return m[new ctrжincr(p)]; }

internal static (nint before, nint inner) shadowed(this ж<ctr> Ꮡc, map<incr, nint> m) {
    nint before = default;
    nint inner = default;

    before = m[new ctrжincr(Ꮡc)];
    {
        var cΔ1 = Ꮡ(new ctr(n: 40));
        m[new ctrжincr(cΔ1)] = 41;
        inner = m[new ctrжincr(cΔ1)];
    }
    return (before, inner);
}

internal static void indexes() {
    var c = Ꮡ(new ctr());
    var (m, a) = (new map<incr, nint>{}, new map<any, nint>{});
    c.store(m);
    c.storeAny(a);
    fmt.Println(c.look(m), c.has(m), lookP(m, c), c.lookAny(a), len(c.copyKey()), c.copyKey()[new ctrжincr(c)]);
    var (before, inner) = c.shadowed(m);
    fmt.Println(before, inner, len(m));
    c.drop(m);
    fmt.Println(c.has(m), len(m));
}

internal static partial void literals() {
    var c = Ꮡ(new ctr());
    foreach (var (k, v) in c.asKey()) {
        fmt.Println(k.Inc(), v);
    }
    fmt.Println(c.asVal()["v"].Inc(), c.n);
    foreach (var (k, v) in c.asBoth()) {
        fmt.Println(k.Inc(), v.Inc(), AreEqual(k, v));
    }
    foreach (var (k, v) in paramKey(c)) {
        fmt.Println(k.Inc(), v);
    }
    foreach (var (k, v) in paramBoth(c)) {
        fmt.Println(k.Inc(), v.Inc(), AreEqual(k, v));
    }
    fmt.Println(anyKey(c)[c.OrTypedNil()], c.n);
    fmt.Println(c.sliceOf()[0].Inc(), c.indexed()[1].Inc());
}

internal static void main() {
    indexes();
    literals();
}

} // end main_package
