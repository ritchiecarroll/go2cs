namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct inner {
    internal nint v;
}

internal static void Set(this ref inner i, nint v) { i.v = v; }

partial struct @base {
    /*embed*/ internal inner inner;
}

partial struct defined /*@base*/;

// Go method set entry for 'defined.Set()', which base promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Set(this ref defined recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<defined, @base>(ref recvᴛ).inner.Set(v);

partial struct gbase<T> {
    /*embed*/ internal inner inner;
    internal T t;
}

partial struct gdefined<T> /*gbase<T>*/;

internal static void main() {
    defined d = new(nil);
    d.v = 30;
    d.inner.Set(31);
    fmt.Println("call:", d.v);

    ref var m = ref heap(new defined(), out var Ꮡm);
    var f = Ꮡm.of(defined.Ꮡinner).Set;
    f(41);
    fmt.Println("method value:", m.v);

    ref var g = ref heap(new gdefined<@string>(), out var Ꮡg);
    [GoFunc("main.func1")] void w1(nint v) {
        Ꮡg.of(gdefined<@string>.Ꮡinner).Set(v);
    }
    w1(42);
    fmt.Println("func literal:", g.v);
    var w2 = Ꮡg.of(gdefined<@string>.Ꮡinner).Set;
    w2(43);
    fmt.Println("field method value:", g.v);
}

} // end main_package
