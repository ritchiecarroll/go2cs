namespace go.PromotedInterfaceDepth;

using lib = go.PromotedInterfaceDepth.lib_package;
using go.PromotedInterfaceDepth;

partial class mid_package {

partial struct d0 {
}

internal static @string Speak⁔(/*this*/ d0 _) { return "mid"; }

partial struct d1 {
    /*embed*/ internal d0 d0;
}
partial struct d2 {
    /*embed*/ internal d1 d1;
}
partial struct d3 {
    /*embed*/ internal d2 d2;
}
partial struct A {
    /*embed*/ public go.PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ internal d2 d2;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of A; the struct or a shallower embed supplies its other methods.
internal static @string Speak⁔(/*this*/ A recvᴛ) => recvᴛ.Speaker.Speak();
partial struct B {
    /*embed*/ public ж<go.PromotedInterfaceDepth.lib_package.Hid> Hid;
    /*embed*/ internal d3 d3;
    public nint N;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of B; the struct or a shallower embed supplies its other methods.
internal static @string Speak⁔(/*this*/ B recvᴛ) => recvᴛ.Speaker.Speak();

} // end mid_package
