namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using dtpflib = DefinedTypePointerFields.dtpflib_package;
using DefinedTypePointerFields;

partial class main_package {

partial struct info {
    internal @string name;
}

partial struct s {
    internal nint x;
    internal ж<info> p;
}

partial struct d /*s*/;

partial struct e /*d*/;

partial struct g<T> {
    internal T v;
    internal ж<nint> n;
}

partial struct gd /*g<@string>*/;

partial struct gp<T> /*g<T>*/;

partial struct ld /*global::go.DefinedTypePointerFields.dtpflib_package.S*/;

internal static void main() {
    ref var sv = ref heap<s>(new s(x: 1), out var Ꮡsv);
    var pd = Ꮡsv.Reinterpret<s, d>();
    pd.x += 10;
    pd.p = Ꮡ(new info("i"));
    fmt.Println("d", sv.x, sv.p.name, pd.x, pd.p.name);

    var px = pd.of(d.Ꮡx);
    px.Value *= 2;
    fmt.Println("d address", sv.x, pd.x);

    var pe = Ꮡsv.Reinterpret<s, e>();
    pe.x *= 3;
    fmt.Println("e", sv.x, pe.x, pe.p.name);

    ref var gv = ref heap<g<@string>>(new g<@string>(v: "g"), out var Ꮡgv);
    var pg = Ꮡgv.Reinterpret<g<@string>, gd>();
    pg.v += "!"u8;
    fmt.Println("gd", gv.v, pg.v);

    ref var iv = ref heap<g<nint>>(new g<nint>(v: 4), out var Ꮡiv);
    var pi = Ꮡiv.Reinterpret<g<nint>, gp<nint>>();
    pi.v *= 10;
    fmt.Println("gp", iv.v, pi.v);

    ref var lv = ref heap<dtpflib.S>(new dtpflib.S(X: 5), out var Ꮡlv);
    var pf = Ꮡlv.Reinterpret<dtpflib.S, dtpflib.D>();
    pf.X++;
    fmt.Println("foreign", lv.X, pf.X);

    var pl = Ꮡlv.Reinterpret<dtpflib.S, ld>();
    pl.X *= 7;
    fmt.Println("local over foreign", lv.X, pl.X);
}

} // end main_package
