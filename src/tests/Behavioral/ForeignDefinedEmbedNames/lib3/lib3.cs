namespace go.ForeignDefinedEmbedNames;

partial class lib3_package {

partial struct A15 {
    internal nint id;
    public @string Kind;
    public @string Tag;
}
partial struct AD16 /*A15*/;
partial struct A9 {
    /*embed*/ public A15 A15;
}
partial struct AD9 /*A9*/;
partial struct AD10 /*AD9*/;

internal static @string Tag2⁔(/*this*/ ref AD9 v) { return "AD9.Tag2"; }

public static ж<AD16> New16(@string s) { return Ꮡ(new AD16(new A15(1, s, "t"))); }

partial struct d1 {
    public nint ID, V;
}
partial struct d2 {
    /*embed*/ internal d1 d1;
}
partial struct D3 {
    /*embed*/ internal d2 d2;
}
partial struct D4 {
    /*embed*/ public D3 D3;
}

} // end lib3_package
