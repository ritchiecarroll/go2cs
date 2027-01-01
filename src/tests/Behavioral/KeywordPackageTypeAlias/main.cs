namespace go;

using fmt = fmt_package;
using @in = KeywordPackageTypeAlias.in_package;
using KeywordPackageTypeAlias;

partial class main_package {

partial struct W {
    /*embed*/ public KeywordPackageTypeAlias.in_package.C C;
    internal @inꓸA a;
}

internal static @inꓸB f(@inꓸA a) { return new @inꓸB(Y: a.X + 1); }

internal static partial void main() {
    ref var a = ref heap<@inꓸA>(new @inꓸA(X: 3, S: ["s"]), out var Ꮡa);
    var w = new W(@in.Of(f(a)), @in.Mk());
    ж<@inꓸA> p = Ꮡa;
    p.Value.X++;
    var (h, k) = mk();
    var evalᴛ1 = h.f(1);
    var evalᴛ2 = h.i.Kind();
    fmt.Println(h.any, evalᴛ1, h.m, h.k, h.e.N, evalᴛ2, k);
    var ch = new channel<@inꓸA>(1);
    ch.ᐸꟷ(a);
    var ᴛ1 = new @inꓸB(Y: 1);
    var (i, n) = use(ch, ref ᴛ1, [GoFunc("main.func1")] (@inꓸA _) => new in_EᴠIᴛ1(new @in.E()));
    fmt.Println(i.Kind(), n);
    fmt.Println(a, w, slice<@inꓸA>([a]), new map<@string, @inꓸB>{["k"] = new(Y: 2)}, a.X == 4);
}

} // end main_package
