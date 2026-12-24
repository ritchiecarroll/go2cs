namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface key<ΔT> {
    //  Type constraints: ~[4]byte
    // Derived operators: none
}

partial interface mixed<ΔT> {
    //  Type constraints: []int | [3]int
    // Derived operators: none
}

partial struct cell {
    internal nint n;
    internal array<@string> tags = new(2);
}

partial struct named /*[4]byte*/;

partial struct A<T>
    where T : /* mixed */ IArray<nint>, new()
{
    internal T val = GoArrayZero.Of<T>(3);
}

partial struct set<K>
    where K : /* key */ IArray<byte>, new()
{
    internal K last = GoArrayZero.Of<K>(4);
    internal map<K, nint> m;
    internal channel<K> ch;
}

partial struct outer<K>
    where K : /* key */ IArray<byte>, new()
{
    internal @string name;
    internal set<K> @in;
    internal array<K> two = new(2, () => GoArrayZero.Of<K>(4));
}

partial struct embeds<K>
    where K : /* key */ IArray<byte>, new()
{
    /*embed*/ internal set<K> set;
    internal nint extra;
}

partial struct grid<T>
    where T : /* ~[2][3]int */ IArray<array<nint>>, new()
{
    internal T g = GoArrayZero.Of<T>(2, 3);
}

partial struct cells<T>
    where T : /* ~[2]go2cs/ConstraintArrayLength.cell */ IArray<cell>, new()
{
    internal T c = GoArrayZero.Of<T>(2);
}

internal static void reset<K>(this ref set<K> s)
    where K : /* key */ IArray<byte>, new()
{
    K z = GoArrayZero.Of<K>(4);
    global::go.golib.GoValueAssign.CopyInto(ref s.last, z);
}

internal static ж<set<K>> add<K>(this ж<set<K>> Ꮡs, K k)
    where K : /* key */ IArray<byte>, new()
{
    k = k.ΔCopy();
    ref var s = ref Ꮡs.DerefOrNull();

    if (s.m == nil) {
        s.m = new map<K, nint>();
    }
    s.m[k]++;
    global::go.golib.GoValueAssign.CopyInto(ref s.last, k);
    return Ꮡs;
}

internal static (K k, bool ok) find<K>(this ref set<K> s, nint n)
    where K : /* key */ IArray<byte>, new()
{
    K k = GoArrayZero.Of<K>(4);
    bool ok = default;

    foreach (var (kᴛ1, v) in s.m) {
        var kΔ1 = kᴛ1.ΔCopy();

        if (v == n) {
            return (kΔ1, true);
        }
    }
    return (k, ok);
}

internal static (K, bool) closed<K>(this ref set<K> s)
    where K : /* key */ IArray<byte>, new()
{
    s.ch = new channel<K>(1, ChanCargo.Of(null, GoArrayZero.DimsOf<K>(4)));
    close(s.ch);
    var (k, ok) = ᐸꟷ(s.ch, ꟷ);
    return (k, ok);
}

internal static (ж<K>, slice<K>, /*[2]*/ array<K>, K) fresh<K>(this set<K> s)
    where K : /* key */ IArray<byte>, new()
{
    ref var zero = ref heap(GoArrayZero.Of<K>(4), out var Ꮡzero);
    var p = GoArrayZero.New<K>(4);
    (p.ValueSlot)[1] = 7;
    var list = new slice<K>(2, () => GoArrayZero.Of<K>(4));
    list[1][2] = 8;
    array<K> two = new(2, () => GoArrayZero.Of<K>(4));
    two[1][3] = 9;
    var byName = new map<@string, K>{};
    var byNameʗ1 = byName;
    return (p, list, two.Clone(), func([GoFunc("set[...].fresh.func1")] K () => {
        Ꮡzero.ValueSlot[0] = 5;
        return byNameʗ1["none", () => GoArrayZero.Of<K>(4)].ΔCopy();
    })());
}

internal static (set<K>, ж<outer<K>>, slice<set<K>>) nested<K>(this set<K> s)
    where K : /* key */ IArray<byte>, new()
{
    set<K> a = new();
    a.last[0]++;
    var b = @new<outer<K>>();
    b.@in.last[1]++;
    b.two[1][1]++;
    var c = new slice<set<K>>(2, () => new());
    c[1].last[2]++;
    return (a, b, c);
}

internal static (nint, nint, T) lens<T>()
    where T : /* mixed */ IArray<nint>, new()
{
    A<T> a = new();
    var b = new A<T>();
    return (len(a.val), len(b.val), a.val.ΔCopy());
}

internal static nint size<T>(this A<T> a)
    where T : /* mixed */ IArray<nint>, new()
{ return len(a.val); }

internal static (K, ж<K>, nint) literals<K, Kᴀ>()
    where K : /* key */ IArray<byte>, new()
    where Kᴀ : IGoArrayDims
{
    var a = GoArrayZero.Of<K, Kᴀ>();
    var b = Ꮡ(GoArrayZero.Of<K, Kᴀ>());
    (a[1], (b.ValueSlot)[2]) = (1, 2);
    return (a, b, len(GoArrayZero.Of<K, Kᴀ>()));
}

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static (K, slice<K>) empty<K>(this ref set<K> s)
    where K : /* key */ IArray<byte>, new()
{ return (GoArrayZero.Of<K>(4), slice<K>([GoArrayZero.Of<K>(4), s.last.ΔCopy()])); }

partial interface row<ΔT> {
    //  Type constraints: ~[3]int
    // Derived operators: none
}

partial struct table<R, T>
    where R : /* row */ IArray<nint>, new()
    where T : /* ~[2]R */ IArray<R>, new()
{
    internal T rows = GoArrayZero.Of<T>(2, 3);
}

partial struct tables<R>
    where R : /* row */ IArray<nint>, new()
{
    internal array<array<R>> rows = new(2, () => new(2, () => GoArrayZero.Of<R>(3)));
}

partial struct rowOrSlice<E, T>
    where E : /* interface{[]int | [3]int} */ IArray<nint>, new()
    where T : /* ~[2]E */ IArray<E>, new()
{
    internal T v = GoArrayZero.Of<T>(2, 3);
}

internal static (T, ж<T>) fresh<R, T>(this table<R, T> t)
    where R : /* row */ IArray<nint>, new()
    where T : /* ~[2]R */ IArray<R>, new()
{ return (GoArrayZero.Of<T>(2, 3), GoArrayZero.New<T>(2, 3)); }

public static (K k, nint n) Exported<K, Kᴀ>()
    where K : /* key */ IArray<byte>, new()
    where Kᴀ : IGoArrayDims
{
    K k = GoArrayZero.Of<K, Kᴀ>();
    nint n = default;

    n = len(k);
    return (k, n);
}

internal static void main() {
    A<array<nint>> a = new();
    a.val[2] = 5;
    var b = a.ΔClone();
    b.val[0] = 1;
    fmt.Println(a.ΔClone(), b.ΔClone(), a.size(), len(a.val));
    A<slice<nint>> s = default;
    fmt.Println(s.val == nil, s.size(), new A<slice<nint>>([1]));
    var (ᴛ1, ᴛ2, ᴛ3) = lens<array<nint>>();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = lens<slice<nint>>();
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);

    var k = Ꮡ(new set<array<byte>>());
    fmt.Println(k.last, k.m == nil);
    k.add(array<byte>([1, 2, 3, 4])).reset();
    fmt.Println(k.last, k.m.OrTypedNilKeyDims([4L]));
    var (ᴛ7, ᴛ8) = k.find(1);
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = k.find(2);
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = k.closed();
    fmt.Println(ᴛ11, ᴛ12);
    var (p, list, two, miss) = k.fresh();
    fmt.Println(p.Value, list.OrTypedNil(4L), two, miss);
    var (x, y, z) = k.nested();
    fmt.Println(x.last, y.@in.last, y.two, z[0].last, z[1].last);

    set<named> n = new();
    n.last[3] = 1;
    fmt.Println(n.last);
    var (ᴛ13, ᴛ14) = n.find(1);
    fmt.Println(ᴛ13, ᴛ14);

    outer<array<byte>> o = new();
    o.two[0][0] = 1;
    o.@in.last[1] = 2;
    fmt.Println(o.two, o.@in.last);
    var os = new slice<outer<array<byte>>>(2, () => new());
    os[1].@in.last[3] = 3;
    fmt.Println(os[0].@in.last, os[1].@in.last, os[1].two);
    var m = new map<@string, set<array<byte>>>{};
    fmt.Println(m["none"].last.Clone(), @new<set<array<byte>>>().last.Clone());

    ref var e = ref heap(new embeds<array<byte>>(), out var Ꮡe);
    e.last[2] = 6;
    Ꮡe.of(embeds<array<byte>>.Ꮡset).add(array<byte>(4, [9]));
    fmt.Println(e.last, e.extra, new embeds<array<byte>>(extra: 1).last);

    grid<array<array<nint>>> g = new();
    g.g[1][2] = 4;
    fmt.Println(g);
    cells<array<cell>> c = new();
    c.c[1].tags[1] = "t";
    fmt.Println(c, len(c.c[0].tags));
    var (ᴛ15, ᴛ16) = Exported<array<byte>, ᴀ4>();
    fmt.Println(ᴛ15, ᴛ16);
    table<array<nint>, array<array<nint>>> t = new();
    t.rows[1][2] = 3;
    var (u, v) = t.fresh();
    v.Value[1][1] = 4;
    fmt.Println(t, u, v.Value, new tables<array<nint>>());
    rowOrSlice<array<nint>, array<array<nint>>> w = new();
    w.v[0][1] = 5;
    fmt.Println(w, new rowOrSlice<slice<nint>, array<slice<nint>>>().v[0] == nil);
    var (la, lb, ln) = literals<array<byte>, ᴀ4>();
    fmt.Println(la, lb.Value, ln);
    var (ᴛ17, ᴛ18) = k.empty();
    fmt.Println(ᴛ17, ᴛ18.OrTypedNil(4L));
    var (na, nb, nn) = literals<named, ᴀnone>();
    fmt.Println(na, nb.Value, nn);

    fmt.Println(new set<array<byte>>().last == new byte[]{}.array(4), a == A2(a));
}

public static A<array<nint>> A2(A<array<nint>> a) {
    a = a.ΔClone();

    return a.ΔClone();
}

} // end main_package
