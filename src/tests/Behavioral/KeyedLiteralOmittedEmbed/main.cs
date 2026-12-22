namespace go;

using fmt = fmt_package;
using lib = KeyedLiteralOmittedEmbed.lib_package;
using KeyedLiteralOmittedEmbed;

partial class main_package {

partial struct inner {
    public array<nint> V = new(2);
}

partial struct embeds {
    /*embed*/ internal inner inner;
    public nint N;
}

partial struct deep {
    /*embed*/ internal embeds embeds;
    public nint M;
}

partial struct named {
    internal inner @in;
    public nint N;
}

partial struct direct {
    public array<nint> A = new(2);
    public nint N;
}

partial struct foreign {
    /*embed*/ public KeyedLiteralOmittedEmbed.lib_package.Inner Inner;
    public nint N;
}

partial struct gin<T> {
    public array<T> V = new(2);
}

partial struct gemb {
    /*embed*/ internal gin<nint> gin;
    public nint N;
}

partial struct gouter<T> {
    /*embed*/ internal gin<T> gin;
    public nint N;
}

partial struct pair /*[2]nint*/;

partial struct withPair {
    /*embed*/ internal pair pair;
    public nint N;
}

partial struct ptrEmbed {
    /*embed*/ internal ж<inner> inner;
    public nint N;
}

internal partial struct main_unnamed /*dyn*/ {
    /*embed*/ internal inner inner;
    public nint N;
}

internal static void main() {
    fmt.Println("embeds:", len(new embeds(N: 1).V), new embeds(N: 1).V);
    fmt.Println("deep:", len(new deep(M: 1).V), new deep(M: 1).V);
    fmt.Println("named:", len(new named(N: 1).@in.V));
    fmt.Println("direct:", len(new direct(N: 1).A));
    fmt.Println("positional:", len(new embeds(new inner(), 1).V));
    fmt.Println("foreign:", len(new foreign(N: 1).V), new foreign(N: 1).V);
    fmt.Println("generic:", len(new gemb(N: 1).V), new gemb(N: 1).V);
    fmt.Println("generic outer:", /* len(gouter[string]{N: 1}.V) */ (nint)2, new gouter<nint>(N: 1).V);
    fmt.Println("named array:", len(new withPair(N: 1).pair), new withPair(N: 1).pair);
    fmt.Println("pointer embed nil:", new ptrEmbed(N: 1).inner == nil);
    fmt.Println("another package's outer:", len(new lib.Outer(N: 1).V), new lib.Outer(N: 1).V);

    var @sealed = new lib.Sealed(N: 1);
    @sealed.Set(2, 7);
    fmt.Println("unexported embed through a method:", @sealed.Len(), @sealed.Array());

    var unnamed = new main_unnamed(N: 1);
    unnamed.V[1] = 3;
    fmt.Println("unnamed struct:", len(unnamed.V), unnamed.V);

    var x = new embeds(N: 1);
    var y = x.ΔClone();
    y.V[1] = 4;
    fmt.Println("copy then write:", x.V, y.V);

    x.V[0] = 7;
    fmt.Println("write to the literal's value:", x.V);

    var s = slice<embeds>([new(N: 1)]);
    s[0].V[0] = 5;
    fmt.Println("slice element:", s[0].V);

    var m = new map<nint, embeds>{[1] = new(N: 2)};
    fmt.Println("map value:", len(m[1].V));

    var p = Ꮡ(new embeds(N: 3));
    p.V[1] = 6;
    fmt.Println("pointer:", p.V);

    embeds z = new(nil);
    fmt.Println("var:", len(z.V));

    var passed = new embeds(inner: new inner(V: array<nint>([8, 9])), N: 1);
    fmt.Println("passed embed kept:", passed.V);
}

} // end main_package
