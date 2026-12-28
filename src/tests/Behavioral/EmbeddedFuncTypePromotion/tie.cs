namespace go;

using fmt = fmt_package;
using fnlib = EmbeddedFuncTypePromotion.fnlib_package;
using EmbeddedFuncTypePromotion;

partial class main_package {

partial struct local {
}

internal static @string Name(this local _) { return "local"; }

partial struct both {
    /*embed*/ internal local local;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct both2 {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
    /*embed*/ internal local local;
}

partial struct bothG {
    /*embed*/ internal local local;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.NamedOf<nint> NamedOf;
}

partial struct bothMap {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.NamedMap NamedMap;
}

partial struct one {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct under {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Deep Deep;
    /*embed*/ internal local local;
}

partial struct wrapFunc {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct wrapLocal {
    /*embed*/ internal local local;
}

partial struct funcFirst {
    /*embed*/ internal wrapLocal wrapLocal;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct localFirst {
    /*embed*/ internal wrapFunc wrapFunc;
    /*embed*/ internal local local;
}

partial struct deepTie {
    /*embed*/ internal wrapLocal wrapLocal;
    /*embed*/ internal wrapFunc wrapFunc;
}

partial struct hasName {
    public @string Name;
}

partial struct fieldTie {
    /*embed*/ internal hasName hasName;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct fieldDeeper {
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
    /*embed*/ internal inner inner;
}

partial struct inner {
    /*embed*/ internal hasName hasName;
}

partial struct ptrTie {
    /*embed*/ internal ж<local> local;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

partial struct own {
    /*embed*/ internal local local;
    /*embed*/ public EmbeddedFuncTypePromotion.fnlib_package.Named Named;
}

internal static @string Name(this own _) { return "own"; }

partial interface tieNamer {
    @string Name();
}

internal static partial void ask(any v) {
    var (n, ok) = v._<tieNamer>(ᐧ);
    fmt.Printf("%T %t"u8, v, ok);
    if (ok) {
        fmt.Print(" ", n.Name());
    }
    fmt.Println();
}

internal static void ties() {
    ask(new both());
    ask(Ꮡ(new both()));
    ask(new both2());
    ask(new bothG());
    ask(Ꮡ(new bothG()));
    ask(new bothMap());
    ask(new one());
    ask(Ꮡ(new one()));
    ask(new under());
    ask(new own());
    ask(new funcFirst());
    ask(new localFirst());
    ask(new deepTie());
    ask(new fieldTie());
    ask(Ꮡ(new fieldDeeper()));
    ask(new ptrTie(local: Ꮡ(new local())));
    fmt.Println(new funcFirst().Named.Name(), new localFirst().Name(), new fieldDeeper().Named.Name(), new both().local.Name(), new both().Named.Name());
}

} // end main_package
