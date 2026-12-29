namespace go.PromotedForeignDepth;

partial class lib_package {

partial interface Sealed {
    @string seal();
    @string Open();
}

partial struct Box {
    /*embed*/ public Sealed Sealed;
}

partial struct Case {
    /*embed*/ public Box Box;
    public @string Label;
}

partial struct Stamp {
    public nint N;
}

internal static @string seal⁔(/*this*/ Stamp s) { return "stamp"; }
internal static @string Open⁔(/*this*/ Stamp s) { return "open stamp"; }

partial struct Wax {
    public nint N;
}

internal static @string seal⁔(/*this*/ ref Wax w) {
    w.N++;
    return "wax";
}

internal static @string Open⁔(/*this*/ ref Wax w) { return "open wax"; }

public static partial @string SealOf(Sealed s) { return s.seal() + ", "u8 + s.Open(); }

public static @string SealIn(any v) {
    var (s, ok) = v._<Sealed>(ᐧ); if (ok) {
        return SealOf(s);
    }
    return "none";
}

public static partial @string SealAs<T>(T s)
    where T : Sealed
{
    s = s.ΔCopy();

    return s.seal() + ", "u8 + s.Open();
}

} // end lib_package
