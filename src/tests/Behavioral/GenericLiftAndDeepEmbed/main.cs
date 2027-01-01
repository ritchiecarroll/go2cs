namespace go;

using fmt = fmt_package;
using sort = sort_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Box<T> {
    public T Val;
}

public static T Get<T>(this Box<T> b) { return b.Val.ΔCopy(); }
public static void Set<T>(this ref Box<T> b, T v) { assign(ref b.Val, v); }
public static slice<T> With<T>(this Box<T> b, T o) { return [b.Val.ΔCopy(), o.ΔCopy()]; }

partial interface Getter<T> {
    T Get();
}

partial struct Pair<K, V> {
    /*embed*/ public Box<V> Box;
    public K Key;
}

partial struct Named {
    /*embed*/ public Pair<@string, slice<nint>> Pair;
}

partial struct Mid<E> {
    /*embed*/ public Box<E> Box;
}

partial struct Outer<E> {
    /*embed*/ public Mid<E> Mid;
}

partial struct Single {
    /*embed*/ public Box<float64> Box;
}

partial struct Entry<Key, Value> {
    internal Key k;
    internal Value v;
}

public static Key Key<Key, Value>(this Entry<Key, Value> e) { return e.k.ΔCopy(); }
public static Value Value<Key, Value>(this Entry<Key, Value> e) { return e.v.ΔCopy(); }

internal partial struct entries_R0<K, V> /*dyn*/ {
    public K ΔK;
    public V ΔV;
}

internal static slice<entries_R0<K, V>> entries<K, V>(map<K, V> m, Func<K, K, bool> less) {
    var @out = new slice<entries_R0<K, V>>(0, len(m));

    foreach (var (k, v) in m) {
        @out = append(@out, new entries_R0<K, V>(k.ΔCopy(), v.ΔCopy()));
    }

    var outʗ1 = @out;
    sort.Slice(@out, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("entries[...].func1")] (nint i, nint j) => less(outʗ1[i].ΔK, outʗ1[j].ΔK));

    return @out;
}

partial struct OM<K, V> {
    internal map<K, V> m;
    internal Func<K, K, bool> less;
}

internal partial struct Count_entry<K, V> /*dyn*/ {
    internal K k;
    internal V v;
}

public static nint Count<K, V>(this ref OM<K, V> o) {
    slice<Count_entry<K, V>> es = default;

    foreach (var (k, v) in o.m) {
        es = append(es, new Count_entry<K, V>(k.ΔCopy(), v.ΔCopy()));
    }

    return len(es);
}

public partial struct Items_R0<A, B> /*dyn*/ {
    public A Key;
    public B Val;
}

public static slice<Items_R0<A, B>> Items<A, B>(this ж<OM<A, B>> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var @out = new slice<Items_R0<A, B>>(0, len(o.m));

    foreach (var (k, v) in o.m) {
        @out = append(@out, new Items_R0<A, B>(k.ΔCopy(), v.ΔCopy()));
    }

    var outʗ1 = @out;
    sort.Slice(@out, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*OM[...]).Items.func1")] (nint i, nint j) => Ꮡo.Value.less(outʗ1[i].Key, outʗ1[j].Key));

    return @out;
}

internal static partial void main() {
    var n = new Named(new Pair<@string, slice<nint>>(new Box<slice<nint>>([1, 2]), "k"));
    n.Val = append(n.Val, (nint)3);
    fmt.Println(n.Key, n.Val, n.Pair.Box.Val);
    n.Pair.Box.Set(slice<nint>([4]));
    fmt.Println(n.Get(), n.With(slice<nint>([5])));
    Getter<slice<nint>> g = n;
    fmt.Println(g.Get());

    var o = new Outer<float64>(new Mid<float64>(new Box<float64>(1.5D)));
    o.Val *= 2D;
    fmt.Println(o.Val, o.Mid.Val);
    o.Mid.Box.Set(o.Get() + 1D);
    fmt.Println(o.Get(), o.With(0.5D));

    var s = new Single(new Box<float64>(0.25D));
    fmt.Println(s.Val);

    var e = new Entry<@string, nint>("a", 1);
    fmt.Println(e.Key(), e.Value());

    foreach (var (_, kv) in range(entries(new map<@string, nint>{["b"] = 2, ["a"] = 1, ["c"] = 3}, [GoFunc("main.func1")] (@string a, @string b) => a < b))) {
        fmt.Println(kv.ΔK, kv.ΔV);
    }

    var om = Ꮡ(new OM<@string, nint>(m: new map<@string, nint>{["y"] = 2, ["x"] = 1}, less: [GoFunc("main.func2")] (@string a, @string b) => a < b));
    fmt.Println(om.Count());

    foreach (var (_, it) in range(om.Items())) {
        fmt.Println(it.Key, it.Val);
    }

    localTypes();
    localIfaces();
    localEmbedded();
}

} // end main_package
