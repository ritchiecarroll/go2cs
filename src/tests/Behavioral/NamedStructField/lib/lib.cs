namespace go.NamedStructField;

partial class lib_package {

partial interface Namer {
    @string Who();
}

partial interface Both {
    @string Who();
    @string Tag();
}

partial struct Num {
    public @string S;
}

internal static @string Who⁔(/*this*/ Num n) { return "Num "u8 + n.S; }

internal static @string Tag⁔(/*this*/ Num n) { return "Tag "u8 + n.S; }

partial interface Sealed {
    @string who();
}

partial struct Impl {
    public @string S;
}

internal static @string who⁔(/*this*/ Impl i) { return "Impl "u8 + i.S; }

public static partial @string Call(Sealed s) { return s.who(); }

partial struct Q {
    public @string Who;
}

partial struct Value {
    /*embed*/ public Namer Namer;
    public Q Q;
}

partial struct Pointer {
    /*embed*/ public Namer Namer;
    public ж<Q> Q;
}

} // end lib_package
