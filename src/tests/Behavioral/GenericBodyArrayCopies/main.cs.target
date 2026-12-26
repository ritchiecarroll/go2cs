namespace go;

using fmt = fmt_package;
using maps = maps_package;
using slices = slices_package;
using sort = sort_package;
using Δsync = sync_package;
using iter = iter_package;

partial class main_package {

partial struct A {
    public array<nint> Arr = new(2);
}

partial struct Box<T> {
    internal T v;
}

public static T Get<T>(this Box<T> b) { return b.v.ΔCopy(); }
public static void Set<T>(this ref Box<T> b, T v) { b.v = v.ΔCopy(); }

public static Box<T> Copy<T>(this Box<T> b) {
    b = b.ΔClone();

    var c = b;
    return c;
}

internal static V lookup<K, V, Vᴀ>(map<K, V> m, K k)
    where Vᴀ : IGoArrayDims
{ return m[k, () => GoArrayZero.Of<V, Vᴀ>()].ΔCopy(); }

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static T at<T>(slice<T> s, nint i) { return s[i].ΔCopy(); }

internal static T first<T>(slice<T> s) {
    var x = s[0].ΔCopy();
    return x;
}

internal static void store<T>(ref T dst, T v) { dst = v.ΔCopy(); }

internal static void dup<T>(slice<T> s) { s[1] = s[0].ΔCopy(); }

public static ж<T> Ptr<T>(T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    return Ꮡv;
}

internal static ж<T> ptrOf<T>(slice<T> s) { return Ptr(s[0]); }

internal static slice<ж<T>> ptrs<T>(slice<T> s) {
    slice<ж<T>> @out = default;
    foreach (var (_, vᴛ1) in range(s)) {
        ref var v = ref heap(vᴛ1.ΔCopy(), out var Ꮡv);

        @out = append(@out, Ꮡv);
    }
    return @out;
}

internal static T send<T>(slice<T> s) {
    var ch = new channel<T>(1);
    ch.ᐸꟷ(s[0].ΔCopy());
    return ᐸꟷ(ch);
}

internal static Box<T> wrap<T>(slice<T> s) { return new Box<T>(s[0].ΔCopy()); }

internal static Box<T> boxes<T>(Box<T> b) {
    b = b.ΔClone();

    var c = b;
    return c;
}

internal static T setFirst<T>(T a)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    a = a.ΔCopy();

    var b = a.ΔCopy();
    b[0] = 9;
    return a;
}

partial struct Stack<E> {
    internal slice<E> items;
}

public static void Push<E>(this ref Stack<E> s, E v) { s.items = append(s.items, v.ΔCopy()); }
public static E Top<E>(this ref Stack<E> s) { return s.items[len(s.items) - 1].ΔCopy(); }

partial struct Wrap<E> {
    public E V;
}

internal static ж<Wrap<E>> hold<E>(Wrap<E> pʗp) {
    ref var p = ref heap(pʗp.ΔClone(), out var Ꮡp);

    return Ꮡp;
}

internal static any toAny<T, Tᴀ>(T x)
    where Tᴀ : IGoArrayDims
{
    x = x.ΔCopy();

    return ((any)(x).OrTypedNilOf<T, Tᴀ>());
}

internal static any boxThenWrite<T, Tᴀ>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    t = t.ΔCopy();

    var x = ((any)(t.ΔCopy()).OrTypedNilOf<T, Tᴀ>());
    t[0] = 9;
    return x;
}

partial struct Tally<T>
    where T : /* ~[2]int */ IArray<nint>, new()
{
    internal T v;
}

internal static void bump<T>(this ref Tally<T> t)
    where T : /* ~[2]int */ IArray<nint>, new()
{ t.v[0]++; }

internal static void bumpParam<T>(Tally<T> t)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    t = t.ΔClone();

    t.bump();
}

internal static T firstField<T>(Tally<T> t)
    where T : /* ~[2]int */ IArray<nint>, new()
{ return t.v.ΔCopy(); }

internal static array<nint> shared = new(2);

internal static void writeShared() { shared[0] = 9; }

internal static nint readAfterCall<T>(T t)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    t = t.ΔCopy();

    writeShared();
    return t[0];
}

internal static nint /*s*/ rangeWrites<T>(T a)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    nint s = default;
    a = a.ΔCopy();

    foreach (var (i, x) in range(a.ΔCopy())) {
        a[1 - i] = 100;
        s += x;
    }
    return s;
}

internal static nint /*s*/ rangeReads<T>(T a)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    nint s = default;

    foreach (var (_, x) in range(a)) {
        s += x;
    }
    return s;
}

internal static array<nint> later = new(2);

internal static nint mutLater() {
    later[0] = 9;
    return 0;
}

internal static T pick<T>(T x, nint _) {
    x = x.ΔCopy();

    return x;
}

partial struct setter<T> {
    internal T v;
}

internal static void set<T>(this ref setter<T> r, T x, nint _) { r.v = x.ΔCopy(); }

internal static partial T laterArg<T>(T x, Func<nint> m) {
    x = x.ΔCopy();

    return pick(x, m());
}

internal static partial T laterMethod<T>(T x, Func<nint> m) {
    x = x.ΔCopy();

    var r = new setter<T>(v: x.ΔCopy());
    r.set(x, m());
    return r.v.ΔCopy();
}

internal static partial T laterFunc<T>(T x, Func<nint> m) {
    x = x.ΔCopy();

    var f = pick<T>;
    return f(x, m());
}

internal static partial nint /*n*/ gotoBack<T>(T x, T want, Func<nint> m) {
    nint n = default;
    x = x.ΔCopy();
    want = want.ΔCopy();

    nint i = 0;
loop:
    if (AreEqual(x, want)) {
        n++;
    }
    if (i < 1) {
        i++;
        m();
        goto loop;
    }
    return n;
}

internal static slice<array<nint>> laterS = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);

internal static nint mutLaterS() {
    laterS[0][0] = 9;
    return 0;
}

internal static partial T bindLater<T>(slice<T> s, Func<nint> m) {
    var v = s[0].ΔCopy();
    return pick(v, m());
}

internal static bool bindPtr<T>(slice<T> s, ref array<nint> p, T want) {
    want = want.ΔCopy();

    var v = s[0].ΔCopy();
    p[0] = 9;
    return AreEqual(v, want);
}

internal static bool bindSlice<T>(slice<T> s, slice<nint> raw, T want) {
    want = want.ΔCopy();

    var v = s[0].ΔCopy();
    raw[0] = 9;
    return AreEqual(v, want);
}

internal static bool bindAssert<T, Tᴀ>(slice<T> s, T want)
    where Tᴀ : IGoArrayDims
{
    want = want.ΔCopy();

    var v = s[0].ΔCopy();
    var (p, ok) = ((any)(Ꮡ(s, 0).OrTypedNilOfArg<T, Tᴀ>()))._<ж<array<nint>>>(ᐧ, 2); if (ok) {
        p.Value[0] = 9;
    }
    return AreEqual(v, want);
}

internal static T viaCommaOk<T, Tᴀ>(map<@string, T> m, @string k)
    where Tᴀ : IGoArrayDims
{
    var (v, ok) = m[k, () => GoArrayZero.Of<T, Tᴀ>(), ꟷ].ΔCopy();
    if (!ok) {
        T z = GoArrayZero.Of<T, Tᴀ>();
        return z;
    }
    return v;
}

internal static T viaAssert<T, Tᴀ>(any a)
    where Tᴀ : IGoArrayDims
{
    var v = a._<T>(Tᴀ.Dims);
    return v.ΔCopy();
}

internal static T viaAssertOk<T, Tᴀ>(any a)
    where Tᴀ : IGoArrayDims
{
    var (v, _) = a._<T>(ᐧ, Tᴀ.Dims);
    return v.ΔCopy();
}

internal static T viaSwitch<T, Tᴀ>(any a)
    where Tᴀ : IGoArrayDims
{
    switch (a.type()) {
    case {} Δv when Δv._<T>(out var v, Tᴀ.Dims): {
        v = v.ΔCopy();
        return v;
    }}
    T z = GoArrayZero.Of<T, Tᴀ>();
    return z;
}

internal static T switchWrite<T, Tᴀ>(any x)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    switch (x.type()) {
    case {} Δv when Δv._<T>(out var v, Tᴀ.Dims): {
        v = v.ΔCopy();
        v[0] = 9;
        return v;
    }}
    T zero = GoArrayZero.Of<T, Tᴀ>();
    return zero;
}

internal static ж<T> switchAddress<T, Tᴀ>(any x)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    switch (x.type()) {
    case {} Δvᴛ1 when Δvᴛ1._<T>(out var vᴛ1, Tᴀ.Dims): {
        ref var v = ref heap(vᴛ1.ΔCopy(), out var Ꮡv);
        var p = Ꮡv;
        (p.ValueSlot)[0] = 8;
        return p;
    }}
    return default;
}

internal static slice<T> clauseCapture<T>(T start)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    slice<Func<T>> fs = default;
    for (var aᴛ1 = start.ΔCopy(); aᴛ1[0] < 3; aᴛ1[0]++) {
        ref var a = ref heap<T>(out var Ꮡa);
        a = aᴛ1.ΔCopy();
        fs = append(fs, [GoFunc("clauseCapture[...].func1")] T () => Ꮡa.ValueSlot.ΔCopy());
        a[1] += 10;
        aᴛ1 = a.ΔCopy();
    }
    slice<T> @out = default;
    foreach (var (_, f) in range(fs)) {
        @out = append(@out, f());
    }
    return @out;
}

internal static void addTen(ref nint p) { p += 10; }

internal static slice<T> clauseAddressWrite<T>(T start)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    slice<Func<T>> fs = default;
    for (var aᴛ1 = start.ΔCopy(); aᴛ1[0] < 3; aᴛ1[0]++) {
        ref var a = ref heap<T>(out var Ꮡa);
        a = aᴛ1.ΔCopy();
        fs = append(fs, [GoFunc("clauseAddressWrite[...].func1")] T () => Ꮡa.ValueSlot.ΔCopy());
        addTen(ref a[1]);
        aᴛ1 = a.ΔCopy();
    }
    slice<T> @out = default;
    foreach (var (_, f) in range(fs)) {
        @out = append(@out, f());
    }
    return @out;
}

partial struct cell {
    internal nint i, n;
}

internal static slice<T> clauseElemField<T>(T start)
    where T : /* ~[2]go2cs/GenericBodyArrayCopies.cell */ IArray<cell>, new()
{
    slice<Func<T>> fs = default;
    for (var aᴛ1 = start.ΔCopy(); aᴛ1[0].i < 3; aᴛ1[0].i++) {
        ref var a = ref heap<T>(out var Ꮡa);
        a = aᴛ1.ΔCopy();
        fs = append(fs, [GoFunc("clauseElemField[...].func1")] T () => Ꮡa.ValueSlot.ΔCopy());
        a[1].n += 10;
        aᴛ1 = a.ΔCopy();
    }
    slice<T> @out = default;
    foreach (var (_, f) in range(fs)) {
        @out = append(@out, f());
    }
    return @out;
}

internal static slice<T> clauseElemFieldAddr<T>(T start)
    where T : /* ~[2]go2cs/GenericBodyArrayCopies.cell */ IArray<cell>, new()
{
    slice<Func<T>> fs = default;
    for (var aᴛ1 = start.ΔCopy(); aᴛ1[0].i < 3; aᴛ1[0].i++) {
        ref var a = ref heap<T>(out var Ꮡa);
        a = aᴛ1.ΔCopy();
        fs = append(fs, [GoFunc("clauseElemFieldAddr[...].func1")] T () => Ꮡa.ValueSlot.ΔCopy());
        addTen(ref a[1].n);
        aᴛ1 = a.ΔCopy();
    }
    slice<T> @out = default;
    foreach (var (_, f) in range(fs)) {
        @out = append(@out, f());
    }
    return @out;
}

partial struct A3 /*[3]nint*/;

public static void Put(this A3 a, ж<@string> Ꮡout) {
    a = a.Clone();
    ref var @out = ref Ꮡout.DerefOrNull();

    @out = fmt.Sprint((array<nint>)a);
}

partial interface putter {
    void Put(ж<@string> @out);
}

internal static void deferRecv<T>(T a, Action w, ж<@string> @out)
    where T : putter { GoFrame ᒐ = default; try
{
    a = a.ΔCopy();

    defer(a.ΔCopy().Put, @out, ref ᒐ);
    w();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferBoundRecv<T>(slice<T> s, Action w, ж<@string> @out)
    where T : putter { GoFrame ᒐ = default; try
{
    var x = s[0].ΔCopy();
    var xʗ1 = x;
    defer(xʗ1.ΔCopy().Put, @out, ref ᒐ);
    w();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static T clausePrev<T, Tᴀ>(T start)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    start = start.ΔCopy();

    T prev = GoArrayZero.Of<T, Tᴀ>();
    for (var b = start.ΔCopy(); b[0] < 3; b[0]++) {
        global::go.golib.GoValueAssign.CopyInto(ref prev, b);
    }
    return prev;
}

internal static slice<any> keep(slice<any> kept, any x) { return append(kept, x); }

internal static slice<any> clauseKeepAny<T, Tᴀ>(T start)
    where T : /* ~[2]int */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    start = start.ΔCopy();

    slice<any> kept = default;
    for (var b = start.ΔCopy(); b[0] < 3; b[0]++) {
        kept = keep(kept, b.ΔCopy());
    }
    return kept;
}

internal static (ж<K>, ж<V>) mapPtrs<K, V>(map<K, V> m) {
    ж<K> pk = default;
    ж<V> pv = default;
    foreach (var (kᴛ1, vᴛ1) in m) {
        ref var k = ref heap(kᴛ1.ΔCopy(), out var Ꮡk);
        ref var v = ref heap(vᴛ1.ΔCopy(), out var Ꮡv);

        (pk, pv) = (Ꮡk, Ꮡv);
    }
    return (pk, pv);
}

internal static slice<ж<T>> chanPtrs<T>(channel<T> c) {
    slice<ж<T>> @out = default;
    foreach (var iᴛ1 in c) {
        ref var v = ref heap(iᴛ1, out var Ꮡv);

        @out = append(@out, Ꮡv);
    }
    return @out;
}

partial struct Cell<T> {
    internal T v;
}

internal static slice<ж<Cell<T>>> cellPtrs<T>(slice<Cell<T>> s) {
    slice<ж<Cell<T>>> @out = default;
    foreach (var (_, vᴛ1) in range(s)) {
        ref var c = ref heap(vᴛ1.ΔClone(), out var Ꮡc);

        @out = append(@out, Ꮡc);
    }
    return @out;
}

internal static void main() {
    var m = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["k"] = array<nint>([1, 2])}, 2);
    var r = lookup<@string, array<nint>, ᴀ2>(m, (@string)"k");
    r[0] = 9;
    fmt.Println("map read returned as T:", m["k", () => new array<nint>(2)], r);

    var b = new Box<array<nint>>(array<nint>([1, 2]));
    var g = b.Get();
    g[0] = 9;
    fmt.Println("method field read:", b.v, g);

    var s = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var e = at(s, 0);
    e[0] = 9;
    fmt.Println("slice element returned:", s[0], e);

    var f = first(s);
    f[0] = 9;
    fmt.Println("slice element through a local:", s[0], f);

    array<nint> d = new(2);
    var src = array<nint>([1, 2]);
    store(ref d, src);
    d[0] = 9;
    fmt.Println("store through a pointer:", src, d);

    var s2 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    dup(s2);
    s2[1][0] = 9;
    fmt.Println("element to element:", s2[0], s2[1]);

    var s3 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var p = ptrOf(s3);
    p.Value[0] = 9;
    fmt.Println("address of a parameter, generic caller:", s3[0], p.Value);

    var s4 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var ps = ptrs(s4);
    ps[0].Value[0] = 9;
    fmt.Println("address of a range value:", s4[0], ps[0].Value);

    var s5 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var c = send(s5);
    c[0] = 9;
    fmt.Println("channel send:", s5[0], c);

    var s6 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var w = wrap<array<nint>>(s6);
    w.v[0] = 9;
    fmt.Println("composite element:", s6[0], w.v);

    var b7 = new Box<array<nint>>(array<nint>([1, 2]));
    var c7 = boxes<array<nint>>(b7);
    c7.v[0] = 9;
    fmt.Println("generic struct copied in a generic body:", b7.v, c7.v);

    var b8 = new Box<array<nint>>(array<nint>([1, 2]));
    var c8 = b8.Copy();
    c8.v[0] = 9;
    fmt.Println("generic struct copied by its own method:", b8.v, c8.v);

    fmt.Println("array core type:", setFirst(array<nint>([1, 2])));

    var ka = array<nint>([1, 2]);
    var k1 = Ptr<array<nint>>(ka);
    var kf = Ptr<array<nint>>;
    var k2 = kf(ka);
    ka[0] = 7;
    fmt.Println("explicit instantiation:", ka, k1.Value, k2.Value);

    var sa = array<nint>([1, 2]);
    var b9 = new Box<array<nint>>();
    b9.Set(sa);
    sa[0] = 9;
    var g9 = b9.Get();
    g9[1] = 8;
    fmt.Println("generic method set and get:", sa, b9.v, g9);

    var st = Ꮡ(new Stack<array<nint>>());
    var pa = array<nint>([9, 2]);
    st.Push(pa);
    pa[0] = 5;
    var top = st.Top();
    top[1] = 7;
    fmt.Println("generic method push and top:", pa, st.items[0], top);

    var bs = new Box<A>();
    var @as = new A(array<nint>([1, 2]));
    bs.Set(@as);
    @as.Arr[0] = 6;
    var gs = bs.Get();
    gs.Arr[1] = 9;
    fmt.Println("generic method, struct element:", @as, bs.v, gs);

    var wv = new Wrap<array<nint>>(array<nint>([1, 2]));
    var h = hold(wv);
    wv.V[0] = 9;
    fmt.Println("parameter type containing T:", wv.V, h.V);

    var ca = array<nint>([1, 2]);
    var xa = toAny<array<nint>, ᴀ2>(ca);
    ca[0] = 4;
    fmt.Println("explicit any in a generic body:", ca.Clone(), xa);
    fmt.Println("explicit any, then a write to the parameter:", boxThenWrite<array<nint>, ᴀ2>(array<nint>([1, 2])));
    var ta = new Tally<array<nint>>(array<nint>([1, 2]));
    bumpParam(ta);
    var ff = firstField(ta);
    ff[1] = 9;
    fmt.Println("pointer method on a value parameter, then a field read:", ta.v, ff);

    var orig = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var cl = slices.Clone<slice<array<nint>>, array<nint>>(orig);
    cl[0][0] = 9;
    fmt.Println("slices.Clone:", orig[0], cl[0]);

    var ins = slices.Insert(GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 6])}.slice(), 2), 0, orig[1].Clone());
    ins[0][0] = 9;
    fmt.Println("slices.Insert:", orig[1], ins[0]);

    var del = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    var kept = del[2].Clone();
    del = slices.Delete<slice<array<nint>>, array<nint>>(del, 0, 1);
    del[1][0] = 9;
    fmt.Println("slices.Delete:", kept, del.OrTypedNil(2L));

    var rv = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    slices.Reverse<slice<array<nint>>, array<nint>>(rv);
    rv[0][0] = 9;
    fmt.Println("slices.Reverse:", rv.OrTypedNil(2L));

    var so = GoReflect.WithElemDims(new array<nint>[]{array<nint>([3, 4]), array<nint>([1, 2])}.slice(), 2);
    var soʗ1 = so;
    sort.Slice(so.OrTypedNil(2L), [GoFunc("main.func1")] (nint i, nint j) => soʗ1[i][0] < soʗ1[j][0]);
    so[0][0] = 9;
    fmt.Println("sort.Slice:", so.OrTypedNil(2L));

    var mv = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    var mc = maps.Clone<map<@string, array<nint>>, @string, array<nint>>(mv);
    var x = mc["a", () => new array<nint>(2)].Clone();
    x[0] = 9;
    fmt.Println("maps.Clone:", mv["a", () => new array<nint>(2)], mc["a", () => new array<nint>(2)]);

    var vals = slices.Collect(maps.Values<map<@string, array<nint>>, @string, array<nint>>(mv));
    vals[0][0] = 9;
    fmt.Println("maps.Values:", mv["a", () => new array<nint>(2)], vals[0]);

    var all = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    // for _, v := range slices.All(all)
    var seqᴛ1 = slices.All<slice<array<nint>>, array<nint>>(all);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (nint _Δp0, [GoArrayDims(2)] array<nint> v) => {
        v = v.Clone();
        rangeᴛ1.Enter();
        v[0] = 9;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println("slices.All:", all[0]);

    ref var sm = ref heap(new Δsync.Map(), out var Ꮡsm);
    Ꮡsm.Store("a", array<nint>([1, 2]));
    var (l1, _) = Ꮡsm.Load("a");
    var a1 = l1._<array<nint>>(2);
    a1[0] = 9;
    var (l2, _) = Ꮡsm.Load("a");
    fmt.Println("sync.Map:", l2, a1.Clone());

    var sv = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var cv = slices.Collect(slices.Values<slice<array<nint>>, array<nint>>(sv));
    cv[0][0] = 9;
    fmt.Println("slices.Values:", sv[0], cv[0]);

    var mf = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var mx = slices.MaxFunc(mf, [GoFunc("main.func2")] ([GoArrayDims(2)] array<nint> a, [GoArrayDims(2)] array<nint> bΔ1) => {
        a = a.Clone();
        bΔ1 = bΔ1.Clone();
        return a[0] - bΔ1[0];
    });
    mx[0] = 9;
    fmt.Println("slices.MaxFunc:", mf[1], mx);

    var mm = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    var cp = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2);
    maps.Copy<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(cp, mm);
    fmt.Println("maps.Copy:", mm["a", () => new array<nint>(2)], cp["a", () => new array<nint>(2)]);

    var ks = GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2);
    var keys = slices.Collect(maps.Keys<map<array<nint>, bool>, array<nint>, bool>(ks));
    keys[0][0] = 9;
    fmt.Println("maps.Keys:", ks[array<nint>([1, 2])], keys[0]);

    var rep = slices.Repeat<slice<array<nint>>, array<nint>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2), 2);
    rep[0][0] = 9;
    fmt.Println("slices.Repeat:", rep.OrTypedNil(2L));

    var cc = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var con = slices.Concat<slice<array<nint>>, array<nint>>(cc, cc);
    con[0][0] = 9;
    fmt.Println("slices.Concat:", cc[0], con.OrTypedNil(2L));

    ref var ov = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡov);
    var ovʗ1 = ov;
    var once = Δsync.OnceValue([GoFunc("main.func3")] [return: GoSigDims("func()([2])")] array<nint> () => ovʗ1.Clone());
    var o1 = once();
    o1[0] = 9;
    fmt.Println("sync.OnceValue:", once(), o1.Clone());

    ref var sr = ref heap(new Δsync.Map(), out var Ꮡsr);
    Ꮡsr.Store("a", array<nint>([1, 2]));
    Ꮡsr.Range([GoFunc("main.func4")] (any k, any v) => {
        var a = v._<array<nint>>(2);
        a[0] = 9;
        return true;
    });
    var (l3, _) = Ꮡsr.Load("a");
    fmt.Println("sync.Map.Range:", l3);

    var mi = new map<@string, nint>{["k"] = 1};
    nint ri = lookup<@string, nint, ᴀnone>(mi, (@string)"k");
    ri++;
    fmt.Println("near miss, int map read:", mi["k"], ri);
    var si = slice<nint>([1, 2]);
    dup(si);
    si[1] = 9;
    fmt.Println("near miss, int element to element:", si);

    shared.Assign(array<nint>([1, 2]));
    fmt.Println("read-only parameter, caller's array written by a call:", readAfterCall(shared), shared.Clone());
    var ra = array<nint>([1, 2]);
    fmt.Println("range over a type parameter's value:", rangeWrites(ra), rangeReads(ra), ra.Clone());

    later.Assign(array<nint>([1, 2]));
    fmt.Println("later argument runs code:", laterArg<array<nint>>(later, mutLater), later.Clone());
    later.Assign(array<nint>([1, 2]));
    fmt.Println("later argument, method:", laterMethod<array<nint>>(later, mutLater), later.Clone());
    later.Assign(array<nint>([1, 2]));
    fmt.Println("later argument, func value:", laterFunc<array<nint>>(later, mutLater), later.Clone());
    later.Assign(array<nint>([1, 2]));
    fmt.Println("goto back to a read:", gotoBack<array<nint>>(later, array<nint>([1, 2]), mutLater), later.Clone());

    laterS[0].Assign(array<nint>([1, 2]));
    fmt.Println("bound local, later argument runs code:", bindLater<array<nint>>(laterS, mutLaterS), laterS[0].Clone());
    var bs1 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    fmt.Println("bound local, write through a pointer:", bindPtr(bs1, ref bs1[0], array<nint>([1, 2])), bs1[0].Clone());
    var bs2 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    fmt.Println("bound local, write through a slice:", bindSlice(bs2, bs2[0][..], array<nint>([1, 2])), bs2[0].Clone());
    var bs3 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    fmt.Println("bound local, write after a type assertion:", bindAssert<array<nint>, ᴀ2>(bs3, array<nint>([1, 2])), bs3[0].Clone());

    var vm = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    var r1 = viaCommaOk<array<nint>, ᴀ2>(vm, "a");
    r1[0] = 9;
    any ia = array<nint>([1, 2]);
    var r2 = viaAssert<array<nint>, ᴀ2>(ia);
    r2[0] = 9;
    var r3 = viaAssertOk<array<nint>, ᴀ2>(ia);
    r3[0] = 9;
    var r4 = viaSwitch<array<nint>, ᴀ2>(ia);
    r4[0] = 9;
    fmt.Println("comma-ok, assertion and switch binds returned:", vm["a", () => new array<nint>(2)].Clone(), ia, r1.Clone(), r2.Clone(), r3.Clone(), r4.Clone());

    any swa = array<nint>([1, 2]);
    var sw = switchWrite<array<nint>, ᴀ2>(swa);
    var sp = switchAddress<array<nint>, ᴀ2>(swa);
    fmt.Println("type switch write, address:", sw.Clone(), sp.Value.Clone(), swa);
    fmt.Println("for clause captured, element write:", (clauseCapture(array<nint>([0, 5]))).OrTypedNil(2L));
    fmt.Println("for clause captured, address write:", (clauseAddressWrite(array<nint>([0, 5]))).OrTypedNil(2L));
    fmt.Println("for clause captured, element field write and address:", (clauseElemField(new cell[]{}.array(2))).OrTypedNil(2L), (clauseElemFieldAddr(new cell[]{}.array(2))).OrTypedNil(2L));

    ref var da = ref heap<A3>(new A3(new nint[]{1, 2, 3}.array()), out var Ꮡda);
    ref var dout = ref heap(new @string(), out var Ꮡdout);
    deferRecv(da, [GoFunc("main.func5")] () => {
        Ꮡda.Value[0] = 99;
    }, Ꮡdout);
    var ds = GoReflect.WithElemDims(new A3[]{new nint[]{1, 2, 3}.array()}.slice(), 3);
    ref var bout = ref heap(new @string(), out var Ꮡbout);
    var dsʗ1 = ds;
    deferBoundRecv(ds, [GoFunc("main.func6")] () => {
        dsʗ1[0][0] = 99;
    }, Ꮡbout);
    fmt.Println("deferred receiver, bound deferred receiver:", dout, bout);
    fmt.Println("for clause handed on, kept as any:", clausePrev<array<nint>, ᴀ2>(array<nint>([0, 1])), clauseKeepAny<array<nint>, ᴀ2>(array<nint>([0, 1])));

    var zm = GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, array<nint>>{[array<nint>([1, 2])] = array<nint>([3, 4])}, 2), 2);
    var (zk, zv) = mapPtrs(zm);
    (zk.Value[0], zv.Value[0]) = (5, 7);
    fmt.Println("address of a range key and value:", zk.Value, zv.Value, zm.OrTypedNilKeyDims([2L], 2L));

    var zch = new channel<array<nint>>(2, ChanCargo.Of(null, new nint[] { 2 }));
    zch.ᐸꟷ(array<nint>([1, 2]));
    zch.ᐸꟷ(array<nint>([3, 4]));
    close(zch);
    var zcps = chanPtrs(zch);
    zcps[0].Value[0] = 9;
    fmt.Println("address of a received range value:", zcps[0].Value, zcps[1].Value);

    var zcs = slice<Cell<array<nint>>>([new(array<nint>([1, 2]))]);
    var zcp = cellPtrs(zcs);
    zcp[0].v[0] = 4;
    fmt.Println("address of a range struct holding the parameter:", zcs[0], zcp[0].Value);

    constraintCopies();

    laterWrites();
    deferredReceivers();

    sameAssignment();

    namedResults();
}

} // end main_package
