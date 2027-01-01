namespace go;

using lib = CrossPackageInterfaceDepth.lib_package;
using fmt = fmt_package;
using CrossPackageInterfaceDepth;
using ꓸꓸꓸlibꓸNamer = variadic<CrossPackageInterfaceDepth.lib_package.Namer>;

partial class main_package {

partial interface local {
    @string Name();
}

partial struct word /*@string*/;

internal static @string Name(this word w) { return (@string)w; }

partial struct counted {
    internal nint calls;
}

internal static @string Name(this ref counted c) {
    c.calls++;
    return fmt.Sprint("counted ", c.calls);
}

partial struct below {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.One One;
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Namer Namer;
}
partial struct above {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Namer Namer;
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.One One;
}
partial struct belowLocal {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.One One;
    /*embed*/ internal local local;
}
partial struct aboveLocal {
    /*embed*/ internal local local;
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.One One;
}

partial struct twoBelow {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Two Two;
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Namer Namer;
}
partial struct hiddenBelow {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Hidden Hidden;
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Namer Namer;
}
partial struct pointerBelow {
    /*embed*/ public ж<CrossPackageInterfaceDepth.lib_package.One> One;
    /*embed*/ internal local local;
}

partial struct besideWord {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.One One;
    /*embed*/ internal word word;
}
partial struct besideCounted {
    /*embed*/ public CrossPackageInterfaceDepth.lib_package.Two Two;
    /*embed*/ internal counted counted;
}

partial struct outer {
    /*embed*/ internal below below;
}

// Go method set entry for the promoted 'Namer.Name()' - selected through an interface embedded
// below a struct embed of outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Name(this outer recvᴛ) => recvᴛ.Namer.Name();

internal static partial void show(@string name, params ꓸꓸꓸlibꓸNamer valuesʗp) {
    var values = valuesʗp.sslice();

    foreach (var (_, each) in range(values)) {
        fmt.Print(name, ": ", each.Name(), ", ", lib.Call(each), ", ", lib.Ask(each), ", ", lib_Namerᴠlocal.ᐧFrom(each).Name(), "\n");
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string deepˢ = "deep"u8;
private static readonly @string nearˢ = "near"u8;
private static readonly @string changedˢ = "changed"u8;
private static readonly @string changedDeepˢ = "changed deep"u8;

internal static partial void main() {
    ref var deep = ref heap<lib.One>(out var Ꮡdeep);
    deep = new lib.One(Namer: ((lib.Fixed)(@string)deepˢ));
    lib.Fixed near = (lib.Fixed)(@string)nearˢ;
    ref var b = ref heap<below>(new below(deep, near), out var Ꮡb);
    show("below", b, new belowжNamer(Ꮡb));
    ref var a = ref heap<above>(new above(near, deep), out var Ꮡa);
    show("above", a, new aboveжNamer(Ꮡa));
    ref var bl = ref heap<belowLocal>(new belowLocal(deep, new lib_Fixedᴠlocal(near)), out var Ꮡbl);
    show("belowLocal", bl, new belowLocalжNamer(Ꮡbl));
    ref var al = ref heap<aboveLocal>(new aboveLocal(new lib_Fixedᴠlocal(near), deep), out var Ꮡal);
    show("aboveLocal", al, new aboveLocalжNamer(Ꮡal));
    ref var t = ref heap<twoBelow>(new twoBelow(new lib.Two(One: deep), near), out var Ꮡt);
    show("twoBelow", t, new twoBelowжNamer(Ꮡt));
    ref var h = ref heap<hiddenBelow>(new hiddenBelow(lib.NewHidden("deep"), near), out var Ꮡh);
    show("hiddenBelow", h, new hiddenBelowжNamer(Ꮡh));
    ref var p = ref heap<pointerBelow>(new pointerBelow(Ꮡdeep, new lib_Fixedᴠlocal(near)), out var Ꮡp);
    show("pointerBelow", p, new pointerBelowжNamer(Ꮡp));
    ref var w = ref heap<besideWord>(new besideWord(deep, (@string)"word"), out var Ꮡw);
    show("besideWord", w, new besideWordжNamer(Ꮡw));
    ref var c = ref heap<besideCounted>(new besideCounted(new lib.Two(One: deep), new counted()), out var Ꮡc);
    show("besideCounted", new besideCountedжNamer(Ꮡc));
    ref var o = ref heap<outer>(new outer(b), out var Ꮡo);
    show("outer", o, new outerжNamer(Ꮡo));
    fmt.Println(b.Namer.Name(), (~(Ꮡb)).Namer.Name(), a.Namer.Name(), t.Namer.Name(), h.Namer.Name(), w.Name(), Ꮡc.of(besideCounted.Ꮡcounted).Name(), o.Name());

    var n = ((lib.Namer)new belowжNamer(Ꮡb));
    (b.Namer, b.One.Namer) = (((lib.Fixed)(@string)changedˢ), ((lib.Fixed)(@string)changedDeepˢ));
    fmt.Println(n.Name(), b.One.Namer.Name());
}

} // end main_package
