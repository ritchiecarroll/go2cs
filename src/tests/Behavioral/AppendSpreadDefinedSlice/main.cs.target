namespace go;

using fmt = fmt_package;
using ꓸꓸꓸRowsᴛ1 = variadic<main_package.Rowsᴛ1>;

partial class main_package {

partial struct Rowsᴛ1 /*dyn*/ {
    public nint F;
}

partial struct Rows /*[]Rowsᴛ1*/;

partial struct Ptrsᴛ1 /*dyn*/ {
    public @string G;
}

partial struct Ptrs /*[]ж<Ptrsᴛ1>*/;

partial struct Deepᴛ1_In /*dyn*/ {
    public nint V;
}

partial struct Deepᴛ1_L /*dyn*/ {
    public @string W;
}

partial struct Deepᴛ1 /*dyn*/ {
    public Deepᴛ1_In In;
    public slice<Deepᴛ1_L> L;
}

partial struct Deep /*[]Deepᴛ1*/;

partial struct Point {
    public nint F;
}

partial struct Points /*[]Point*/;

partial struct table {
    internal Rows rows;
}

internal static Rows @double(Rows x) { return appendꓸꓸꓸ(x, x); }

internal static void add(this ref table t, params ꓸꓸꓸRowsᴛ1 moreʗp) {
    var more = moreʗp.sslice();

    t.rows = appendꓸꓸꓸ(t.rows, more);
}

internal static nint /*n*/ sum(params ꓸꓸꓸRowsᴛ1 rowsʗp) {
    nint n = default;
    var rows = rowsʗp.sslice();

    foreach (var (_, r) in range(rows)) {
        n += r.F;
    }
    return n;
}

internal static E first<S, E>(S s, params variadic<E> moreʗp)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var more = moreʗp.sslice();

    return appendꓸꓸꓸ<S, E>(s, more)[0].ΔCopy();
}

internal partial struct main_local /*dyn*/ {
    public nint Q;
}

internal partial struct main_localᴛ1 /*[]main_local*/;

internal static void main() { GoFrame ᒐ = default; try {
    var r = @double(new Rows(new Rowsᴛ1[]{new(1), new(2)}.slice()));
    fmt.Println(r, len(r), r[3].F);
    r = append(r, new Rowsᴛ1(9));
    r = append(r, r[0], r[1]);
    r = appendꓸꓸꓸ(r[..1], r[2..]);
    fmt.Println(r, sum(r.ꓸꓸꓸ), sum(r[1..3].ꓸꓸꓸ));

    var clone = appendꓸꓸꓸ((Rows)default, r);
    clone[0].F = 50;
    fmt.Println(clone[0].F, r[0].F);

    var p = new Ptrs(new ж<Ptrsᴛ1>[]{Ꮡ(new Ptrsᴛ1("a"))}.slice());
    p = appendꓸꓸꓸ(p, p);
    p[1].Value.G = "b";
    fmt.Println((~p[0]).G, len(p));

    var d = new Deep(new Deepᴛ1[]{new(L: [new("w")])}.slice());
    d = appendꓸꓸꓸ(d, d);
    d[0].In.V = 5;
    d[0].L[0].W = "z";
    fmt.Println(d);

    table t = default;
    t.add(r.ꓸꓸꓸ);
    t.add(new Rowsᴛ1(77));
    t.add(new Point(78));
    t.rows = appendꓸꓸꓸ(t.rows, t.rows);
    fmt.Println(t.rows, len(t.rows));

    var plain = slice<Rowsᴛ1>([new(8)]);
    r = appendꓸꓸꓸ(r, plain);
    plain = appendꓸꓸꓸ(plain, r);
    fmt.Println(len(r), len(plain), plain[1].F);

    var q = new Points(new Point[]{new(3)}.slice());
    q = appendꓸꓸꓸ(q, q);
    r = append(r, (Rowsᴛ1)(q[0]), (Rowsᴛ1)(new Point(4)));
    fmt.Println(q, r[len(r) - 1], r[len(r) - 2]);
    var l = new main_localᴛ1(new main_local[]{new(1)}.slice());
    l = appendꓸꓸꓸ(l, l);
    fmt.Println(l, first<main_localᴛ1, main_local>(l, l.ꓸꓸꓸ), first<Rows, Rowsᴛ1>(r, r.ꓸꓸꓸ));

    defer(ᴛ1 => ((Actionꓸꓸꓸ<Rowsᴛ1>)([GoFunc("main.func1")] (params ꓸꓸꓸRowsᴛ1 rowsʗp) => {
        var rows = rowsʗp.sslice();
        fmt.Println("deferred", len(rows));
    }))(ᴛ1.ꓸꓸꓸ), r, ref ᒐ);
    fmt.Printf("%T %T %v\n"u8, r, l, AreEqual(((any)r[0]), ((any)new Rowsᴛ1(1))));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
