namespace go.NilInterfaceMethodValue;

using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

partial interface Speaker {
    @string Speak();
}
partial interface hidden {
    @string Speak();
    @string With(nint n, params ꓸꓸꓸstring sʗp);
}
partial struct Say {
    public @string S;
    public array<nint> A = new(2);
}

internal static @string Speak⁔(/*this*/ Say s) {
    s = s.ΔClone();

    return s.S;
}

internal static @string With⁔(/*this*/ Say s, nint n, params ꓸꓸꓸstring xʗp) {
    var x = xʗp.sslice();
    s = s.ΔClone();

    return s.S + ((@string)(rune)('0' + n + len(x)));
}

partial struct Pub {
    /*embed*/ public Speaker Speaker;
}
partial struct Hid {
    /*embed*/ internal hidden hidden;
}
partial struct mid {
    /*embed*/ internal hidden hidden;
}
partial struct Deep {
    /*embed*/ public Hid Hid;
}
partial struct Two {
    /*embed*/ internal mid mid;
}
partial struct PTwo {
    /*embed*/ internal ж<mid> mid;
}
partial struct inner {
    /*embed*/ public Speaker Speaker;
}
partial struct Wrapper {
    /*embed*/ internal inner inner;
}
partial struct Gen<T> {
    /*embed*/ internal hidden hidden;
    public T V;
}

public static Hid NewHid(@string s) { return new Hid(new Say(S: s)); }
internal static void Set⁔(/*this*/ ref Hid h, @string s) { h.hidden = new Say(S: s); }
public static Two NewTwo(@string s) { return new Two(new mid(new Say(S: s))); }
internal static void Set⁔(/*this*/ ref Two t, @string s) { t.hidden = new Say(S: s); }
public static PTwo NewPTwo(@string s) { return new PTwo(Ꮡ(new mid(new Say(S: s)))); }
public static PTwo Half() { return new PTwo(Ꮡ(new mid())); }
internal static void Set⁔(/*this*/ PTwo t, @string s) { t.hidden = new Say(S: s); }
public static Wrapper NewWrapper(@string s) { return new Wrapper(new inner(new Say(S: s))); }
public static Gen<nint> NewGen(@string s) { return new Gen<nint>(hidden: new Say(S: s)); }
internal static void Set⁔<T>(/*this*/ ref Gen<T> g, @string s) { g.hidden = new Say(S: s); }

} // end lib_package
