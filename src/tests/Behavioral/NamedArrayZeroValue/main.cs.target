namespace go;

using fmt = fmt_package;

partial class main_package {

/*[2][3]*/ partial struct nn /*[2]array<nint>*/;

partial struct wa {
    internal array<nint> a = new(3);
    internal nint n;
}
partial struct ns /*[2]wa*/;

partial struct nb /*[4]byte*/;

partial struct ni /*[3]nint*/;
partial struct no /*[2]ni*/;

partial struct np /*[3]ж<wa>*/;
/*[2][3]*/ partial struct npp /*[2]array<ж<wa>>*/;
partial struct npa /*[2]ж<array<nint>>*/;

partial struct cell<T> {
    internal array<nint> a = new(2);
    internal T v;
}
partial struct cells<T> /*[2]ж<cell<T>>*/;

partial struct ptrHolder {
    internal @string name;
    internal np p;
    internal npp pp;
}

partial struct box<T> {
    internal T v;
}

internal static T /*z*/ zero⁔<T>(/*this*/ ref box<T> b) {
    T z = builtin.GoZero<T>();

    return z;
}

partial struct holder {
    internal nn f;
    internal ns g;
}

internal static (nn r, ns s) namedResult() {
    nn r = default;
    ns s = default;

    return (r, s);
}

internal static void main() {
    nn d = default;
    ns sv = default;
    nb b = default;
    no o = default;
    fmt.Println("varNN:", len(d), len(d[0]), d);
    fmt.Println("varNS:", len(sv), len(sv[0].a), sv);
    fmt.Println("varNB:", len(b), b);
    fmt.Println("varNO:", len(o), len(o[0]), o);

    var pd = @new<nn>();
    var ps = @new<ns>();
    var pb = @new<nb>();
    var po = @new<no>();
    fmt.Println("newNN:", /* len(*pd) */ (nint)2, /* len((*pd)[0]) */ (nint)3, pd.Value);
    fmt.Println("newNS:", /* len(*ps) */ (nint)2, /* len((*ps)[0].a) */ (nint)3, ps.Value);
    fmt.Println("newNB:", /* len(*pb) */ (nint)4, pb.Value);
    fmt.Println("newNO:", /* len(*po) */ (nint)2, /* len((*po)[0]) */ (nint)3, po.Value);

    holder h = new();
    fmt.Println("fieldNN:", len(h.f), len(h.f[0]), h.f);
    fmt.Println("fieldNS:", len(h.g), len(h.g[0].a), h.g);

    var (rr, ss) = namedResult();
    fmt.Println("resNN:", len(rr), len(rr[0]), rr);
    fmt.Println("resNS:", len(ss), len(ss[0].a), ss);

    array<nn> aa = new(2);
    fmt.Println("arrNN:", len(aa), len(aa[0]), len(aa[0][0]), aa);

    var sl = GoReflect.WithElemDims(new slice<nn>(2), 2, 3);
    fmt.Println("sliceNN:", len(sl), /* len(sl[0]) */ (nint)2, /* len(sl[0][0]) */ (nint)3, sl.OrTypedNil(2L, 3L));
    var mp = GoReflect.WithMapElemDims(new map<nint, nn>(), 2, 3);
    var mv = mp[7].Clone();
    fmt.Println("mapNN:", len(mv), len(mv[0]), mv);

    d[1][2] = 9;
    sv[1].a[2] = 8;
    (pd.Value)[0][1] = 5;
    fmt.Println("writeNN:", d);
    fmt.Println("writeNS:", sv);
    fmt.Println("writePtrNN:", pd.Value);

    pointerElements();
}

internal static void pointerElements() {
    np p = default;
    p[1] = Ꮡ(new wa(n: 7));
    fmt.Println("ptr:", len(p), p[0] == nil, p[1].n, /* len(p[1].a) */ (nint)3, p[2] == nil, p == new np(new ж<wa>[3].array()));

    var pp = @new<npp>();
    (pp.Value)[1][2] = p[1];
    fmt.Println("ptrNested:", /* len(pp) */ (nint)2, /* len(pp[0]) */ (nint)3, pp.Value[0][0] == nil, pp.Value[1][2].n, pp.Value[1][2] == p[1]);

    npa pa = default;
    pa[0] = Ꮡ(array<nint>([1, 2, 3]));
    fmt.Println("ptrArray:", len(pa), pa[0].Value, pa[1] == nil);

    var h = new ptrHolder(name: "h");
    var copied = h.ΔClone();
    copied.p[0] = p[1];
    copied.pp[0][1] = p[1];
    fmt.Println("ptrField:", h.p[0] == nil, copied.p[0].n, h.pp[0][1] == nil, copied.pp[0][1].n);

    box<np> b = new();
    b.v[2] = p[1];
    var z = b.zero();
    fmt.Println("ptrArgument:", b.v[0] == nil, b.v[2].n, len(z), z[2] == nil);

    cells<@string> c = default;
    c[1] = Ꮡ(new cell<@string>(v: "x"));
    fmt.Println("ptrGeneric:", len(c), c[0] == nil, c[1].v, /* len(c[1].a) */ (nint)2);
}

} // end main_package
