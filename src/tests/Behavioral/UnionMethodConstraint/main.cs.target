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

internal static @string describe<T>(T v)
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

internal static bool same<T>(T a, T b)
    where T : same_T<T>, new()
{
    return a.Same(b);
}

internal partial interface twins_T<T> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    bool Same(T _);
}

internal static bool twins<T>(T v)
    where T : twins_T<T>, IArray<nint>, new()
{
    return v.Same(v) && len(v) == 2 && v[0] == v[1];
}

internal static void main() {
    fmt.Println(sumArray(new Tri(new nint[]{1, 2, 3}.array())));
    fmt.Println(sumSlice(new Ints(new nint[]{4, 5, 6, 7}.slice())));
    fmt.Println(describe(new Pair(new nint[]{8, 9}.array())));
    fmt.Println(describe(new Box(10)));
    fmt.Println(same(new Pair(new nint[]{1, 2}.array()), new Pair(new nint[]{1, 2}.array())), same(new Box(3), new Box(4)), twins(new Pair(new nint[]{5, 5}.array())), twins(new Pair(new nint[]{5, 6}.array())));
}

} // end main_package
