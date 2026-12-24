namespace go.SealedInterfaceThroughEmbed;

using lib = go.SealedInterfaceThroughEmbed.lib_package;
using go.SealedInterfaceThroughEmbed;

partial class mid_package {

partial struct Mid {
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.V V;
}

partial struct inner {
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.V V;
}
partial struct Twice {
    /*embed*/ internal inner inner;
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.V V;
}

public static bool IsSealed(any value) {
    var (_, ok) = value._<lib.Sealed>(ᐧ);
    return ok;
}

partial struct holdsSealed {
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.Sealed Sealed;
}
partial struct SealedBox {
    /*embed*/ internal holdsSealed holdsSealed;
}

public static SealedBox NewSealedBox(lib.Sealed @sealed) { return new SealedBox(new holdsSealed(@sealed)); }

partial struct OpenBox {
    public slice<byte> Data;
    /*embed*/ public go.SealedInterfaceThroughEmbed.lib_package.Sealed Sealed;
}

} // end mid_package
