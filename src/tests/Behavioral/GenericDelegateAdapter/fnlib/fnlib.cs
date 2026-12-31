namespace go.GenericDelegateAdapter;

using fmt = fmt_package;

partial class fnlib_package {

partial interface Marshaler {
    @string MarshalLog();
}

public delegate @string Handler<T>(T _);

internal static partial @string Handle⁔<T>(/*this*/ Handler<T> h, any v) {
    var (t, ok) = v._<T>(ᐧ, []);
    if (!ok) {
        return fmt.Sprintf("handler: not a %T"u8, (t.ΔCopy()).OrTypedNilOf());
    }
    return h(t);
}

public delegate T Getter<T>();

internal static partial T Get⁔<T>(/*this*/ Getter<T> g) { return g(); }

} // end fnlib_package
