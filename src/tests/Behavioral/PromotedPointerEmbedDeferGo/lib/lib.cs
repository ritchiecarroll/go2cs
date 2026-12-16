namespace go.PromotedPointerEmbedDeferGo;

partial class lib_package {

partial struct Counter {
    public nint N;
}

internal static void Add⁔(/*this*/ ref Counter c, nint d) { c.N += d; }

internal static void Report⁔(/*this*/ ref Counter c, channel/*<-*/<nint> @out) { @out.ᐸꟷ(c.N); }

} // end lib_package
