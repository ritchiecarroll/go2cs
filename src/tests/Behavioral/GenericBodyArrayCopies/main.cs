namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using slices = slices_package;
using sort = sort_package;
using Δsync = sync_package;

partial class main_package {

partial struct A {
    public array<nint> Arr = new(2);
}

partial struct Box<T> {
    internal T v;
}

public static T Get<T>(this Box<T> b) { return b.v; }
public static void Set<T>(this ref Box<T> b, T v) { b.v = v; }

public static Box<T> Copy<T>(this Box<T> b) {
    var c = b;
    return c;
}

internal static V lookup<K, V>(map<K, V> m, K k) { return m[k]; }

internal static T at<T>(slice<T> s, nint i) { return s[i]; }

internal static T first<T>(slice<T> s) {
    var x = s[0];
    return x;
}

internal static void store<T>(ref T dst, T v) { dst = v; }

internal static void dup<T>(slice<T> s) { s[1] = s[0]; }

public static ж<T> Ptr<T>(T vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return Ꮡv;
}

internal static ж<T> ptrOf<T>(slice<T> s) { return Ptr(s[0]); }

internal static slice<ж<T>> ptrs<T>(slice<T> s) {
    slice<ж<T>> @out = default;
    foreach (var (_, vᴛ1) in range(s)) {
        ref var v = ref heap<T>(out var Ꮡv);
        v = vᴛ1;

        @out = append(@out, Ꮡv);
    }
    return @out;
}

internal static T send<T>(slice<T> s) {
    var ch = new channel<T>(1);
    ch.ᐸꟷ(s[0]);
    return ᐸꟷ(ch);
}

internal static Box<T> wrap<T>(slice<T> s) { return new Box<T>(s[0]); }

internal static Box<T> boxes<T>(Box<T> b) {
    var c = b;
    return c;
}

internal static T setFirst<T>(T a)
    where T : /* ~[2]int */ IArray<nint>, new()
{
    var b = a;
    b[0] = 9;
    return a;
}

internal static void main() {
    var m = new map<@string, array<nint>>{["k"] = array<nint>([1, 2])};
    var r = lookup(m, (@string)"k");
    r[0] = 9;
    fmt.Println("map read returned as T:", m["k", () => new array<nint>(2)].Clone(), r.Clone());

    var b = new Box<array<nint>>(array<nint>([1, 2]));
    var g = b.Get();
    g[0] = 9;
    fmt.Println("method field read:", b.v.Clone(), g.Clone());

    var s = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var e = at(s, 0);
    e[0] = 9;
    fmt.Println("slice element returned:", s[0].Clone(), e.Clone());

    var f = first(s);
    f[0] = 9;
    fmt.Println("slice element through a local:", s[0].Clone(), f.Clone());

    array<nint> d = new(2);
    var src = array<nint>([1, 2]);
    store(ref d, src.Clone());
    d[0] = 9;
    fmt.Println("store through a pointer:", src.Clone(), d.Clone());

    var s2 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    dup(s2);
    s2[1][0] = 9;
    fmt.Println("element to element:", s2[0].Clone(), s2[1].Clone());

    var s3 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var p = ptrOf(s3);
    p.Value[0] = 9;
    fmt.Println("address of a parameter, generic caller:", s3[0].Clone(), p.Value.Clone());

    var s4 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var ps = ptrs(s4);
    ps[0].Value[0] = 9;
    fmt.Println("address of a range value:", s4[0].Clone(), ps[0].Value.Clone());

    var s5 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var c = send(s5);
    c[0] = 9;
    fmt.Println("channel send:", s5[0].Clone(), c.Clone());

    var s6 = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var w = wrap<array<nint>>(s6);
    w.v[0] = 9;
    fmt.Println("composite element:", s6[0].Clone(), w.v.Clone());

    var b7 = new Box<array<nint>>(array<nint>([1, 2]));
    var c7 = boxes<array<nint>>(b7);
    c7.v[0] = 9;
    fmt.Println("generic struct copied in a generic body:", b7.v.Clone(), c7.v.Clone());

    var b8 = new Box<array<nint>>(array<nint>([1, 2]));
    var c8 = b8.Copy();
    c8.v[0] = 9;
    fmt.Println("generic struct copied by its own method:", b8.v.Clone(), c8.v.Clone());

    fmt.Println("array core type:", setFirst(array<nint>([1, 2])));

    var orig = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var cl = slices.Clone<slice<array<nint>>, array<nint>>(orig);
    cl[0][0] = 9;
    fmt.Println("slices.Clone:", orig[0].Clone(), cl[0].Clone());

    var ins = slices.Insert(GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 6])}.slice(), 2), 0, orig[1].Clone());
    ins[0][0] = 9;
    fmt.Println("slices.Insert:", orig[1].Clone(), ins[0].Clone());

    var del = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2);
    var kept = del[2].Clone();
    del = slices.Delete<slice<array<nint>>, array<nint>>(del, 0, 1);
    del[1][0] = 9;
    fmt.Println("slices.Delete:", kept.Clone(), del);

    var rv = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    slices.Reverse<slice<array<nint>>, array<nint>>(rv);
    rv[0][0] = 9;
    fmt.Println("slices.Reverse:", rv);

    var so = GoReflect.WithElemDims(new array<nint>[]{array<nint>([3, 4]), array<nint>([1, 2])}.slice(), 2);
    var soʗ1 = so;
    sort.Slice(so, [GoFunc("main.func1")] (nint i, nint j) => soʗ1[i][0] < soʗ1[j][0]);
    so[0][0] = 9;
    fmt.Println("sort.Slice:", so);

    var mv = new map<@string, array<nint>>{["a"] = array<nint>([1, 2])};
    var mc = maps.Clone<map<@string, array<nint>>, @string, array<nint>>(mv);
    var x = mc["a", () => new array<nint>(2)].Clone();
    x[0] = 9;
    fmt.Println("maps.Clone:", mv["a", () => new array<nint>(2)].Clone(), mc["a", () => new array<nint>(2)].Clone());

    var vals = slices.Collect(maps.Values<map<@string, array<nint>>, @string, array<nint>>(mv));
    vals[0][0] = 9;
    fmt.Println("maps.Values:", mv["a", () => new array<nint>(2)].Clone(), vals[0].Clone());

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
    fmt.Println("slices.All:", all[0].Clone());

    ref var sm = ref heap(new Δsync.Map(), out var Ꮡsm);
    Ꮡsm.Store("a", array<nint>([1, 2]));
    var (l1, _) = Ꮡsm.Load("a");
    var a1 = l1._<array<nint>>();
    a1[0] = 9;
    var (l2, _) = Ꮡsm.Load("a");
    fmt.Println("sync.Map:", l2, a1.Clone());

    var sv = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var cv = slices.Collect(slices.Values<slice<array<nint>>, array<nint>>(sv));
    cv[0][0] = 9;
    fmt.Println("slices.Values:", sv[0].Clone(), cv[0].Clone());

    var mf = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var mx = slices.MaxFunc(mf, [GoFunc("main.func2")] ([GoArrayDims(2)] array<nint> a, [GoArrayDims(2)] array<nint> bΔ1) => {
        a = a.Clone();
        bΔ1 = bΔ1.Clone();
        return a[0] - bΔ1[0];
    });
    mx[0] = 9;
    fmt.Println("slices.MaxFunc:", mf[1].Clone(), mx.Clone());

    var mm = new map<@string, array<nint>>{["a"] = array<nint>([1, 2])};
    var cp = new map<@string, array<nint>>{};
    maps.Copy<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(cp, mm);
    fmt.Println("maps.Copy:", mm["a", () => new array<nint>(2)].Clone(), cp["a", () => new array<nint>(2)].Clone());

    var ks = new map<array<nint>, bool>{[array<nint>([1, 2])] = true};
    var keys = slices.Collect(maps.Keys<map<array<nint>, bool>, array<nint>, bool>(ks));
    keys[0][0] = 9;
    fmt.Println("maps.Keys:", ks[array<nint>([1, 2])], keys[0].Clone());

    var rep = slices.Repeat<slice<array<nint>>, array<nint>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2), 2);
    rep[0][0] = 9;
    fmt.Println("slices.Repeat:", rep);

    var cc = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var con = slices.Concat<slice<array<nint>>, array<nint>>(cc, cc);
    con[0][0] = 9;
    fmt.Println("slices.Concat:", cc[0].Clone(), con);

    ref var ov = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡov);
    var ovʗ1 = ov;
    var once = Δsync.OnceValue([GoFunc("main.func3")] array<nint> () => ovʗ1.Clone());
    var o1 = once();
    o1[0] = 9;
    fmt.Println("sync.OnceValue:", once(), o1.Clone());

    ref var sr = ref heap(new Δsync.Map(), out var Ꮡsr);
    Ꮡsr.Store("a", array<nint>([1, 2]));
    Ꮡsr.Range([GoFunc("main.func4")] (any k, any v) => {
        var a = v._<array<nint>>();
        a[0] = 9;
        return true;
    });
    var (l3, _) = Ꮡsr.Load("a");
    fmt.Println("sync.Map.Range:", l3);

    var pv = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    var (next, stop) = iter.Pull(slices.Values<slice<array<nint>>, array<nint>>(pv));
    var (pn, _) = next();
    stop();
    pn[0] = 9;
    fmt.Println("iter.Pull:", pv[0].Clone(), pn.Clone());

    var mi = new map<@string, nint>{["k"] = 1};
    nint ri = lookup(mi, (@string)"k");
    ri++;
    fmt.Println("near miss, int map read:", mi["k"], ri);
    var si = slice<nint>([1, 2]);
    dup(si);
    si[1] = 9;
    fmt.Println("near miss, int element to element:", si);
}

} // end main_package
