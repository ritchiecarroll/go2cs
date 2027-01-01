global using vec = go.array<nint>;
global using vecAlias = go.array<nint>;
global using grid = go.array<go.array<nint>>;
global using names = go.array<go.@string>;
global using points = go.array<go.main_package.point>;
global using holders = go.array<go.main_package.holder>;
global using empty = go.array<nint>;

namespace go;

using fmt = fmt_package;
using lib = ArrayAliasBox.lib_package;
using ArrayAliasBox;

partial class main_package {

partial struct point {
    internal nint x, y;
}

partial struct holder {
    internal vec v = new(4);
    internal nint n;
}
// type pair[T any] = [2]T
partial struct defined /*[4]nint*/;
partial struct wrapped /*[4]nint*/;

internal static readonly ж<vec> Ꮡglobal = new StaticBox<vec>(new vec(4));
internal static ref vec global => ref ((StaticBox<vec>)Ꮡglobal).ValueSlot;

internal static void set(ref vec p) { p[1] = 5; }

internal static nint /*n*/ sum(/*[4]*/ vec v) {
    nint n = default;
    v = v.Clone();

    foreach (var (_, x) in range(v.ΔRangeSnapshot())) {
        n += x;
    }
    return n;
}

internal static (/*[4]*/ vec v, error err) result() {
    vec v = new(4);
    error err = default;

    set(ref v);
    return (v.Clone(), err);
}

internal static /*[4]*/ vec /*v*/ single() {
    ref var v = ref heap(new vec(4), out var Ꮡv);

    var p = Ꮡv;
    p.Value[3] = 8;
    return v.Clone();
}

internal static (/*[4]*/ vec v, error err) deferred() { vec v = new(4); error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("deferred.func1")] () => {
        v[0]++;
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (v, err); }

internal static /*[4]*/ vec parameter(/*[4]*/ vec v) {
    v = v.Clone();

    set(ref v);
    return v.Clone();
}

internal static void address() {
    vec v = new(4);
    set(ref v);
    var evalᴛ1 = sum(v);
    fmt.Println("address", v.Clone(), evalᴛ1, v == array<nint>(4, [0, 5]), v == array<nint>(4, [0, 5]));

    ref var r = ref heap(new vec(4), out var Ꮡr);
    var p = Ꮡr;
    nint n = 0;
    foreach (var _ᴛ1 in range(len(r))) {
        n++;
    }
    var evalᴛ2 = r == new nint[]{}.array(4);
    var evalᴛ3 = fmt.Sprintf("%T"u8, r);
    fmt.Println("read", r.Clone(), p.Value.Clone(), /* len(p) */ (nint)4, n, evalᴛ2, evalᴛ3);

    ref var e = ref heap(new vec(4), out var Ꮡe);
    var q = Ꮡe.at<nint>(2);
    q.Value = 3;
    fmt.Println("element", e);

    ref var c = ref heap(new vec(4), out var Ꮡc);
    var pc = Ꮡc;
    fmt.Println("copy", copy(c[..], slice<nint>([1, 2, 3])), pc.Value.Clone());

    vec a = new(4), b = new(4);
    set(ref a);
    b.Assign(a);
    set(ref b);
    b[0] = 1;
    fmt.Println("two", a, b);

    vecAlias aa = new(4);
    set(ref aa);
    fmt.Println("alias of alias", aa);
}

internal static partial void literal() {
    ref var v = ref heap(new vec(4), out var Ꮡv);
    [GoFunc("literal.func1")] void f() {
        Ꮡv.Value[1]++;
    }
    f();
    f();
    fmt.Println("literal writes", v);

    ref var r = ref heap(new vec(4), out var Ꮡr);
    var rʗ1 = r;
    [GoFunc("literal.func2")] nint g() => len(rʗ1) + rʗ1[1];
    fmt.Println("literal reads", g(), r.Clone());

    ref var w = ref heap(new vec(4), out var Ꮡw);
    [GoFunc("literal.func3")] void h() {
        Ꮡw.Value.Assign(array<nint>([1, 2, 3, 4]));
    }
    h();
    fmt.Println("literal assigns", w);

    slice<Func<vec>> fs = default;
    foreach (var i in range(3)) {
        ref var each = ref heap(new vec(4), out var Ꮡeach);
        each[i] = i + 1;
        fs = append(fs, [GoFunc("literal.func4")] [return: GoSigDims("func()([4])")] () => {
            Ꮡeach.Value[3]++;
            return Ꮡeach.Value.Clone();
        });
    }
    foreach (var (_, fΔ1) in range(fs)) {
        fΔ1();
        fmt.Println("loop", fΔ1());
    }
}

internal static void elements() {
    grid g = new(2, () => new(4));
    set(ref g[1]);
    fmt.Println("grid", g, len(g[0]));

    ref var s = ref heap(new names(2), out var Ꮡs);
    var ps = Ꮡs;
    ps.Value[0] = "a";
    fmt.Printf("names %q\n"u8, s);

    ref var pt = ref heap(new points(2), out var Ꮡpt);
    var pp = Ꮡpt.at<point>(1);
    pp.y = 3;
    fmt.Println("points", pt);

    holders hs = new(2, () => new());
    set(ref hs[1].v);
    hs[0].n = 2;
    fmt.Println("holders", hs);

    ref var bg = ref heap(new grid(2, () => new(4)), out var Ꮡbg);
    var pbg = Ꮡbg;
    pbg.Value[1][2] = 7;
    fmt.Println("boxed grid", bg, len(bg[0]));

    ref var bh = ref heap(new holders(2, () => new()), out var Ꮡbh);
    var pbh = Ꮡbh;
    pbh.Value[0].v[3] = 1;
    fmt.Println("boxed holders", bh, len(bh[1].v));

    ref var none = ref heap(new empty(0), out var Ꮡnone);
    var pn = Ꮡnone;
    fmt.Println("empty", none, /* len(pn) */ (nint)0);

    ref var gen = ref heap(new array<@string>(2), out var Ꮡgen);
    var pg = Ꮡgen;
    pg.Value[1] = "b";
    fmt.Printf("generic %q\n"u8, gen);

    ref var hash = ref heap(new libꓸHash(3), out var Ꮡhash);
    lib.Fill(Ꮡhash);
    fmt.Println("other package", hash);
}

internal static void controls() {
    vec plain = new(4);
    plain[2] = 4;
    fmt.Println("plain", plain);

    set(ref global);
    fmt.Println("global", global);

    var lit = new vec(4){[2] = 1};
    set(ref lit);
    fmt.Println("literal value", lit);

    var n = Ꮡ(new vec(4));
    set(ref (n).DerefOrNull());
    fmt.Println("new", n.Value);

    ref var d = ref heap(new defined(), out var Ꮡd);
    var pd = Ꮡd;
    pd.Value[1] = 5;
    fmt.Println("defined", d);

    ref var w = ref heap(new wrapped(), out var Ꮡw);
    var pw = Ꮡw;
    pw.Value[1] = 5;
    fmt.Println("defined over alias", w);

    ref var id = ref heap(new libꓸIDAlias(), out var Ꮡid);
    var pi = Ꮡid;
    pi.Value[2] = 9;
    fmt.Println("alias of defined", id);

    array<nint> written = new(4);
    set(ref written);
    fmt.Println("written out", written);
}

internal static void main() {
    var (ᴛ1, ᴛ2) = result();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(single());
    var (ᴛ3, ᴛ4) = deferred();
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(parameter(array<nint>(4, [3])));
    address();
    literal();
    elements();
    controls();
}

} // end main_package
