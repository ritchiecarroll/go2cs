namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct point {
    public nint X, Y;
}

internal static @string String(this point p) { return fmt.Sprintf("(%d,%d)"u8, p.X, p.Y); }

partial interface bound<ΔT> {
    //  Type constraints: ~struct{ X, Y int }
    // Derived operators: none
}

partial struct box<T>
    where T : /* ~struct{X int; Y int} */ new()
{
    internal T v;
    internal slice<T> list;
}

internal static void add<T>(this ref box<T> b, T v)
    where T : /* ~struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    b.list = append(b.list, v.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref b.v, v);
}

internal static T last<T>(this box<T> b)
    where T : /* ~struct{X int; Y int} */ new()
{ return b.v.ΔCopy(); }

internal static bool same<T>(T a, T b)
    where T : /* ~struct{X int; Y int} */ new()
{ return AreEqual(a, b); }

internal static T exact<T>(T v)
    where T : /* struct{X int; Y int} */ new()
{
    v = v.ΔCopy();

    return v;
}

internal static any union<T>(T v)
    where T : /* ~struct{X int; Y int} | ~struct{S string} */ new()
{
    v = v.ΔCopy();

    return v;
}

internal static T throughBound<T>(T v)
    where T : /* bound */ new()
{
    v = v.ΔCopy();

    return v;
}

internal static (T, nint) slices<S, T>(S s)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where T : /* ~struct{X int; Y int} */ new()
{ return (s[0].ΔCopy(), len(s)); }

internal partial struct use_holder<T> /*dyn*/ {
    internal T f;
}

internal static T use<T>(T v, params variadic<T> moreʗp)
    where T : /* ~struct{X int; Y int} */ new() { GoFrame ᒐ = default; try
{
    var more = moreʗp.sslice();
    v = v.ΔCopy();

    T zero = builtin.GoZero<T>();
    ref var w = ref heap<T>(v.ΔCopy(), out var Ꮡw);
    fmt.Println(AreEqual(w, v), !AreEqual(v, zero), len(more));
    var p = Ꮡw;
    var q = @new<T>();
    global::go.golib.GoValueAssign.CopyInto(ref q.ValueSlot, w);
    fmt.Println(AreEqual(p.ValueSlot, q.ValueSlot), p == q);
    var s = slice<T>([v.ΔCopy(), zero.ΔCopy()]);
    s = appendꓸꓸꓸ(s, more);
    foreach (var (i, vᴛ1) in range(s)) {
        var e = vᴛ1.ΔCopy();

        fmt.Println(i, e);
    }
    var m = new map<T, nint>{[v.ΔCopy()] = 1};
    m[zero]++;
    fmt.Println(len(s), m[v], m[zero]);
    any a = v.ΔCopy();
    var (back, ok) = a._<T>(ᐧ);
    fmt.Println(back.ΔCopy(), ok);
    switch (a.type()) {
    case {} Δt when Δt._<T>(out var t): {
        t = t.ΔCopy();
        fmt.Println("case T", t);
        break;
    }}
    var ch = new channel<T>(1);
    ch.ᐸꟷ(v.ΔCopy());
    fmt.Println(ᐸꟷ(ch));
    var arr = array<T>(2, [v.ΔCopy()]);
    arr[1] = arr[0].ΔCopy();
    fmt.Println(AreEqual(arr[0], arr[1]), arr.Clone());
    var holder = new use_holder<T>(v.ΔCopy());
    fmt.Println(AreEqual(holder.f, v));
    [GoFunc("use[...].func1")] T id(T x) {
        x = x.ΔCopy();
        return x;
    }
    defer([GoFunc("use[...].func2")] (T x) => {
        x = x.ΔCopy();
        fmt.Println("deferred", x);
    }, zero.ΔCopy(), ref ᒐ);
    (v, var wᴛ1) = (w.ΔCopy(), zero.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref w, wᴛ1);
    fmt.Println(same(v, w), same<T>(v, v));
    fmt.Printf("%v %+v\n"u8, v.ΔCopy(), w.ΔCopy());
    return id(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal partial struct main_v /*dyn*/ {
    public nint X, Y;
}

internal partial struct main_vᴛ1 /*dyn*/ {
    public @string S;
}

internal static void main() {
    fmt.Println(use(new point(1, 2), new point(3, 4)));
    fmt.Println(use(new main_v(5, 6)));
    fmt.Println(exact(new main_v(7, 8)));
    fmt.Println(union(new point(1, 1)), union(new main_vᴛ1("s")));
    fmt.Println(throughBound(new point(9, 9)));
    var (ᴛ1, ᴛ2) = slices<slice<point>, point>(slice<point>([new(4, 5), new(6, 7)]));
    fmt.Println(ᴛ1, ᴛ2);
    box<point> b = default;
    b.add(new point(1, 2));
    b.add(new point(3, 4));
    fmt.Println(b.last(), b.list);
}

} // end main_package
