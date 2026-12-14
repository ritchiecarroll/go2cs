namespace go.WitnessForeignMethodHost.api.core;

using metav1 = go.WitnessForeignMethodHost.apimachinery.meta.v1_package;
using v1 = go.WitnessForeignMethodHost.apimachinery.meta.v1_package;

partial class v1_package {

partial struct Pod {
    /*embed*/ public go.WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta ObjectMeta;
    public @string Phase;
}

} // end v1_package
