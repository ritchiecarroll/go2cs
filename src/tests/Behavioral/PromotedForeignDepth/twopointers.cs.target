namespace go;

using fmt = fmt_package;
using strings = strings_package;
using lib = PromotedForeignDepth.lib_package;
using PromotedForeignDepth;

partial class main_package {

partial struct naming {
    internal nint n;
}

internal static @string Label(this ref naming n) { return "naming"; }

partial struct holdsDirect {
    /*embed*/ public PromotedForeignDepth.lib_package.Direct Direct;
}
partial struct holdsHolder {
    /*embed*/ internal holdsDirect holdsDirect;
}
partial struct holdsPointer {
    /*embed*/ public ж<PromotedForeignDepth.lib_package.Other> Other;
}

partial struct pointersFirst {
    /*embed*/ internal ж<naming> naming;
    /*embed*/ internal ж<holdsDirect> holdsDirect;
    /*embed*/ public strings_package.Reader Reader;
}
partial struct valueFirst {
    /*embed*/ public strings_package.Reader Reader;
    /*embed*/ internal ж<holdsDirect> holdsDirect;
    /*embed*/ internal ж<naming> naming;
}
partial struct deeperPointer {
    /*embed*/ internal ж<naming> naming;
    /*embed*/ public strings_package.Reader Reader;
    /*embed*/ internal ж<holdsHolder> holdsHolder;
}
partial struct throughPointer {
    /*embed*/ internal ж<holdsPointer> holdsPointer;
    /*embed*/ public strings_package.Reader Reader;
    /*embed*/ internal ж<naming> naming;
}
partial struct nearerValue {
    /*embed*/ internal ж<holdsHolder> holdsHolder;
    /*embed*/ public PromotedForeignDepth.lib_package.Direct Direct;
    /*embed*/ internal ж<naming> naming;
}
partial struct nearerPointer {
    /*embed*/ internal ж<holdsDirect> holdsDirect;
    /*embed*/ public PromotedForeignDepth.lib_package.Near Near;
    /*embed*/ internal ж<naming> naming;
}
partial struct bothPointers {
    /*embed*/ internal ж<holdsHolder> holdsHolder;
    /*embed*/ internal ж<holdsPointer> holdsPointer;
    /*embed*/ public strings_package.Reader Reader;
}

internal partial interface twoPointers_type /*dyn*/ {
    @string Label();
}

internal static partial void twoPointers() {
    var direct = Ꮡ(new holdsDirect());
    var holder = Ꮡ(new holdsHolder());
    var pointer = Ꮡ(new holdsPointer(Ꮡ(new lib.Other())));
    var n = Ꮡ(new naming());
    ref var a = ref heap<pointersFirst>(out var Ꮡa);
    a = new pointersFirst(naming: n, holdsDirect: direct);
    ref var b = ref heap<valueFirst>(out var Ꮡb);
    b = new valueFirst(naming: n, holdsDirect: direct);
    ref var c = ref heap<deeperPointer>(out var Ꮡc);
    c = new deeperPointer(naming: n, holdsHolder: holder);
    ref var d = ref heap<throughPointer>(out var Ꮡd);
    d = new throughPointer(naming: n, holdsPointer: pointer);
    ref var e = ref heap<nearerValue>(out var Ꮡe);
    e = new nearerValue(naming: n, holdsHolder: holder);
    ref var f = ref heap<nearerPointer>(out var Ꮡf);
    f = new nearerPointer(naming: n, holdsDirect: direct);
    ref var g = ref heap<bothPointers>(new bothPointers(holdsHolder: holder, holdsPointer: pointer), out var Ꮡg);

    foreach (var (_, v) in range(slice<lib.Decoder>([a, new pointersFirstжDecoder(Ꮡa), b, new valueFirstжDecoder(Ꮡb), c, new deeperPointerжDecoder(Ꮡc), d, new throughPointerжDecoder(Ꮡd), e, new nearerValueжDecoder(Ꮡe), f, new nearerPointerжDecoder(Ꮡf), g, new bothPointersжDecoder(Ꮡg)]))) {
        fmt.Printf("%T %s\n"u8, v, v.Decode());
    }

    fmt.Println(a.holdsDirect.Value.Direct.Decode(), b.holdsDirect.Value.Direct.Decode(), c.holdsHolder.Value.holdsDirect.Direct.Decode(), d.holdsPointer.Value.Other.Value.Decode(), e.Direct.Decode(), f.holdsDirect.Value.Direct.Decode(), g.holdsPointer.Value.Other.Value.Decode());

    foreach (var (_, v) in range(slice<any>([a, Ꮡb, c, Ꮡd, e, Ꮡf, g]))) {
        var (_, decodes) = v._<lib.Decoder>(ᐧ);
        var (l, labels) = v._<twoPointers_type>(ᐧ);
        fmt.Print(decodes, labels, " ");
        if (labels) {
            fmt.Print(l.Label(), " ");
        }
    }
    fmt.Println();
}

} // end main_package
