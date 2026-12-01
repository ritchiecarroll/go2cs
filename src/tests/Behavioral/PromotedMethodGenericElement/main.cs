namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Base {
    internal nint k;
}

public static void Bump(this ref Base b) { b.k += 10; }
public static nint Val(this Base b) { return b.k; }

partial struct G<T> {
    /*embed*/ public Base Base;
    internal nint n;
    internal T t;
}

public static void Own<T>(this ref G<T> g) { g.n++; }

partial struct Inner {
    internal G<nint> f;
}
partial struct R {
    internal ж<Inner> p;
}
partial struct RV {
    internal G<nint> f;
}

internal static readonly ж<G<nint>> ᏑpkgG = new StaticBox<G<nint>>(new G<nint>(nil));
internal static ref G<nint> pkgG => ref ((StaticBox<G<nint>>)ᏑpkgG).ValueSlot;

internal static void main() {
    var r = new R(p: Ꮡ(new Inner(f: new G<nint>(n: 1))));
    r.p.Ꮡf.of(G<nint>.ᏑBase).Bump();
    fmt.Println("ptrfield", r.p.f.k);

    ᏑpkgG.of(G<nint>.ᏑBase).Bump();
    fmt.Println("pkgvar", pkgG.k);

    G<nint> g = new(nil);
    g.Base.Bump();
    fmt.Println("ident", g.k);

    var rv = new RV();
    rv.f.Base.Bump();
    fmt.Println("valuefield", rv.f.k);

    var s = slice<G<nint>>([new()]);
    s[0].Base.Bump();
    fmt.Println("slice", s[0].k);

    r.p.Ꮡf.Own();
    var evalᴛ1 = r.p.f.Val();
    fmt.Println("own", r.p.f.n, evalᴛ1);

    var pf = r.p.Ꮡf.Ꮡn;
    pf.Value += 5;
    fmt.Println("addr", r.p.f.n);
}

} // end main_package
