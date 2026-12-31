namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.chained.lib_package;
using go.BoundPastHiddenEmbed.chained;

partial class chained_package {

partial interface D {
    @string Decode();
}
partial struct own {
    /*embed*/ public go.BoundPastHiddenEmbed.chained.lib_package.Chain Chain;
}

// Go method set entry for the promoted 'Chain.Decode()'
internal static @string Decode⁔(/*this*/ own recvᴛ) => recvᴛ.Chain.Decode();

internal partial interface Run_u /*dyn*/ {
    nint Up();
}

public static partial void Run() {
    var c = lib.New("a");
    fmt.Println(c.Decode());
    D d = new lib_ChainᴠD(c);
    fmt.Println(d.Decode());
    ref var o = ref heap<own>(new own(c), out var Ꮡo);
    fmt.Println(o.Chain.Decode());
    d = new ownжD(Ꮡo);
    fmt.Println(d.Decode());
    var f = Ꮡ(builtin.nonnilEmbed(c, "chainHolder", "Inner", "decI")).Decode;
    fmt.Println(f(), ((Func<lib.Chain, @string>)((p0) => p0.Decode()))(c));
    ref var dc = ref heap(new lib.DeepChain(), out var Ꮡdc);
    fmt.Println(dc.Up(), dc.Up(), dc.At());
    Run_u u = new lib_DeepChainжRun_u(Ꮡdc);
    fmt.Println(u.Up(), dc.At());
    var p = lib.NewP(5);
    fmt.Println(p.Up(), p.At());
    u = new lib_PChainᴠRun_u(p);
    fmt.Println(u.Up(), p.At());
    any a = c;
    var (_, ok) = a._<D>(ᐧ);
    fmt.Println(ok);
}

} // end chained_package
