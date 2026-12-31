namespace go.UnnamedConstraintParameter;

using fmt = fmt_package;

partial class base_package {

partial struct Tag {
    public @string S;
}

internal static @string Name⁔(/*this*/ Tag t) { return "tag "u8 + t.S; }

partial struct PTag {
    public @string S;
}

internal static @string Name⁔(/*this*/ ref PTag t) {
    t.S += "."u8;
    return "ptag "u8 + t.S;
}

partial struct G<E> {
    public E V;
}

internal static @string Name⁔<E>(/*this*/ G<E> g) {
    g = g.ΔClone();

    return fmt.Sprintf("g %T"u8, (g.V.ΔCopy()).OrTypedNilOf());
}

partial struct PG<E> {
    public E V;
}

internal static @string Name⁔<E>(/*this*/ ref PG<E> g) { return fmt.Sprintf("pg %T"u8, (g.V.ΔCopy()).OrTypedNilOf()); }

partial interface Namer {
    @string Name();
}
partial struct Deep {
    /*embed*/ public Tag Tag;
}
partial struct Num /*num:nint*/;

internal static @string Name⁔(/*this*/ Num n) { return fmt.Sprint("num ", (nint)n); }

partial interface hid {
    @string Name();
}
partial struct Hid {
    /*embed*/ internal hid hid;
}
partial struct low {
    internal @string s;
}

internal static @string Name⁔(/*this*/ low l) { return "low "u8 + l.s; }

partial struct Low {
    /*embed*/ internal low low;
}
partial struct PLow {
    /*embed*/ internal ж<low> low;
}
partial struct Text /*@string*/;

internal static @string Name⁔(/*this*/ Text t) { return (@string)t; }
public static Hid NewHid(@string s) { return new Hid((Text)s); }
public static Low NewLow(@string s) { return new Low(new low(s)); }
public static PLow NewPLow(@string s) { return new PLow(Ꮡ(new low(s))); }

} // end base_package
