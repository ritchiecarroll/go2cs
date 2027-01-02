namespace go;

using fmt = fmt_package;
using sort = sort_package;
using lib = ForeignArrayDefinedType.lib_package;
using ForeignArrayDefinedType;

partial class main_package {

partial struct arr /*global::go.ForeignArrayDefinedType.lib_package.Arr*/;
partial struct arr2 /*arr*/;
partial struct deep /*global::go.ForeignArrayDefinedType.lib_package.Deep*/;
partial struct ptrs /*global::go.ForeignArrayDefinedType.lib_package.Ptrs*/;
partial struct grid /*global::go.ForeignArrayDefinedType.lib_package.Grid*/;
partial struct of /*global::go.ForeignArrayDefinedType.lib_package.Of*/;
partial struct maps /*global::go.ForeignArrayDefinedType.lib_package.Maps*/;
partial struct funcs /*global::go.ForeignArrayDefinedType.lib_package.Funcs*/;
partial struct ints /*global::go.ForeignArrayDefinedType.lib_package.Ints*/;
partial struct pair<T> /*global::go.ForeignArrayDefinedType.lib_package.Pair<T>*/;
partial struct itemPair /*global::go.ForeignArrayDefinedType.lib_package.Pair<global::go.ForeignArrayDefinedType.lib_package.Item>*/;
partial struct needies /*global::go.ForeignArrayDefinedType.lib_package.Needies*/;

internal static void bump(this ref arr a) {
    foreach (var i in range(/* a */ 2)) {
        a.Value[i].N++;
    }
}

internal static nint Len(this arr a) {
    a = a.Clone();

    return len(a);
}

partial struct byN /*global::go.ForeignArrayDefinedType.lib_package.Items*/;

internal static nint Len(this byN s) { return len(s); }
internal static bool Less(this byN s, nint i, nint j) { return s[i].N < s[j].N; }
internal static void Swap(this byN s, nint i, nint j) { (s[i], s[j]) = (s[j], s[i]); }

internal static partial void main() {
    ref var i = ref heap<lib.Item>(new lib.Item(N: 1), out var Ꮡi);
    ref var a = ref heap<arr>(new arr(new lib.Item[]{i, new(N: 2)}.array()), out var Ꮡa);
    a[1].N++;
    var b = a.Clone();
    b[0].N = 9;
    var evalᴛ1 = a == b;
    var evalᴛ2 = a == new arr(new lib.Item[]{new(N: 1), new(N: 3)}.array());
    var evalᴛ3 = a.Len();
    fmt.Println(a.Clone(), b.Clone(), evalᴛ1, evalᴛ2, evalᴛ3, cap(a));
    b.bump();
    var evalᴛ4 = ((lib.Arr)b).Sum();
    fmt.Println(b.Clone(), evalᴛ4, (arr)new lib.Arr(new lib.Item[]{i}.array(2)));
    foreach (var (k, vΔ1) in range(a.ΔRangeSnapshot())) {
        fmt.Println(k, vΔ1.N);
    }
    var s = a[..];
    s[0].N = 5;
    fmt.Println(a, len(s), s[1..]);
    var q = Ꮡa.at<lib.Item>(1);
    q.N = 6;
    fmt.Println(a);

    var c = ((arr2)a).Clone();
    c[0].N = 7;
    fmt.Println(c, a, len(c));
    var d = new deep(new lib.Deep(new lib.Item[]{new(N: 1)}.array(2)));
    d[1] = i;
    fmt.Println(d, (lib.Deep)d);

    var p = new ptrs(new ж<lib.Item>[]{Ꮡi}.array(2));
    p[0].N = 8;
    fmt.Println(i, p[1] == nil, (((lib.Ptrs)p))[0].Value);

    grid g = default;
    g[1][2].N = 7;
    var h = g.Clone();
    h[1][2].N++;
    fmt.Println(g, h, len(g[0]), ((lib.Grid)g) == ((lib.Grid)h));

    of o = default;
    o[1][1].N = 8;
    fmt.Println(o.Clone(), o[1].Sum());

    var m = new maps(new map<lib.Item, slice<ж<lib.Item>>>[]{new map<lib.Item, slice<ж<lib.Item>>>{[i] = [Ꮡi]}}.array(2));
    fmt.Println(len(m), m[0][i][0].N, m[1] == nil);

    var f = new funcs(new Func<lib.Item, lib.Item>[]{[GoFunc("main.func1")] (lib.Item xΔ1) => {
        xΔ1.N *= 2;
        return xΔ1;
    }}.array(2));
    fmt.Println(f[0](i), f[1] == nil);

    var x = new ints(new nint[]{1, 2}.array());
    fmt.Println(x, (lib.Ints)x);

    var r = new pair<@string>(new @string[]{"a"}.array(2));
    r[1] = "b";
    fmt.Println(r, len(r), (lib.Pair<@string>)r);
    var t = new itemPair(new lib.Item[]{i}.array(2));
    t[1].N = 3;
    fmt.Println(t);

    needies n = default;
    n[1].B[1] = 4;
    fmt.Println(n, len(n[0].B));

    any v = a.Clone();
    var (_, isArr) = v._<arr>(ᐧ);
    var (_, isLib) = v._<lib.Arr>(ᐧ);
    fmt.Printf("%T %v %v %+v\n"u8, v, isArr, isLib, v);

    var z = new byN(new lib.Item[]{new(N: 3), new(N: 1), new(N: 2)}.slice());
    sort.Sort(z);
    fmt.Println(z);

    unnamed();
}

internal static nint last(/*[2]*/ array<nint> a) {
    a = a.Clone();

    return a[1];
}

internal static /*[2]*/ array<nint> same(ints x) {
    x = x.Clone();

    return x.Clone();
}

internal static void unnamed() {
    ref var x = ref heap<ints>(new ints(new nint[]{1, 2}.array()), out var Ꮡx);
    var u = ((array<nint>)x).Clone();
    u[0] = 5;
    var back = ((ints)u).Clone();
    back[1] = 6;
    var evalᴛ1 = last((array<nint>)x);
    var evalᴛ2 = last(x);
    var evalᴛ3 = same(x);
    fmt.Println(x.Clone(), u.Clone(), back.Clone(), evalᴛ1, evalᴛ2, evalᴛ3);
    fmt.Println(x == ((ints)(u)), ((ints)(u)) == back, x != ((ints)(u)), ((ints)u) == x, x == ((ints)(array<nint>([1, 2]))));

    ints y = array<nint>([3, 4]);
    array<nint> w = y.Clone();
    w[0] = 7;
    y[1] = 8;
    fmt.Println(y, w);

    var a = (arr2)array<lib.Item>([new(N: 1), new(N: 2)]);
    var items = ((array<lib.Item>)a).Clone();
    items[0].N = 3;
    var g = (grid)new array<lib.Item>[]{array<lib.Item>(3, [new(N: 4)])}.array(2, () => new(3));
    fmt.Println(a, items, g, (((array<array<lib.Item>>)g))[0][0], (pair<@string>)array<@string>(2, ["a"]));

    var l = GoReflect.WithElemDims(new ints[]{new nint[]{1}.array(2), u.Clone(), new golib.SparseArray<nint>{[1] = 2}.array(2)}.slice(), 2);
    l[1][0] = 9;
    var m = GoReflect.WithMapElemDims(new map<@string, ints>{["a"] = new nint[]{1, 2}.array(), ["b"] = new golib.SparseArray<nint>{[1] = 3}.array(2)}, 2);
    var k = GoReflect.WithMapKeyDims(new map<ints, @string>{[new nint[]{1}.array(2)] = "one", [new nint[]{0, 2}.array()] = "two"}, 2);
    var p = slice<ж<arr>>([Ꮡ(new arr(new lib.Item[]{new(N: 1)}.array(2))), Ꮡ(new arr(new lib.Item[2].array()))]);
    fmt.Println(l, u, m, k[new ints(new nint[]{1}.array(2))], k[array<nint>([0, 2])], new array<ints>(2){[0] = new nint[]{4}.array(2), [1] = new nint[]{5}.array(2)}, GoReflect.WithElemDims(new pair<nint>[]{new nint[]{1, 2}.array(), new nint[]{3}.array(2)}.slice(), 2), p[0].Value, p[1].Value[1]);

    var q = Ꮡx.Reinterpret<ints, array<nint>>();
    q.Value[0] = 10;
    fmt.Println(x);
}

} // end main_package
