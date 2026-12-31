namespace go.SealedInterfaceHiddenField;

using fmt = fmt_package;
using lib = go.SealedInterfaceHiddenField.generic.lib_package;
using go.SealedInterfaceHiddenField.generic;

partial class generic_package {

partial struct U {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Box<nint> Box;
}
partial struct PU {
    /*embed*/ public ж<go.SealedInterfaceHiddenField.generic.lib_package.Box<@string>> Box;
}
partial struct GU<T> {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Box<T> Box;
    internal nint n;
}
partial struct H {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Hid<@string, nint> Hid;
}
partial struct D {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Deep<@string> Deep;
}
partial struct P {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Pair<@string, slice<nint>> Pair;
}
public partial struct own {
    internal nint x;
}
partial struct O {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Box<own> Box;
}
partial struct R {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Box<nint> Box;
}

internal static nint g⁔(/*this*/ R _) { return -1; }

partial struct GH<T> {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Hol<T> Hol;
}
partial struct GP<A, B> {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Pair<A, slice<B>> Pair;
}
partial struct GF<T> {
    /*embed*/ public go.SealedInterfaceHiddenField.generic.lib_package.Box<bool> Box;
    internal T t;
}

internal static (@string, T) viaT<T>(T a, T b) {
    var g = Ꮡ(new GU<T>(new lib.Box<T>(V: a.ΔCopy()), 1));
    return (lib.Run<T>(new GUжJ<T>(g), b), g.V.ΔCopy());
}

internal static partial void more() {
    var (ᴛ1, ᴛ2) = viaT((@string)"a", (@string)"b");
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(lib.Run<@string>(new GUжJ<@string>(Ꮡ(new GU<@string>(new lib.Box<@string>(V: "q"), 1))), (@string)"r"));
    fmt.Println(lib.Get<nint>(new GH<nint>(lib.NewHol<nint>(8))), lib.Get<nint>(new GHжG<nint>(Ꮡ(new GH<nint>(lib.NewHol<nint>(9))))));
    var f = lib.Get<Func<@string, (slice<nint>, bool)>>(new GPжG<@string, nint>(Ꮡ(new GP<@string, nint>(new lib.Pair<@string, slice<nint>>(ΔK: "k", ΔV: [1])))));
    var (ᴛ3, ᴛ4) = f("j");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(lib.Get<bool>(new GFжG<bool>(Ꮡ(new GF<bool>(new lib.Box<bool>(V: true), false)))), lib.Get<bool>(new GFжG<nint>(Ꮡ(new GF<nint>(new lib.Box<bool>(V: true), 1)))));
    fmt.Println(lib.Get<bool>(new GF<@string>(new lib.Box<bool>(V: true), "")));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string deepˢ = "deep"u8;

public static partial void Run() {
    more();
    var u = Ꮡ(new U(new lib.Box<nint>(V: 3)));
    fmt.Println(lib.Run<nint>(new UжJ(u), 7), u.V);
    fmt.Println(lib.Get<nint>(new UжG(u)), lib.Get<nint>(u.Value));
    var p = new PU(Ꮡ(new lib.Box<@string>(V: "s")));
    fmt.Println(lib.Run<@string>(p, (@string)"t"), p.V);
    var g = Ꮡ(new GU<bool>(new lib.Box<bool>(V: true), 1));
    fmt.Println(lib.Run<bool>(new GUжJ<bool>(g), false), g.V);
    fmt.Println(lib.Get<nint>(new H(lib.NewHid<@string, nint>((@string)"a", 9))), lib.Get<@string>(new D(lib.NewDeep<@string>(deepˢ))));
    var f = lib.Get<Func<@string, (slice<nint>, bool)>>(new P(new lib.Pair<@string, slice<nint>>(ΔK: "k", ΔV: [1])));
    var (ᴛ5, ᴛ6) = f("k");
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(lib.Get<own>(new O(new lib.Box<own>(V: new own(4)))));
    var r = new R(new lib.Box<nint>(V: 5));
    fmt.Println(lib.Get<nint>(r), r.g(), lib.GetX<nint, UжGᴾ>(u), lib.GetX<nint, R>(r));
}

} // end generic_package
