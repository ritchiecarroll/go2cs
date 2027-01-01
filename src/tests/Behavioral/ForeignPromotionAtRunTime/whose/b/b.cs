namespace go.ForeignPromotionAtRunTime.whose;

partial class b_package {

partial interface I {
    @string m();
}
partial interface J {
    @string m();
    @string E();
}
partial struct T {
}

internal static @string m⁔(/*this*/ T _) { return "b.T.m"; }
internal static @string E⁔(/*this*/ T _) { return "E"; }
internal partial interface Lit_type /*dyn*/ {
    @string m();
}

public static partial @string Lit(any v) {
    var (p, ok) = v._<Lit_type>(ᐧ);
    if (!ok) {
        return "no";
    }
    return p.m();
}
public static partial @string Exp(any v) {
    var (p, ok) = v._<I>(ᐧ);
    if (!ok) {
        return "no";
    }
    return p.m();
}

} // end b_package
