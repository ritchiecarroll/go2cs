namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface triple<ΔT> {
    //  Type constraints: ~[3]int
    // Derived operators: none
    void Put(ж<@string> _);
}

partial struct Tri /*[3]nint*/;

public static void Put(this Tri t, ж<@string> Ꮡs) {
    t = t.Clone();
    ref var s = ref Ꮡs.DerefOrNull();

    s = fmt.Sprint("tri:", t[0] + t[1] + t[2]);
}

internal static @string sumArray<T>(T v)
    where T : triple<T>, IArray<nint>, new()
{
    v = v.ΔCopy();

    ref var s = ref heap(new @string(), out var Ꮡs);
    v.Put(Ꮡs);
    nint total = 0;
    foreach (var (_, e) in range(v)) {
        total += e;
    }
    return fmt.Sprint(s, " len=", len(v), " mid=", v[1], " total=", total);
}

partial interface list<ΔT> {
    //  Type constraints: ~[]int
    // Derived operators: none
    void Put(ж<@string> _);
}

partial struct Ints /*[]nint*/;

public static void Put(this Ints l, ж<@string> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    s = fmt.Sprint("ints:", len(l));
}

internal static @string sumSlice<T>(T v)
    where T : list<T>, ISlice<nint>, ISupportMake<T>, ISliceWrap<T, nint>, new()
{
    ref var s = ref heap(new @string(), out var Ꮡs);
    v.Put(Ꮡs);
    nint total = 0;
    for (nint i = 0; i < len(v); i++) {
        total += v[i];
    }
    return fmt.Sprint(s, " first=", v[0], " total=", total);
}

partial interface named<ΔT> {
    //  Type constraints: ~struct{ n int } | ~[2]int
    // Derived operators: none
    @string Name();
}

partial struct Pair /*[2]nint*/;

public static @string Name(this Pair p) {
    p = p.Clone();

    return fmt.Sprint("pair", p[0], p[1]);
}

partial struct Box {
    internal nint n;
}

public static @string Name(this Box b) { return fmt.Sprint("box", b.n); }

internal static partial @string describe<T>(T v)
    where T : named<T>, new()
{ return "<"u8 + v.Name() + ">"u8; }

public static bool Same(this Pair p, Pair q) {
    p = p.Clone();
    q = q.Clone();

    return p == q;
}

public static bool Same(this Box b, Box c) { return b.n == c.n; }

internal partial interface same_T<T> /*dyn*/ {
    //  Type constraints: ~struct{ n int } | ~[2]int
    // Derived operators: none
    bool Same(T _);
}

internal static partial bool same<T>(T a, T b)
    where T : same_T<T>, new()
{
    return a.Same(b);
}

internal partial interface twins_T<T> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    bool Same(T _);
}

internal static partial bool twins<T>(T v)
    where T : twins_T<T>, IArray<nint>, new()
{
    v = v.ΔCopy();

    return v.Same(v) && len(v) == 2 && v[0] == v[1];
}

public static nint Key(this Pair p) {
    p = p.Clone();

    return p[0];
}

public static @string Key(this Box b) { return fmt.Sprint(b.n); }

public static Pair With(this Pair p, nint k) {
    p = p.Clone();

    return new Pair(new nint[]{p[1], k}.array());
}

public static Box With(this Box b, nint k) { return new Box(b.n + k); }

internal partial interface keyOf_T<K> /*dyn*/ {
    //  Type constraints: ~struct{ n int } | ~[2]int
    // Derived operators: none
    K Key();
}

internal static partial K keyOf<K, T>(T v)
    where T : keyOf_T<K>, new()
{
    return v.Key();
}

internal partial interface with_T<K, T> /*dyn*/ {
    //  Type constraints: ~struct{ n int } | ~[2]int
    // Derived operators: none
    T With(K _);
}

internal static partial T with<K, T>(T v, K k)
    where T : with_T<K, T>, new()
{
    return v.With(k);
}

internal partial interface keyOne_T<K> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    K Key();
}

internal static partial (K, nint) keyOne<K, T>(T v)
    where T : keyOne_T<K>, IArray<nint>, new()
{
    v = v.ΔCopy();

    return (v.Key(), len(v));
}

partial interface holder_T<K> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    K Key();
}

partial struct holder<K, T>
    where T : holder_T<K>, IArray<nint>, new()
{
    internal T v = builtin.ArrayZero<T, nint>(2);
}

internal static partial K key<K, T>(this holder<K, T> h)
    where T : holder_T<K>, IArray<nint>, new()
{ return h.v.Key(); }

internal static void main() {
    fmt.Println(sumArray(new Tri(new nint[]{1, 2, 3}.array())));
    fmt.Println(sumSlice(new Ints(new nint[]{4, 5, 6, 7}.slice())));
    fmt.Println(describe(new Pair(new nint[]{8, 9}.array())));
    fmt.Println(describe(new Box(10)));
    fmt.Println(same(new Pair(new nint[]{1, 2}.array()), new Pair(new nint[]{1, 2}.array())), same(new Box(3), new Box(4)), twins(new Pair(new nint[]{5, 5}.array())), twins(new Pair(new nint[]{5, 6}.array())));
    fmt.Println(keyOf<nint, Pair>(new Pair(new nint[]{1, 2}.array())), keyOf<@string, Box>(new Box(3)));
    fmt.Println(with<nint, Pair>(new Pair(new nint[]{2, 3}.array()), 4), with<nint, Box>(new Box(1), 1));
    var (ᴛ1, ᴛ2) = keyOne<nint, Pair>(new Pair(new nint[]{7, 8}.array()));
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(new holder<nint, Pair>(new Pair(new nint[]{9, 1}.array())).key());
}

} // end main_package
