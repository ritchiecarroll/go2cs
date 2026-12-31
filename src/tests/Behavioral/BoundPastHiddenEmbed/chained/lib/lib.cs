namespace go.BoundPastHiddenEmbed.chained;

using lib2 = go.BoundPastHiddenEmbed.chained.lib2_package;
using go.BoundPastHiddenEmbed.chained;

partial class lib_package {

partial struct chainHolder {
    /*embed*/ public go.BoundPastHiddenEmbed.chained.lib2_package.Inner Inner;
}

// Go method set entry for the promoted 'Inner.Decode()'
internal static @string Decode⁔(/*this*/ chainHolder recvᴛ) => recvᴛ.Inner.Decode();
partial struct Chain {
    /*embed*/ internal chainHolder chainHolder;
}

// Go method set entry for the promoted 'chainHolder.Decode()'
internal static @string Decode⁔(/*this*/ Chain recvᴛ) => recvᴛ.chainHolder.Decode();

public static Chain New(@string s) { return new Chain(new chainHolder(lib2.NewInner(s))); }

partial struct deepHolder {
    /*embed*/ public go.BoundPastHiddenEmbed.chained.lib2_package.Deep Deep;
}
partial struct DeepChain {
    /*embed*/ internal deepHolder deepHolder;
}

partial struct pHolder {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.chained.lib2_package.PDeep> PDeep;
}
partial struct PChain {
    /*embed*/ internal pHolder pHolder;
}

public static PChain NewP(nint n) {
    ref var p = ref heap<lib2.PDeep>(lib2.NewPDeep(n), out var Ꮡp);
    return new PChain(new pHolder(Ꮡp));
}

} // end lib_package
