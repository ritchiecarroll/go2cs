namespace go.ForeignGenericEmbedMethods;

using lib = go.ForeignGenericEmbedMethods.lib_package;
using go.ForeignGenericEmbedMethods;

partial class mid_package {

partial struct Mid {
    /*embed*/ public go.ForeignGenericEmbedMethods.lib_package.Outer Outer;
}
partial struct MidOpen {
    /*embed*/ public go.ForeignGenericEmbedMethods.lib_package.Open<nint> Open;
}

} // end mid_package
