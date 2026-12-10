namespace go.ValueAdapterClosedGeneric;

partial class clock_package {

partial struct ID /*num:nint*/;

partial struct Real {
    public nint N;
}

internal static nint Now⁔(/*this*/ Real r) { return r.N; }
internal static @string Name⁔(/*this*/ Real r) { return "real"; }

partial struct Label {
    public @string S;
}

internal static @string Now⁔(/*this*/ Label l) { return l.S; }

partial struct Stamp {
    public nint V;
}

internal static ID Now⁔(/*this*/ Stamp s) { return (ID)s.V; }

} // end clock_package
