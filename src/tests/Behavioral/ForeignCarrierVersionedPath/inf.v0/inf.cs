global using Rounder = go.ForeignCarrierVersionedPath.inf.v0.inf_package.rounder;

namespace go.ForeignCarrierVersionedPath.inf.v0;

partial class inf_package {

public partial interface rounder {
    nint Round();
}

partial struct Half {
    public nint N;
}

internal static nint Round⁔(/*this*/ Half h) { return (h.N + 1) / 2; }

} // end inf_package
