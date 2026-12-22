namespace go;

using fmt = fmt_package;
using lib = SealedRivalSignature.lib_package;
using SealedRivalSignature;

partial class main_package {

partial interface own {
    @string @do();
}

partial struct fewer {
    /*embed*/ public SealedRivalSignature.lib_package.Base Base;
}

internal static @string @do(this fewer _) { return "main do"; }

partial struct pointer {
    /*embed*/ public ж<SealedRivalSignature.lib_package.Noted> Noted;
}

internal static @string @do(this ref pointer _) { return "main pointer do"; }

partial struct memo {
    internal @string text;
}

partial struct swapped {
    /*embed*/ public ж<SealedRivalSignature.lib_package.Noted> Noted;
}

internal static @string @do(this swapped _, memo m) { return "main memo "u8 + m.text; }

partial struct alone {
}

internal static @string @do(this alone _, nint n) { return fmt.Sprint("alone ", n); }

partial struct plain {
    /*embed*/ public SealedRivalSignature.lib_package.Base Base;
}

internal static void @is(@string what, any v) {
    var (_, doer) = v._<lib.Doer>(ᐧ);
    var (_, noter) = v._<lib.Noter>(ᐧ);
    var (_, pair) = v._<lib.Pair>(ᐧ);
    var (_, mine) = v._<own>(ᐧ);
    fmt.Println(what, doer, noter, pair, mine);
}

internal static void main() {
    @is("fewer", new fewer(5));
    @is("*fewer", Ꮡ(new fewer(5)));
    @is("pointer", new pointer(Ꮡ(new lib.Noted(Name: "a"))));
    @is("*pointer", Ꮡ(new pointer(Ꮡ(new lib.Noted(Name: "a")))));
    @is("swapped", new swapped(Ꮡ(new lib.Noted(Name: "b"))));
    @is("alone", new alone());
    @is("plain", new plain(7));

    fmt.Println(new fewer(5).@do(), (Ꮡ(new pointer())).@do(), new swapped().@do(new memo("x")), new alone().@do(3));
    fmt.Println(lib.Call(new plain(7)), lib.Call((lib.Base)1), lib.CallNoter(new lib.NotedжNoter(Ꮡ(new lib.Noted(Name: "c")))));
}

} // end main_package
