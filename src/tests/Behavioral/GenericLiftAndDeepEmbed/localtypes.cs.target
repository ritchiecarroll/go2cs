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

internal partial struct localKinds_ch<K, V> /*chan V*/;

[GoLocalName("fn")] internal delegate V localKinds_fn<K, V>(K _);

internal partial struct localKinds_arr<K, V> /*[2]V*/;

internal partial struct localKinds_nest<K, V> /*[]localKinds_arr<K, V>*/;

internal partial struct localKinds_ap<K, V> /*global::go.sync.atomic_package.Pointer<V>*/;

internal static partial @string localKinds<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    var c = new localKinds_ch<K, V>(1);
    c.ᐸꟷ(v.ΔCopy());
    var f = new localKinds_fn<K, V>([GoFunc("localKinds[...].func1")] (K _) => v.ΔCopy());
    ref var a = ref heap<localKinds_arr<K, V>>(new localKinds_arr<K, V>(new V[]{v.ΔCopy(), v.ΔCopy()}.array()), out var Ꮡa);
    var n = new localKinds_nest<K, V>(GoReflect.WithElemDims(new localKinds_arr<K, V>[]{a.Clone(), a.Clone()}.slice(), 2));
    ref var q = ref heap(new localKinds_ap<K, V>(), out var Ꮡq);
    (Ꮡq.Reinterpret<localKinds_ap<K, V>, atomic.Pointer<V>>()).Store(Ꮡa.at<V>(1));
    return fmt.Sprint((ᐸꟷ<V>(c)).OrTypedNilOf(), (f(k)).OrTypedNilOf(), len(a), len(n), ((Ꮡq.Reinterpret<localKinds_ap<K, V>, atomic.Pointer<V>>()).Load().ValueSlot.ΔCopy()).OrTypedNilOf());
}

internal partial struct localOneOfTwo_vs<K, V> /*[]V*/;

internal partial struct localOneOfTwo_ks<K, V> /*map[K, localOneOfTwo_vs<K, V>]*/;

internal static nint localOneOfTwo<K, V>(K k, V v) {
    k = k.ΔCopy();

    var m = new localOneOfTwo_ks<K, V>(new map<K, localOneOfTwo_vs<K, V>>{[k.ΔCopy()] = new localOneOfTwo_vs<K, V>(new V[]{v.ΔCopy(), v.ΔCopy()}.slice())});
    return len(m[k]);
}

internal static void localTypes() {
    var b = Ꮡ(new bag<@string>(items: ["a", "b", "c"]));
    fmt.Println("local types", b.size(), localKinds<@string, nint>((@string)"k", 7), localOneOfTwo<nint, @string>(1, (@string)"x"));
}

} // end main_package
