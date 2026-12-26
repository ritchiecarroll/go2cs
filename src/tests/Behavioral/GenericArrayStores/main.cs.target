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

partial struct Pair /*[2]nint*/;

internal static void set<T>(ref T p, T v) { global::go.golib.GoValueAssign.CopyInto(ref p, v); }
internal static void swap<T>(ref T p, ref T q) { global::go.golib.GoValueAssign.Swap(ref p, ref q); }
internal static void swapAt<T>(slice<T> s, nint i, nint j) { global::go.golib.GoValueAssign.Swap(ref s[i], ref s[j]); }

internal static void rotate<T>(ref T a, ref T b, ref T c) {
    ref var aᴛ1 = ref a;
    ref var bᴛ1 = ref b;
    ref var cᴛ1 = ref c;
    (var aᴛ2, var bᴛ2, var cᴛ2) = (b.ΔCopy(), c.ΔCopy(), a.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref aᴛ1, aᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref bᴛ1, bᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref cᴛ1, cᴛ2);
}

internal static void setAt<T>(slice<T> s, nint i, T v) { global::go.golib.GoValueAssign.CopyInto(ref s[i], v); }

internal static void setTwo<T>(ref T p, ref T q, T v, T w) {
    ref var pᴛ1 = ref p;
    ref var qᴛ1 = ref q;
    (var pᴛ2, var qᴛ2) = (v.ΔCopy(), w.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref pᴛ1, pᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref qᴛ1, qᴛ2);
}

internal static partial void call<T>(ref T p, Func<T> f) { global::go.golib.GoValueAssign.CopyInto(ref p, f()); }
internal static void whole<T>(ref Box<T> b, Box<T> c) {
    b.AssignFrom(c);
}

public static void Set<T>(this ref Box<T> b, T v) { global::go.golib.GoValueAssign.CopyInto(ref b.V, v); }

internal static void zero<T, Tᴀ>(ref T p)
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    global::go.golib.GoValueAssign.CopyInto(ref p, z);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static void last<T>(ref T p, slice<T> s) {
    foreach (var (_, vᴛ1) in range(s)) {
        global::go.golib.GoValueAssign.CopyInto(ref p, vᴛ1);

    }
}

internal static bool receive<T>(ref T p, channel<T> c) {
    bool ok = default;
    ref var pᴛ1 = ref p;
    (var pᴛ2, ok) = ᐸꟷ(c, ꟷ);
    global::go.golib.GoValueAssign.CopyInto(ref pᴛ1, pᴛ2);

    return ok;
}

internal static void choose<T>(ref T p, channel<T> c) {
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var pᴛ1): {
        global::go.golib.GoValueAssign.CopyInto(ref p, pᴛ1);
        break;
    }}
}

internal static void reverse<T>(slice<T> s) {
    for ((nint i, nint j) = (0, len(s) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        global::go.golib.GoValueAssign.Swap(ref s[i], ref s[j]);
    }
}

internal static void sortBy<T>(slice<T> s, Func<T, T, bool> less) {
    for (nint i = 1; i < len(s); i++) {
        for (nint j = i; j > 0 && less(s[j], s[j - 1]); j--) {
            global::go.golib.GoValueAssign.Swap(ref s[j], ref s[j - 1]);
        }
    }
}

internal static void insert<T>(slice<T> s, Func<T, T, bool> less) {
    for (nint i = 1; i < len(s); i++) {
        var held = s[i].ΔCopy();
        nint j = i;

        for (; j > 0 && less(held, s[j - 1]); j--) {
            global::go.golib.GoValueAssign.CopyInto(ref s[j], s[j - 1]);
        }

        global::go.golib.GoValueAssign.CopyInto(ref s[j], held);
    }
}

internal static T old<T>(ref T p, T v) {
    var was = p.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref p, v);

    return was;
}

internal static (T, T) moved<T>(ref T p, T v) {
    var x = p.ΔCopy();
    var y = x.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref p, v);

    return (x, y);
}

internal static partial T addressed<T>(T v, T w, Action<ж<T>> view) {
    w = w.ΔCopy();

    ref var x = ref heap<T>(v.ΔCopy(), out var Ꮡx);
    view(Ꮡx);
    global::go.golib.GoValueAssign.CopyInto(ref x, w);

    return x.ΔCopy();
}

internal static (map<nint, T>, any, T) kept<T>(ref T p, T v) {
    var m = new map<nint, T>{[1] = p.ΔCopy()};
    any i = (p.ΔCopy()).OrTypedNilOf();
    var l = p.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref p, v);

    return (m, i, l);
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
    swap(ref a, ref b);
    fmt.Println("swap:", a, b, av, bv);
    swap(ref a, ref a);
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

    var words = slice<@string>(["b", "c", "a"]);
    nint one = 1;
    nint two = 2;
    sortBy(words, [GoFunc("main.func4")] (@string xΔ2, @string y) => xΔ2 < y);
    swap(ref one, ref two);
    fmt.Println("no array:", words, one, two);
}

} // end main_package
