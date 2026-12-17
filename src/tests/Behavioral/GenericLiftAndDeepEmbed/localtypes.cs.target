namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial struct bag<T> {
    internal slice<T> items;
}

internal partial struct size_ts<T> /*[]T*/;

internal static nint size<T>(this ref bag<T> b) {
    var s = (size_ts<T>)b.items;
    return len(s);
}

internal partial struct localKinds_ch<V> /*chan V*/;

[GoLocalName("fn")] internal delegate V localKinds_fn<K, V>(K _);

internal partial struct localKinds_arr<V> /*[2]V*/;

internal partial struct localKinds_nest<V> /*[]localKinds_arr<V>*/;

internal partial struct localKinds_ap<V> /*global::go.sync.atomic_package.Pointer<V>*/;

internal static @string localKinds<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    var c = new localKinds_ch<V>(1);
    c.ᐸꟷ(v.ΔCopy());
    var f = new localKinds_fn<K, V>([GoFunc("localKinds[...].func1")] (K _) => v.ΔCopy());
    ref var a = ref heap<localKinds_arr<V>>(new localKinds_arr<V>(new V[]{v.ΔCopy(), v.ΔCopy()}.array()), out var Ꮡa);
    var n = new localKinds_nest<V>(GoReflect.WithElemDims(new localKinds_arr<V>[]{a.Clone(), a.Clone()}.slice(), 2));
    ref var q = ref heap(new localKinds_ap<V>(), out var Ꮡq);
    (Ꮡq.Reinterpret<localKinds_ap<V>, atomic.Pointer<V>>()).Store(Ꮡa.at<V>(1));
    return fmt.Sprint((ᐸꟷ<V>(c)).OrTypedNilOf(), (f(k)).OrTypedNilOf(), len(a), len(n), ((Ꮡq.Reinterpret<localKinds_ap<V>, atomic.Pointer<V>>()).Load().ValueSlot.ΔCopy()).OrTypedNilOf());
}

internal partial struct localOneOfTwo_vs<V> /*[]V*/;

internal partial struct localOneOfTwo_ks<K, V> /*map[K, localOneOfTwo_vs<V>]*/;

internal static nint localOneOfTwo<K, V>(K k, V v) {
    k = k.ΔCopy();

    var m = new localOneOfTwo_ks<K, V>(new map<K, localOneOfTwo_vs<V>>{[k.ΔCopy()] = new localOneOfTwo_vs<V>(new V[]{v.ΔCopy(), v.ΔCopy()}.slice())});
    return len(m[k]);
}

internal static void localTypes() {
    var b = Ꮡ(new bag<@string>(items: ["a", "b", "c"]));
    fmt.Println("local types", b.size(), localKinds<@string, nint>((@string)"k", 7), localOneOfTwo<nint, @string>(1, (@string)"x"));
}

} // end main_package
