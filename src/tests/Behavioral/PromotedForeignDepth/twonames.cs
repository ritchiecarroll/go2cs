global using toldAlias = go.PromotedForeignDepth.lib_package.Told;

namespace go;

using lib = PromotedForeignDepth.lib_package;
using fmt = fmt_package;
using PromotedForeignDepth;

partial class main_package {

partial struct toldBelow {
    /*embed*/ public PromotedForeignDepth.lib_package.Told Told;
}

partial struct byDefinition {
    /*embed*/ public PromotedForeignDepth.lib_package.Retold Retold;
    /*embed*/ internal toldBelow toldBelow;
    public nint K;
}

// Go method set entry for the promoted 'Teller.Count()' - selected through an interface embedded
// below a struct embed of byDefinition; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Count(this byDefinition recvᴛ) => recvᴛ.Teller.Count();

// Go method set entry for the promoted 'Teller.Tell()' - selected through an interface embedded
// below a struct embed of byDefinition; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Tell(this byDefinition recvᴛ) => recvᴛ.Teller.Tell();

partial struct byAlias {
    /*embed*/ internal toldAlias toldAlias;
    /*embed*/ internal toldBelow toldBelow;
    public nint K;
}

// Go method set entry for the promoted 'Teller.Count()' - selected through an interface embedded
// below a struct embed of byAlias; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Count(this byAlias recvᴛ) => recvᴛ.Teller.Count();

// Go method set entry for the promoted 'Teller.Tell()' - selected through an interface embedded
// below a struct embed of byAlias; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Tell(this byAlias recvᴛ) => recvᴛ.Teller.Tell();

partial struct byAliasPointer {
    /*embed*/ internal ж<toldAlias> toldAlias;
    /*embed*/ internal toldBelow toldBelow;
    public nint K;
}

// Go method set entry for the promoted 'Teller.Count()' - selected through an interface embedded
// below a struct embed of byAliasPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Count(this byAliasPointer recvᴛ) => recvᴛ.Teller.Count();

// Go method set entry for the promoted 'Teller.Tell()' - selected through an interface embedded
// below a struct embed of byAliasPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Tell(this byAliasPointer recvᴛ) => recvᴛ.Teller.Tell();

partial struct byAliasBelow {
    /*embed*/ internal toldBelow toldBelow;
    /*embed*/ internal toldAlias toldAlias;
}

// Go method set entry for the promoted 'Teller.Count()' - selected through an interface embedded
// below a struct embed of byAliasBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Count(this byAliasBelow recvᴛ) => recvᴛ.Teller.Count();

// Go method set entry for the promoted 'Teller.Tell()' - selected through an interface embedded
// below a struct embed of byAliasBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Tell(this byAliasBelow recvᴛ) => recvᴛ.Teller.Tell();

internal static partial void twoNames() {
    ref var near = ref heap<lib.Told>(new lib.Told(Teller: new lib.Voice(Text: "near", N: 1), K: 2), out var Ꮡnear);
    var far = new toldBelow(new lib.Told(Teller: new lib.Voice(Text: "far", N: 3), K: 4));

    var d = new byDefinition(Retold: ((lib.Retold)near), toldBelow: far, K: 5);
    var a = new byAlias(toldAlias: near, toldBelow: far, K: 6);
    ref var p = ref heap<byAliasPointer>(new byAliasPointer(toldAlias: Ꮡnear, toldBelow: far, K: 7), out var Ꮡp);
    var b = new byAliasBelow(toldBelow: far, toldAlias: near);

    var evalᴛ1 = d.Tell();
    var evalᴛ2 = d.Count();
    var evalᴛ3 = a.Tell();
    var evalᴛ4 = a.Count();
    var evalᴛ5 = p.Tell();
    var evalᴛ6 = p.Count();
    var evalᴛ7 = b.Tell();
    fmt.Println("two names:", evalᴛ1, evalᴛ2, d.K, evalᴛ3, evalᴛ4, a.K, evalᴛ5, evalᴛ6, p.K, evalᴛ7, b.K);

    foreach (var (_, teller) in range(slice<lib.Teller>([d.Retold, d.toldBelow, a.toldAlias, new lib_ToldжTeller(p.toldAlias), b.toldBelow]))) {
        fmt.Println("as an interface:", teller.Tell(), teller.Count());
    }

    var tell = ((Func<byAlias, @string>)((p0) => p0.toldAlias.Teller.Tell()));
    near.Teller = new lib.Voice(Text: "changed", N: 8);
    fmt.Println("method values:", tell(a), p.Tell(), ((Func<ж<byAliasPointer>, nint>)([GoWrapper("(*byAliasPointer).Count")] (p0) => builtin.wrapperRecv(p0).Value.toldAlias.Value.Teller.Count()))(Ꮡp));
}

} // end main_package
