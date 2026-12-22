namespace go.SealedInterfaceForeignValue;

using lib = go.SealedInterfaceForeignValue.lib_package;
using go.SealedInterfaceForeignValue;

partial class mid_package {

partial struct Plain {
    /*embed*/ public go.SealedInterfaceForeignValue.lib_package.Named Named;
}

partial struct Rival {
    /*embed*/ public go.SealedInterfaceForeignValue.lib_package.Named Named;
}

internal static (@string, error) describe⁔(/*this*/ Rival _Δp0, nint _Δp1) { return ("mid's own", default); }

internal static @string Describe⁔(/*this*/ Rival r) {
    var (text, _) = r.describe(0);
    return text;
}

} // end mid_package
