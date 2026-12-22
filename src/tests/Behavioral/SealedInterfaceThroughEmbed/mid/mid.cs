namespace go.SealedInterfaceThroughEmbed;

using lib = go.SealedInterfaceThroughEmbed.lib_package;
using go.SealedInterfaceThroughEmbed;

partial class mid_package {

partial struct Mid {
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.V V;
}

public static bool IsSealed(any value) {
    var (_, ok) = value._<lib.Sealed>(ᐧ);
    return ok;
}

} // end mid_package
