namespace go;

using fmt = fmt_package;
using donlib = DefinedTypeOwnNamePromotedField.donlib_package;
using DefinedTypeOwnNamePromotedField;

partial class main_package {

partial struct T3 {
    public nint Tag;
}

partial struct S3 {
    /*embed*/ public T3 T3;
}

partial struct Tag /*S3*/;

partial struct T5 {
    internal nint union;
}

partial struct S5 {
    /*embed*/ public T5 T5;
}

partial struct Δunion /*S5*/;

partial struct T6 {
    internal nint @file;
}

partial struct S6 {
    /*embed*/ public T6 T6;
}

partial struct @file /*S6*/;

partial struct N /*global::go.DefinedTypeOwnNamePromotedField.donlib_package.Outer*/;

partial struct S8 {
    public nint Lbl;
}

partial struct Lbl /*S8*/;

partial struct T7 {
    public nint Mark;
}

partial struct S7 {
    /*embed*/ public T7 T7;
}

partial struct Mark /*S7*/;

internal static nint Mark⁔(/*this*/ Mark m) { return m.T7.Mark * 10; }

internal static void main() {
    ref var t = ref heap(new Tag(), out var Ꮡt);
    t.ΔTag = 7;
    t.ΔTag++;
    var p = Ꮡt.of(Tag.ᏑΔTag);
    p.Value += 100;
    fmt.Println("same-package", t.ΔTag, t.T3.Tag);

    ref var u = ref heap(new Δunion(), out var Ꮡu);
    u.ΔΔunion = 3;
    var q = Ꮡu.of(main_package.Δunion.ᏑΔΔunion);
    q.Value *= 2;
    fmt.Println("renamed type", u.ΔΔunion, u.T5.union);

    ref var f = ref heap(new @file(), out var Ꮡf);
    f.ΔΔfile = 4;
    f.ΔΔfile += 1;
    var g = Ꮡf.of(@file.ᏑΔΔfile);
    g.Value *= 3;
    fmt.Println("keyword", f.ΔΔfile, f.T6.@file);

    ref var n = ref heap(new N(), out var Ꮡn);
    n.ΔN = 9;
    var r = Ꮡn.of(N.ᏑΔN);
    r.Value -= 1;
    fmt.Println("foreign", n.ΔN, n.Inner.N, n.Own);

    ref var l = ref heap(new Lbl(), out var Ꮡl);
    l.ΔLbl = 11;
    var w = Ꮡl.of(Lbl.ᏑΔLbl);
    w.Value += 1;
    fmt.Println("direct field", l.ΔLbl, ((S8)l).Lbl);

    Mark m = new(nil);
    m.T7.Mark = 5;
    fmt.Println("method shadows", m.Mark(), m.T7.Mark);
}

} // end main_package
