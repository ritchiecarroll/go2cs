namespace go.ForeignPromotionAtRunTime.whose;

partial class a_package {

partial struct T {
}

internal static @string m⁔(/*this*/ T _) { return "a.T.m"; }

partial interface K {
    @string m();
}
partial interface k {
    @string m();
}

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

public static partial @string Hid(any v) {
    var (p, ok) = v._<k>(ᐧ);
    if (!ok) {
        return "no";
    }
    return p.m();
}

public static partial @string Exp(any v) {
    var (p, ok) = v._<K>(ᐧ);
    if (!ok) {
        return "no";
    }
    return p.m();
}

public static partial @string Sw(any v) {
    switch (v.type()) {
    case {} Δx when Δx._<Lit_type>(out var x): {
        return x.m();
    }}
    return "no";
}

partial interface I {
    @string m();
}
partial struct V {
    public nint N;
}

internal static @string m⁔(/*this*/ ref V _) { return "a.V.m"; }

} // end a_package
