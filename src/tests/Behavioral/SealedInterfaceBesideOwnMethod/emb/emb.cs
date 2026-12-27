namespace go.SealedInterfaceBesideOwnMethod;

partial class emb_package {

partial interface Span {
    @string span();
}

partial struct Base {
}

internal static @string span⁔(/*this*/ Base _) { return "emb's"; }

public static partial @string Call(Span s) { return s.span(); }

public static partial @string CallAny(any v) {
    var (s, ok) = v._<Span>(ᐧ); if (ok) {
        return s.span();
    }

    return "no Span";
}

} // end emb_package
