namespace go.BoundPastHiddenEmbed.chained;

partial class lib2_package {

partial interface decI {
    @string Decode();
}
partial struct dec {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ dec d) { return "dec "u8 + d.s; }

partial struct Inner {
    /*embed*/ internal decI decI;
}

public static Inner NewInner(@string s) { return new Inner(new dec(s)); }

partial struct deep {
    internal nint n;
}

internal static nint Up⁔(/*this*/ ref deep d) {
    d.n++;
    return d.n;
}

internal static nint At⁔(/*this*/ deep d) { return d.n; }

partial struct Deep {
    /*embed*/ internal deep deep;
}
partial struct PDeep {
    /*embed*/ internal ж<deep> deep;
}

public static PDeep NewPDeep(nint n) { return new PDeep(Ꮡ(new deep(n))); }

} // end lib2_package
