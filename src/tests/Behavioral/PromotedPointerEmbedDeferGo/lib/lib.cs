namespace go.PromotedPointerEmbedDeferGo;

partial class lib_package {

partial struct Counter {
    public nint N;
}

internal static void Add⁔(/*this*/ ref Counter c, nint d) { c.N += d; }

internal static void Report⁔(/*this*/ ref Counter c, channel/*<-*/<nint> @out) { @out.ᐸꟷ(c.N); }

partial struct Tally {
    public nint N;
}

internal static void Plus⁔(/*this*/ ref Tally t, nint d) { t.N += d; }

partial struct link {
    /*embed*/ public ж<Tally> Tally;
}

partial struct Chain {
    /*embed*/ internal link link;
}

public static ж<Chain> NewChain(nint n) { return Ꮡ(new Chain(new link(Ꮡ(new Tally(N: n))))); }

internal static void Swap⁔(/*this*/ ref Chain c) { c.Tally = Ꮡ(new Tally(N: 100)); }

} // end lib_package
