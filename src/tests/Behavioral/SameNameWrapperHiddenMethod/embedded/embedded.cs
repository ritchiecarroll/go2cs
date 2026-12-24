namespace go.SameNameWrapperHiddenMethod;

partial class embedded_package {

partial interface Span {
    @string span();
}

partial struct @sealed /*@string*/;

internal static @string span⁔(/*this*/ @sealed s) { return (@string)s; }

public static Span New(@string name) { return ((@sealed)name); }

public static partial @string Read(any v) {
    var (s, ok) = v._<Span>(ᐧ); if (ok) {
        return s.span();
    }

    return "no";
}

} // end embedded_package
