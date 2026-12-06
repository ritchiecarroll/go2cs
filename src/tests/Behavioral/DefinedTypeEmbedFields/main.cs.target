namespace go;

using fmt = fmt_package;
using dteflib = global::go.go.dteflib_package;
using global::go.go;

partial class main_package {

partial struct Pair {
    public nint A, B;
}

partial struct Swapped /*Pair*/;

partial struct Again /*Swapped*/;

partial struct Box<T> {
    public T V;
}

partial struct IntBox /*Box<nint>*/;

partial struct GBox<T> /*Box<T>*/;

partial struct direct {
    /*embed*/ public Pair Pair;
    public @string Name;
}

partial struct holder {
    /*embed*/ public Swapped Swapped;
    public @string Name;
}

partial struct pholder {
    /*embed*/ public ж<Swapped> Swapped;
    public @string Name;
}

partial struct again {
    /*embed*/ public Again Again;
}

partial struct ibox {
    /*embed*/ public IntBox IntBox;
}

partial struct gbox {
    /*embed*/ public GBox<@string> GBox;
}

partial struct deeper {
    /*embed*/ internal holder holder;
}

partial struct both {
    /*embed*/ public Pair Pair;
    /*embed*/ public Swapped Swapped;
    public @string Name;
}

partial struct foreign {
    /*embed*/ public global::go.go.dteflib_package.Swapped Swapped;
    public @string Name;
}

partial struct pforeign {
    /*embed*/ public ж<global::go.go.dteflib_package.Swapped> Swapped;
}

internal static void main() {
    var d = new direct(new Pair(1, 2), "d");
    d.A = 10;
    fmt.Println("direct", d.A, d.B);

    ref var h = ref heap<holder>(new holder(new Swapped(new Pair(3, 4)), "h"), out var Ꮡh);
    h.A += 30;
    h.B = 40;
    fmt.Println("holder", h.A, h.B, h.Name, h.Swapped.A);

    var p = new pholder(Ꮡ(new Swapped(new Pair(5, 6))), "p");
    p.A = 50;
    fmt.Println("pholder", p.A, p.B, (~p.Swapped).A);

    var a = new again(new Again(new Pair(7, 8)));
    a.B = 80;
    fmt.Println("again", a.A, a.B);

    var ib = new ibox(new IntBox(new Box<nint>(9)));
    ib.V *= 10;
    var gb = new gbox(new GBox<@string>(new Box<@string>("nine")));
    gb.V += "!"u8;
    fmt.Println("boxes", ib.V, gb.V);

    var dp = new deeper(new holder(new Swapped(new Pair(11, 12)), "deep"));
    dp.B++;
    fmt.Println("deeper", dp.A, dp.B, dp.Name);

    var b = new both(new Pair(13, 14), new Swapped(new Pair(15, 16)), "both");
    fmt.Println("both", b.Name, b.Pair.A, b.Swapped.A);

    var q = Ꮡh.of(holder.ᏑA);
    q.Value = 99;
    fmt.Println("address", h.A, h.Swapped.A);

    var f = new foreign(new dteflib.Swapped(new dteflib.Pair(A: 17, B: 18)), "f");
    f.A = 170;
    f.Swapped.Swap();
    fmt.Println("foreign", f.A, f.B, f.Name);

    var pf = new pforeign(Ꮡ(new dteflib.Swapped(new dteflib.Pair(A: 19, B: 20))));
    pf.B = 200;
    var r = Ꮡ(pf).of(pforeign.ᏑA);
    r.Value = 190;
    fmt.Println("pforeign", pf.A, pf.B);
}

} // end main_package
