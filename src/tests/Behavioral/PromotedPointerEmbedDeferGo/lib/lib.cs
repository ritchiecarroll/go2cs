namespace go.PromotedPointerEmbedDeferGo;

using fmt = fmt_package;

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

partial struct Spot {
    public nint N;
}

internal static void Say⁔(/*this*/ ref Spot s) { fmt.Println("say", s.N); }

partial struct Frame {
    /*embed*/ public Spot Spot;
}

partial struct rim {
    /*embed*/ public ж<Frame> Frame;
}

partial struct Panel {
    /*embed*/ internal rim rim;
}

public static ж<Panel> NewPanel(nint n) { return Ꮡ(new Panel(new rim(Ꮡ(new Frame(new Spot(n)))))); }

internal static void Reframe⁔(/*this*/ ref Panel p, nint n) { p.Frame = Ꮡ(new Frame(new Spot(n))); }

} // end lib_package
