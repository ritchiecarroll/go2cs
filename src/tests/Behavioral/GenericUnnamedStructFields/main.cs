namespace go;

using fmt = fmt_package;
using sort = sort_package;
using tablelib = GenericUnnamedStructFields.tablelib_package;
using GenericUnnamedStructFields;

partial class main_package {

internal partial struct newQueue_type<T> /*dyn*/ {
    internal T v;
    internal nint at;
}

internal static ж<Queue<T>> newQueue<T>(T first) {
    var q = Ꮡ(new Queue<T>());
    q.items = append(q.items, new newQueue_type<T>(first.ΔCopy(), 1));
    return q;
}


partial struct Queue_last /*dyn*/ {
    internal T v;
}

partial struct Queue<T> {
    internal slice<newQueue_type> items;
    internal Queue_last last;
}

public static void Push<T>(this ref Queue<T> q, T v) {
    v = v.ΔCopy();

    q.items = append(q.items, new newQueue_type<T>(v.ΔCopy(), len(q.items) + 1));
    q.last.v = v.ΔCopy();
    q.last = new Queue_last<T>(v.ΔCopy());
}

public static void Each<T>(this ref Queue<T> q, Action<T, nint> f) {
    foreach (var (_, it) in range(q.items)) {
        f(it.v, it.at);
    }
}

partial struct Cache_entries /*dyn*/ {
    internal V v;
    internal nint hits;
}

partial struct Cache_head /*dyn*/ {
    internal K k;
    internal V v;
}

partial struct Cache_pair /*dyn*/ {
    internal V v;
}

partial struct Cache_deep_inner /*dyn*/ {
    internal K k;
}

partial struct Cache_deep /*dyn*/ {
    internal nint n;
    internal Cache_deep_inner inner;
}

partial struct Cache_plain /*dyn*/ {
    internal nint n;
}

partial struct Cache<K, V> {
    internal map<K, Cache_entries> entries;
    internal ж<Cache_head> head;
    internal array<Cache_pair> pair = new(2);
    internal Cache_deep deep;
    internal Cache_plain plain;
}

public static void Put<K, V>(this ref Cache<K, V> c, K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    if (c.entries == nil) {
        c.entries = new map<K, Cache_entries<V>>();
    }

    var e = c.entries[k, builtin.GoZero<Cache_entries, V>].ΔClone();
    e.v = v.ΔCopy();
    e.hits++;
    c.entries[k] = e.ΔClone();
    c.head = Ꮡ(new Cache_head<K, V>(k.ΔCopy(), v.ΔCopy()));
    c.pair[1].v = v.ΔCopy();
    c.deep.inner.k = k.ΔCopy();
    c.deep.n++;
    c.plain.n += 2;
}

public static (V, nint, bool) Get<K, V>(this ref Cache<K, V> c, K k) {
    var (e, ok) = c.entries[k, builtin.GoZero<Cache_entries, V>, ꟷ];
    return (e.v.ΔCopy(), e.hits, ok);
}

partial struct Holder_F /*dyn*/ {
    public B X;
}

partial struct Holder<A, B> {
    public Holder_F F;
    public A G;
}

internal static T swap<T>(ref Holder<@string, T> h, T x) {
    var old = h.F.ΔClone();
    h.F.X = x.ΔCopy();
    return old.X.ΔCopy();
}

partial struct Pair_E /*dyn*/ {
    public K ΔK;
    public V ΔV;
}

partial struct Pair_S /*dyn*/ {
    internal Set<K> s;
}

partial struct Pair_fn /*dyn*/ {
    internal Func<V, K> f;
}

partial struct Pair_arr /*dyn*/ {
    internal array<V> a = new(3);
}

partial struct Pair<K, V> {
    public slice<Pair_E> E;
    public Pair_S S;
    internal Pair_fn fn;
    internal Pair_arr arr;
}

partial struct Set<K> /*map[K, bool]*/;


partial struct Swapped<V, K> {
    public Pair_E E;
}

partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct Stat_acc /*dyn*/ {
    internal N sum;
    internal nint n;
}

partial struct Stat<N>
    where N : /* Num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    internal Stat_acc acc;
}

public static void Add<N>(this ref Stat<N> s, N v)
    where N : /* Num */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    s.acc.sum += v;
    s.acc.n++;
}

internal partial struct Put_type<A, B> /*dyn*/ {
    public A K;
    public B V;
}

public static void Put<A, B>(this ref Pair<A, B> p, A k, B v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    p.E = append(p.E, new Put_type<A, B>(k.ΔCopy(), v.ΔCopy()));
    if (p.S.s == nil) {
        p.S.s = new Set<A>(new map<A, bool>{});
    }
    p.S.s[k] = true;
    p.arr.a[1] = v.ΔCopy();
    p.fn.f = [GoFunc("(*Pair[...]).Put.func1")] (B _Δp0) => k.ΔCopy();
    var first = p.E[0].ΔClone();
    first.ΔV = v.ΔCopy();
    Put_type<A, B> z = builtin.GoZero<Put_type<A, B>, A, B>();
    z = first;
    _ = z;
}

internal static slice<Pair_E<K, V>> sorted<K, V>(this ref Pair<K, V> p, Func<K, K, bool> less) {
    var @out = new slice<Pair_E<K, V>>(len(p.E));
    copy(@out, p.E);
    var outʗ1 = @out;
    sort.Slice(@out, [GoFunc("(*Pair[...]).sorted.func1")] (nint i, nint j) => less(outʗ1[i].ΔK, outʗ1[j].ΔK));
    return @out;
}

internal static void Set⁔<V, K>(/*this*/ ref Swapped<V, K> s, K k, V v) {
    s.E = new Pair_E<V, K>(k.ΔCopy(), v.ΔCopy());
}

internal partial struct link_o<T> /*dyn*/ {
    public T X;
}

internal static void link<T>(this ж<outer<T>> Ꮡo, T x) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.m = new map<@string, ж<link_o<T>>>{["new"] = Ꮡ(new link_o<T>(X: x.ΔCopy())), ["own"] = Ꮡo.of(outer<T>.ᏑF)};
}

partial struct inner_F /*dyn*/ {
    public T X;
}

partial struct inner<T> {
    public inner_F F;
}


partial struct outer<T> {
    /*embed*/ internal inner<T> inner;
    internal map<@string, ж<inner_F>> m;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string oneˢ = "one"u8;

internal static void pairs() {
    var p = paired((nint)1, oneˢ);
    fmt.Println(len(p.E), p.E[0].ΔK, p.E[0].ΔV);
    var q = Ꮡ(new Pair<@string, nint>());
    q.Put((@string)"b", 2);
    q.Put((@string)"a", 1);
    foreach (var (_, e) in range(q.sorted([GoFunc("pairs.func1")] (@string a, @string b) => a < b))) {
        fmt.Println(e.ΔK, e.ΔV);
    }
    var arr = q.arr.ΔClone();
    arr.a[1] = 7;
    var evalᴛ1 = q.fn.f(0);
    fmt.Println(q.S.s["b"], evalᴛ1, q.arr.a.Clone(), arr.a.Clone());
    Swapped<nint, @string> s = default;
    s.Set((@string)"k", 3);
    s.E.ΔV++;
    fmt.Println(s.E.ΔK, s.E.ΔV, s.E == q.E[1]);

    Stat<float64> st = default;
    st.Add(1.5D);
    st.Add((float64)2D);
    fmt.Println(st.acc.sum, st.acc.n);

    ref var o = ref heap(new outer<nint>(), out var Ꮡo);
    o.F.X = 4;
    Ꮡo.link(5);
    o.F.X++;
    fmt.Println((~o.m["new"]).X, (~o.m["own"]).X);

    ref var t = ref heap(new tablelib.Table<@string, nint>(), out var Ꮡt);
    t.Add((@string)"x", 1);
    t.Add((@string)"y", 2);
    foreach (var (_, r) in range(t.Rows)) {
        fmt.Println(r.Key, r.Val);
    }
    fmt.Println(t.Last.Val, t.Rows[1].Key);
    var lp = Ꮡt.ᏑLast;
    lp.Value.Val = 9;
    fmt.Println(t.Last.Val);
}

internal static void main() {
    var q = newQueue((@string)"a");
    q.Push((@string)"b");
    q.Each([GoFunc("main.func1")] (@string v, nint at) => {
        fmt.Println(v, at);
    });
    fmt.Println(q.last.v, len(q.items), q.items[1].v);

    Cache<@string, nint> c = new();
    c.Put((@string)"x", 1);
    c.Put((@string)"x", 5);
    var (ᴛ1, ᴛ2, ᴛ3) = c.Get((@string)"x");
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = c.Get((@string)"y");
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    fmt.Println((~c.head).k, (~c.head).v, c.pair[0].v, c.pair[1].v, c.deep.inner.k, c.deep.n, c.plain.n);

    ref var h = ref heap(new Holder<@string, nint>(), out var Ꮡh);
    h.F.X = 3;
    h.G = "g";
    var f = h.F;
    f.X = 9;
    fmt.Println(swap(ref h, 4), h.F.X, f.X, h.G);

    var p = Ꮡh.ᏑF;
    p.Value.X = 11;
    fmt.Println(h.F.X, h.F == f);
    fmt.Printf("%v %+v\n"u8, h, h);
    pairs();
}

} // end main_package
