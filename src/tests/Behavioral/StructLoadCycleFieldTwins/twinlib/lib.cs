namespace go.go;

partial class twinlib_package {

partial struct Node {
    public Kids K;
    public nint Tag;
}

partial struct Kids {
    [global::go.golib.GoTwinField(typeof(slice<Node>), "Kids")] internal global::go.golib.GoSliceCell ᵂΔKids;
    public slice<Node> ΔKids { readonly get => global::go.golib.GoTwin.Slice<Node>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔKids)); set => global::go.golib.GoTwin.Slice<Node>(ref ᵂΔKids) = value; }
    public nint N;
}

} // end twinlib_package
