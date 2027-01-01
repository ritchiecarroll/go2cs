namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Box<T> {
    public T V;
    public nint N;
}

partial struct Row {
    public array<nint> K = new(2);
    public nint N;
}

partial struct Two<T> {
    public T A, B;
}

partial struct Pair /*[2]nint*/;

internal static void set<T>(ref T p, T v) { assign(ref p, v); }
internal static void exchange<T>(ref T p, ref T q) { swap(ref p, ref q); }
internal static void swapAt<T>(slice<T> s, nint i, nint j) { swap(ref s[i], ref s[j]); }

internal static void rotate<T>(ref T a, ref T b, ref T c) {
    ref var aᴛ1 = ref a;
    ref var bᴛ1 = ref b;
    ref var cᴛ1 = ref c;
    (var aᴛ2, var bᴛ2, var cᴛ2) = (b.ΔCopy(), c.ΔCopy(), a.ΔCopy());
    assign(ref aᴛ1, aᴛ2);
    assign(ref bᴛ1, bᴛ2);
    assign(ref cᴛ1, cᴛ2);
}

internal static void setAt<T>(slice<T> s, nint i, T v) { assign(ref s[i], v); }

internal static void setTwo<T>(ref T p, ref T q, T v, T w) {
    ref var pᴛ1 = ref p;
    ref var qᴛ1 = ref q;
    (var pᴛ2, var qᴛ2) = (v.ΔCopy(), w.ΔCopy());
    assign(ref pᴛ1, pᴛ2);
    assign(ref qᴛ1, qᴛ2);
}

internal static partial void call<T>(ref T p, Func<T> f) { assign(ref p, f()); }
internal static void whole<T>(ref Box<T> b, Box<T> c) {
    b.AssignFrom(c);
}

public static void Set<T>(this ref Box<T> b, T v) { assign(ref b.V, v); }

internal static void zero<T, Tᴀ>(ref T p)
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    assign(ref p, z);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void last<T>(ref T p, slice<T> s) {
    foreach (var (_, vᴛ1) in range(s)) {
        assign(ref p, vᴛ1);

    }
}

internal static bool receive<T>(ref T p, channel<T> c) {
    bool ok = default;
    ref var pᴛ1 = ref p;
    (var pᴛ2, ok) = ᐸꟷ(c, ꟷ);
    assign(ref pᴛ1, pᴛ2);

    return ok;
}

internal static void choose<T>(ref T p, channel<T> c) {
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var pᴛ1): {
        assign(ref p, pᴛ1);
        break;
    }}
}

internal static void reverse<T>(slice<T> s) {
    for ((nint i, nint j) = (0, len(s) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        swap(ref s[i], ref s[j]);
    }
}

internal static partial void sortBy<T>(slice<T> s, Func<T, T, bool> less) {
    for (nint i = 1; i < len(s); i++) {
        for (nint j = i; j > 0 && less(s[j], s[j - 1]); j--) {
            swap(ref s[j], ref s[j - 1]);
        }
    }
}

internal static partial void insert<T>(slice<T> s, Func<T, T, bool> less) {
    for (nint i = 1; i < len(s); i++) {
        var held = s[i].ΔCopy();
        nint j = i;

        for (; j > 0 && less(held, s[j - 1]); j--) {
            assign(ref s[j], s[j - 1]);
        }

        assign(ref s[j], held);
    }
}

internal static void entry<M, K, V>(M m, map<@string, M> n, K k, V v, channel<V> c)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    k = k.ΔCopy();
    v = v.ΔCopy();

    m[k] = v.ΔCopy();
    n["n"][k] = v.ΔCopy();
    n["n"][k] = n["n"][k, builtin.GoZero<V>].ΔCopy();
    (m[k], n["n"][k]) = (n["n"][k, builtin.GoZero<V>], m[k, builtin.GoZero<V>]);

    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var nᴛ1): {
        n["n"][k] = nᴛ1;
        break;
    }}
}

internal static void entryOfArrays<M>(M m, /*[2]*/ array<nint> v)
    where M : /* ~map[string][2]int */ IMap<@string, array<nint>>, ISupportMake<M>, new()
{
    v = v.Clone();

    m["a"u8] = v.Clone();
    (m["a"u8], m["b"u8]) = (m["b"u8, () => new array<nint>(2)].Clone(), m["a"u8, () => new array<nint>(2)].Clone());
    v[0] = 0;
}

internal static T old<T>(ref T p, T v) {
    var was = p.ΔCopy();
    assign(ref p, v);

    return was;
}

internal static (T, T) moved<T>(ref T p, T v) {
    var x = p.ΔCopy();
    var y = x.ΔCopy();
    assign(ref p, v);

    return (x, y);
}

internal static partial T addressed<T>(T v, T w, Action<ж<T>> view) {
    w = w.ΔCopy();

    ref var x = ref heap<T>(v.ΔCopy(), out var Ꮡx);
    view(Ꮡx);
    assign(ref x, w);

    return x.ΔCopy();
}

internal static (map<nint, T>, any, T) kept<T>(ref T p, T v) {
    var m = new map<nint, T>{[1] = p.ΔCopy()};
    any i = (p.ΔCopy()).OrTypedNilOf();
    var l = p.ΔCopy();
    assign(ref p, v);

    return (m, i, l);
}

internal static partial (ж<Two<T>>, ж<Two<T>>) afterCall<T>(T x, T y) {
    x = x.ΔCopy();
    y = y.ΔCopy();

    var (first, second) = (Ꮡ(new Two<T>(y.ΔCopy(), y.ΔCopy())), Ꮡ(new Two<T>(y.ΔCopy(), y.ΔCopy())));
    ref var p = ref heap<ж<Two<T>>>(first, out var Ꮡp);
    var secondʗ1 = second;
    [GoFunc("afterCall[...].func1")] (T, T) f() {
        Ꮡp.ValueSlot = secondʗ1;
        return (x.ΔCopy(), y.ΔCopy());
    }
    var (ᴛ1, ᴛ2) = f();
    ref var pᴛ1 = ref p.A;
    ref var pᴛ3 = ref p.B;
    (var pᴛ2, var pᴛ4) = (ᴛ1, ᴛ2);
    assign(ref pᴛ1, pᴛ2);
    assign(ref pᴛ3, pᴛ4);
    return (first, second);
}

internal static partial nint elementAfterCall<T>(slice<T> s, T x) {
    x = x.ΔCopy();

    nint i = 0;
    [GoFunc("elementAfterCall[...].func1")] (T, nint) f() {
        i++;
        return (x.ΔCopy(), i);
    }
    var (ᴛ3, ᴛ4) = f();
    ref var sᴛ1 = ref s[i];
    (var sᴛ2, i) = (ᴛ3, ᴛ4);
    assign(ref sᴛ1, sᴛ2);
    return i;
}

internal static partial (Row first, Row second) fieldAfterCall(/*[2]*/ array<nint> v) {
    ref var first = ref heap(new Row(), out var Ꮡfirst);
    ref var second = ref heap(new Row(), out var Ꮡsecond);
    v = v.Clone();

    ref var p = ref heap<ж<Row>>(Ꮡfirst, out var Ꮡp);
    var vʗ1 = v;
    [GoFunc("fieldAfterCall.func1")] [return: GoSigDims("func()([2],)")] (array<nint>, nint) f() {
        Ꮡp.ValueSlot = Ꮡsecond;
        return (vʗ1.Clone(), 3);
    }
    var (ᴛ5, ᴛ6) = f();
    ref var pᴛ1 = ref p.K;
    (var pᴛ2, p.N) = (ᴛ5, ᴛ6);
    pᴛ1.Assign(pᴛ2);
    return (first.ΔClone(), second.ΔClone());
}

internal static void main() {
    ref var a = ref heap<array<nint>>(out var Ꮡa);
    a = array<nint>([1, 2]);
    ref var b = ref heap<array<nint>>(out var Ꮡb);
    b = array<nint>([3, 4]);
    ref var c = ref heap<array<nint>>(out var Ꮡc);
    c = array<nint>([5, 6]);
    var (av, bv, cv, ae) = (a[..], b[..], c[..], Ꮡa.at<nint>(1));

    set(ref a, array<nint>([8, 9]));
    fmt.Println("set:", a, av, ae.Value);
    exchange(ref a, ref b);
    fmt.Println("swap:", a, b, av, bv);
    exchange(ref a, ref a);
    fmt.Println("swap with itself:", a, av);
    rotate(ref a, ref b, ref c);
    fmt.Println("rotate:", a, b, c, av, bv, cv);
    setTwo(ref a, ref b, b, a);
    fmt.Println("two:", a, b, av, bv);
    call(ref a, [GoFunc("main.func1")] [return: GoSigDims("func()([2])")] array<nint> () => Ꮡc.Value.Clone());
    c[0] = 50;
    fmt.Println("call:", a, av, c);
    zero<array<nint>, ᴀ2>(ref a);
    fmt.Println("zero:", a, av);

    av[0] = 7;
    fmt.Println("through the slice:", a, ae.Value);

    var r = GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 1]), array<nint>([3, 2]), array<nint>([4, 3]), array<nint>([1, 4])}.slice(), 2);
    var (r0, r3) = (r[0][..], Ꮡ(r, 3).at<nint>(0));
    setAt(r, 0, array<nint>([6, 5]));
    fmt.Println("element:", r.OrTypedNil(2L), r0);
    swapAt(r, 0, 3);
    fmt.Println("elements:", r.OrTypedNil(2L), r0, r3.Value);
    reverse(r);
    fmt.Println("reverse:", r.OrTypedNil(2L), r0, r3.Value);
    var less = [GoFunc("main.func2")] ([GoArrayDims(2)] array<nint> xΔ1, [GoArrayDims(2)] array<nint> y) => {
        xΔ1 = xΔ1.Clone();
        y = y.Clone();
        return xΔ1[0] < y[0];
    };
    sortBy(r, less);
    fmt.Println("sort:", r.OrTypedNil(2L), r0, r3.Value);
    reverse(r);
    insert(r, less);
    fmt.Println("insert:", r.OrTypedNil(2L), r0, r3.Value);
    last(ref a, r);
    r[3][0] = 60;
    fmt.Println("range:", a, av, r3.Value);

    ref var x = ref heap<Box<array<nint>>>(new Box<array<nint>>(V: array<nint>([1, 1])), out var Ꮡx);
    var (xv, xp) = (x.V[..], Ꮡx);
    x.Set(array<nint>([2, 2]));
    fmt.Println("field:", x, xv);
    whole(ref (xp).DerefOrNull(), new Box<array<nint>>(V: array<nint>([3, 3]), N: 1));
    fmt.Println("whole:", x, xv);
    set(ref (xp).DerefOrNull(), new Box<array<nint>>(V: array<nint>([4, 4]), N: 2));
    fmt.Println("a generic struct:", x, xv);

    ref var row = ref heap<Row>(new Row(K: array<nint>([1, 2])), out var Ꮡrow);
    var rowv = row.K[..];
    set(ref row, new Row(array<nint>([5, 5]), 3));
    fmt.Println("struct:", row, rowv);

    ref var pair = ref heap<Pair>(new Pair(new nint[]{1, 2}.array()), out var Ꮡpair);
    var pairv = pair[..];
    set(ref pair, new Pair(new nint[]{6, 6}.array()));
    fmt.Println("defined:", pair, pairv);

    ref var n = ref heap<array<array<nint>>>(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array(), out var Ꮡn);
    var nv = n[1][..];
    set(ref n, new array<nint>[]{array<nint>([5, 6]), array<nint>([7, 8])}.array());
    fmt.Println("nested:", n, nv);

    var ch = new channel<array<nint>>(2, ChanCargo.Of(null, new nint[] { 2 }));
    ch.ᐸꟷ(array<nint>([10, 11]));
    ch.ᐸꟷ(array<nint>([12, 13]));
    fmt.Println("receive:", receive(ref a, ch), a.Clone(), av);
    choose(ref a, ch);
    fmt.Println("select:", a, av);

    var was = old(ref a, array<nint>([14, 15]));
    var (w1, w2) = moved(ref a, array<nint>([16, 17]));
    w2[0] = 0;
    fmt.Println("old values:", was, w1, w2, a, av);

    ref var lv = ref heap<slice<nint>>(out var Ꮡlv);
    var got = addressed(array<nint>([1, 2]), array<nint>([3, 4]), [GoFunc("main.func3")] ([GoArrayDims(2)] ж<array<nint>> p) => {
        Ꮡlv.ValueSlot = p.slice();
    });
    fmt.Println("a local:", got, lv);

    var (m, i, l) = kept(ref a, array<nint>([18, 19]));
    fmt.Println("kept:", m.OrTypedNil(2L), i, l.Clone(), a.Clone(), av);

    var (em, en, ev) = (GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2), GoReflect.WithMapElemDims(new map<@string, map<nint, array<nint>>>{["n"] = GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2)}, 2), array<nint>([1, 2]));
    ch.ᐸꟷ(array<nint>([3, 4]));
    entry<map<nint, array<nint>>, nint, array<nint>>(em, en, 5, ev, ch);
    ev[0] = 9;
    var ea = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["b"] = array<nint>([5, 6])}, 2);
    entryOfArrays(ea, ev);
    fmt.Println("entries:", em.OrTypedNil(2L), en.OrTypedNil(2L), ea.OrTypedNil(2L), ev);

    var words = slice<@string>(["b", "c", "a"]);
    nint one = 1;
    nint two = 2;
    sortBy(words, [GoFunc("main.func4")] (@string xΔ2, @string y) => xΔ2 < y);
    exchange(ref one, ref two);
    fmt.Println("no array:", words, one, two);

    var (t1, t2) = afterCall(array<nint>([1, 2]), array<nint>([3, 4]));
    var rows = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    var rowsv = rows[1][..];
    nint at = elementAfterCall(rows, array<nint>([5, 6]));
    var (f1, f2) = fieldAfterCall(array<nint>([7, 8]));
    fmt.Println("after the call:", t1.Value, t2.Value, rows.OrTypedNil(2L), rowsv, at, f1, f2);
}

} // end main_package
