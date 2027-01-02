namespace go;

using fmt = fmt_package;
using lib = TypeParamKeywordNames.lib_package;
using TypeParamKeywordNames;

partial class main_package {

partial struct Δnot {
    internal nint x;
}

partial struct holder {
    /*embed*/ public TypeParamKeywordNames.lib_package.Δnot<nint> Not;
    /*embed*/ public ж<TypeParamKeywordNames.lib_package.Δclosed<@string>> Closed;
    internal libꓸFrom from;
    internal slice<lib.Δnint<rune>> list;
}

partial interface getter {
    nint Get();
}

internal static partial void words() {
    var h = new holder(new lib.Δnot<nint>(V: 4), Ꮡ(new lib.Δclosed<@string>(V: "c")), new libꓸFrom(N: 2), [new(V: 'x')]);
    h.Set((@string)"d");
    var evalᴛ1 = h.Not.Get();
    var evalᴛ2 = h.from.Next();
    var evalᴛ3 = ((getter)h).Get();
    fmt.Println(evalᴛ1, h.Closed.V, evalᴛ2, h.list, new Δnot(3), evalᴛ3, new libꓸNotInt(V: 6));
    ref var first = ref heap<lib.Δfrom>(lib.Froms()[0], out var Ꮡfirst);
    func([GoFunc("words.func1")] () => {
        Ꮡfirst.Value.N += 5;
    })();
    ref var r = ref heap<lib.Δrune>(lib.Runes()["a"], out var Ꮡr);
    var p = Ꮡr;
    p.N++;
    var (n, f) = lib.Pair();
    fmt.Println(first.Next(), r.Do(), n.Get(), f.Next(), append(lib.Froms(), new libꓸFrom(N: 7)), new libꓸRune(N: 8));
    [GoFunc("words.func2")] lib.Δnot<@string> /*n*/ pick() {
        lib.Δnot<@string> nΔ1 = default;
        nΔ1.V = "p";
        return nΔ1;
    }
    var ch = new channel<lib.Δnot<@string>>(1);
    ch.ᐸꟷ(pick());
    fmt.Println((ᐸꟷ(ch)).Get(), @new<lib.Δnint<bool>>().V, new map<libꓸFrom, lib.Δnot<nint>>{[first] = new(V: 1)});
    foreach (var (_, x) in range(slice<any>([h.Not, n, h.from, r, h.list[0]]))) {
        switch (x.type()) {
        case lib.Δnot<nint> y: {
            fmt.Printf("int %v "u8, y.Get());
            break;
        }
        case lib.Δnot<@string> _:
        case lib.Δnint<rune> _: {
            var y = x;
            fmt.Printf("%v "u8, y);
            break;
        }
        case libꓸFrom y: {
            fmt.Printf("from %d "u8, y.Next());
            break;
        }}
        fmt.Printf("%T\n"u8, x);
    }
}

} // end main_package
