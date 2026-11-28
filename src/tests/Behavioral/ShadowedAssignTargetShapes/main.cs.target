namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct rec {
    internal nint n;
}

internal static void main() {
    var s = new slice<nint>(4);
    nint i = 0;
    var r = new slice<rec>(4);
    var ch = new channel<ж<rec>>(1);
    var outerRec = Ꮡ(new rec());
    var p = Ꮡ(new rec());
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
    }
    ch.ᐸꟷ(outerRec);
    fmt.Println("select outer:", s, "i:", i);
    fmt.Println("walk outer:", r, (ᐸꟷ(ch)).n, p.n);
}

} // end main_package
