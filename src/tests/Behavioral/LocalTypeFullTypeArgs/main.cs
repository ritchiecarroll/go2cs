namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;

partial class main_package {

internal partial struct names_none /*dyn*/ {
    internal nint n;
}

internal partial struct names_onlyV<V> /*dyn*/ {
    internal V v;
}

internal partial struct names_both<K, V> /*dyn*/ {
    internal K k;
    internal V v;
}

internal partial struct names_vs<V> /*[]V*/;

[GoLocalName("fn")] internal delegate nint names_fn(nint _);

internal partial interface names_ier /*dyn*/ {
    void m();
}

internal static slice<any> names<K, V>(K k, V v) {
    return [new names_none(1), new names_onlyV<V>(v.ΔCopy()), new names_both<K, V>(k.ΔCopy(), v.ΔCopy()), new names_vs<V>(new V[]{v.ΔCopy()}.slice()), (default(names_fn)!).OrTypedNilFunc(), (ж<names_ier>)nil];
}

internal static void show(slice<any> xs) {
    foreach (var (_, x) in range(xs)) {
        var t = reflect.TypeOf(x);
        fmt.Printf("%T | %s | %s\n"u8, x, t.Name(), t.String());
    }
    fmt.Printf("%#v\n"u8, xs[0]);
}

internal partial struct mk_plain /*dyn*/ {
    internal nint n;
}

internal static any mk<T>() {
    return new mk_plain();
}

internal partial struct probe_plain /*dyn*/ {
    internal nint n;
}

internal static (any, @string) probe<T>(any x) {
    switch (x.type()) {
    case probe_plain: {
        return (new probe_plain(), "mine");
    }}

    return (new probe_plain(), "other");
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
