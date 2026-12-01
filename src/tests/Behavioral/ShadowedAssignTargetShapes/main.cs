namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct rec {
    internal nint n;
}


partial struct gᴛ1 /*dyn*/ {
    internal slice<rec> s;
}
internal static gᴛ1 g = new gᴛ1(s: new slice<rec>(2));

internal static void main() {
    var s = new slice<nint>(4);
    nint i = 0;
    var r = new slice<rec>(4);
    var ch = new channel<ж<rec>>(1);
    var outerRec = Ꮡ(new rec());
    var p = Ꮡ(new rec());
    nint n = 0;
    var pa = Ꮡ(new nint[]{}.array(4));
    var rp = Ꮡ(new rec());
    var rv = new rec();
    {
        var sΔ1 = new slice<nint>(4);
        nint iΔ1 = 1;
        var c = new channel<nint>(2);
        c.ᐸꟷ(10);
        c.ᐸꟷ(20);

        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out sΔ1[2]): {
            break;
        }}
        var cᴛ2 = c;
        switch (select(ᐸꟷ(cᴛ2, ꓸꓸꓸ))) {
        case 0 when cᴛ2.ꟷᐳ(out sΔ1[iΔ1]): {
            break;
        }}
        fmt.Println("select inner:", sΔ1, "i:", iΔ1);

        foreach (var (_, vᴛ1) in range(slice<nint>([7, 8]))) {
            sΔ1[iΔ1] = vᴛ1;

        }
        foreach (var (_, vᴛ2) in range(slice<nint>([9]))) {
            sΔ1[..4][3] = vᴛ2;

        }
        foreach (var iᴛ1 in range(len(slice<nint>([0, 0, 0])))) {
            sΔ1[0] = iᴛ1;
        }
        fmt.Println("range inner:", sΔ1);

        var rΔ1 = new slice<rec>(4);
        (Ꮡ(rΔ1, 0)).n = 1;
        (Ꮡ(rΔ1[..4], 3)).Value = new rec(5);
        (Ꮡ(rΔ1, 1)).n++;
        var chΔ1 = new channel<ж<rec>>(1);
        var inner = Ꮡ(new rec());
        chΔ1.ᐸꟷ(inner);
        (ᐸꟷ(chΔ1)).n = 2;
        var pΔ1 = Ꮡ(new rec());
        slice<ж<rec>>([pΔ1])[0].n = 3;
        fmt.Println("walk inner:", rΔ1, inner.n, pΔ1.n);

        nint nΔ1 = 2;
        (Ꮡ(rΔ1, nΔ1)).n = nΔ1;
        slice<ж<rec>>([Ꮡ(new rec(n: nΔ1))])[0].n = 1;
        g.s[iΔ1].n = 2;
        (sΔ1)[iΔ1] = 1;
        var paΔ1 = Ꮡ(new nint[]{}.array(4));
        (paΔ1.Value)[iΔ1] = 2;
        var rpΔ1 = Ꮡ(new rec());
        (rpΔ1.Value).n = 4;
        var rvΔ1 = new rec();
        (rvΔ1).n = 5;
        c.ᐸꟷ(30);
        var cᴛ3 = c;
        switch (select(ᐸꟷ(cᴛ3, ꓸꓸꓸ))) {
        case 0 when cᴛ3.ꟷᐳ(out (sΔ1)[iΔ1 + 2]): {
            break;
        }}
        foreach (var (_, vᴛ3) in range(slice<nint>([6]))) {
            (paΔ1.Value)[iΔ1 + 1] = vᴛ3;

        }
        fmt.Println("paren inner:", sΔ1, paΔ1.Value.Clone(), rpΔ1.n, rvΔ1.n, "field:", rΔ1[nΔ1].n, "g:", g.s);
    }
    ch.ᐸꟷ(outerRec);
    fmt.Println("select outer:", s, "i:", i);
    fmt.Println("walk outer:", r, (ᐸꟷ(ch)).n, p.n);
    fmt.Println("paren outer:", pa.Value.Clone(), rp.n, rv.n, n);
}

} // end main_package
