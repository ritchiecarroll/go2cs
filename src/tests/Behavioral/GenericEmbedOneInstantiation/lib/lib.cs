namespace go.GenericEmbedOneInstantiation;

partial class lib_package {

partial struct Box<V> {
    public V ΔV;
}

internal static V Get⁔<V>(/*this*/ ref Box<V> b) { return b.ΔV.ΔCopy(); }
internal static void Set⁔<V>(/*this*/ ref Box<V> b, V v) { global::go.golib.GoValueAssign.CopyInto(ref b.ΔV, v); }
internal static V Val⁔<V>(/*this*/ Box<V> b) { return b.ΔV.ΔCopy(); }

internal static slice<V> Many⁔<V>(/*this*/ Box<V> b, params variadic<V> vʗp) {
    var v = vʗp.sslice();

    return appendꓸꓸꓸ(slice<V>([b.ΔV.ΔCopy()]), v);
}

internal static map<@string, V> Map⁔<V>(/*this*/ Box<V> b) { return new map<@string, V>{["k"] = b.ΔV.ΔCopy()}; }

partial struct Outer<K> {
    /*embed*/ public Box<K> Box;
    public nint N;
}

} // end lib_package
