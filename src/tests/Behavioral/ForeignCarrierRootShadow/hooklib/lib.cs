global using Hook = object;

namespace go.ForeignCarrierRootShadow;

partial class hooklib_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object defaultˢ = (@string)"default"u8;

public static Hook Default() {
    return defaultˢ;
}

} // end hooklib_package
