namespace go.UnexportedNameIdentity;

using lib = go.UnexportedNameIdentity.lib_package;
using go.UnexportedNameIdentity;

partial class mid_package {

partial interface Sealer {
    @string seal();
}

partial struct Own {
    /*embed*/ public go.UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static @string seal⁔(/*this*/ Own _) { return "mid"; }

partial struct Deep {
    /*embed*/ public Own Own;
}

partial struct Plain {
    /*embed*/ public go.UnexportedNameIdentity.lib_package.Sealed Sealed;
}

public static partial @string Seal(Sealer s) { return s.seal(); }

public static partial @string Ask(any value) {
    var (s, ok) = value._<Sealer>(ᐧ); if (ok) {
        return s.seal();
    }
    return "no";
}

} // end mid_package
