namespace go.ZeroSizeEmbedOfOtherPackage;

using adapter = go.ZeroSizeEmbedOfOtherPackage.option.adapter_package;
using go.ZeroSizeEmbedOfOtherPackage.option;

partial class option_package {

partial interface ClientOption {
    void Apply(ж<adapter.Settings> _);
}

partial struct Marker {
    /*embed*/ public go.ZeroSizeEmbedOfOtherPackage.option.adapter_package.Embeddable Embeddable;
}

} // end option_package
