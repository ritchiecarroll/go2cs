namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;

partial class main_package {

internal partial struct names_none<K, V> /*dyn*/ {
    internal nint n;
}

internal partial struct names_onlyV<K, V> /*dyn*/ {
    internal V v;
}

internal partial struct names_both<K, V> /*dyn*/ {
    internal K k;
    internal V v;
}

internal partial struct names_vs<K, V> /*[]V*/;

[GoLocalName("fn")] internal delegate nint names_fn<K, V>(nint _);

internal partial interface names_ier<K, V> /*dyn*/ {
    void m();
}

internal static slice<any> names<K, V>(K k, V v) {
    return [new names_none<K, V>(1), new names_onlyV<K, V>(v.ΔCopy()), new names_both<K, V>(k.ΔCopy(), v.ΔCopy()), new names_vs<K, V>(new V[]{v.ΔCopy()}.slice()), (default(names_fn<K, V>)!).OrTypedNilFunc(), (ж<names_ier<K, V>>)nil];
}

internal static partial void show(slice<any> xs) {
    foreach (var (_, x) in range(xs)) {
        var t = reflect.TypeOf(x);
        fmt.Printf("%T | %s | %s\n"u8, x, t.Name(), t.String());
    }
    fmt.Printf("%#v\n"u8, xs[0]);
}

internal partial struct mk_plain<T> /*dyn*/ {
    internal nint n;
}

internal static any mk<T>() {
    return new mk_plain<T>();
}

internal partial struct probe_plain<T> /*dyn*/ {
    internal nint n;
}

internal static (any, @string) probe<T>(any x) {
    switch (x.type()) {
    case probe_plain<T>: {
        return (new probe_plain<T>(), "mine");
    }}

    return (new probe_plain<T>(), "other");
}

internal static void identity() {
    var (a, b, c) = (mk<nint>(), mk<@string>(), mk<nint>());
    fmt.Println("equal across instantiations", AreEqual(a, b), "within one", AreEqual(a, c));
    var (pi, _) = probe<nint>(default);
    var (_, same) = probe<nint>(pi);
    var (_, cross) = probe<@string>(pi);
    fmt.Println("type switch", same, cross);
    var m = new map<any, nint>{};
    m[mk<nint>()]++;
    m[mk<@string>()]++;
    m[mk<nint>()]++;
    slice<nint> counts = default;
    foreach (var (_, v) in m) {
        counts = append(counts, v);
    }
    sort.Ints(counts);
    fmt.Println("map keys", len(m), counts);
    fmt.Println("reflect types equal", AreEqual(reflect.TypeOf(mk<nint>()), reflect.TypeOf(mk<@string>())));
}

internal static void main() {
    show(names<nint, @string>(1, (@string)"s"));
    show(names((@string)"k", 2.5D));
    identity();
}

} // end main_package
