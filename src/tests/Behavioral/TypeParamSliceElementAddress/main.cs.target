namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct P {
    public nint X, Y;
}

public static void Inc(this ref P p) { p.X++; }

partial struct S /*[]nint*/;

partial struct SP /*[]P*/;

internal static void elem<S, E>(S s, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var p = Ꮡ(s, 2);
    global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v);
}

internal static ж<E> elemU<S, E>(S s, uint8 i, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var p = Ꮡ(s, i);
    global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v);
    return p;
}

internal static void arg<S, E>(S s, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    v = v.ΔCopy();

    set(ref s[0], v);
    set(ref (Ꮡ(builtin.subslice<S, E>(s, 1), 0)).DerefOrNull(), v);
}

internal static void set<E>(ref E p, E v) { global::go.golib.GoValueAssign.CopyInto(ref p, v); }

internal static bool same<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return Ꮡ(s, 0) == Ꮡ(s, 0) && Ꮡ(s, 0) != Ꮡ(s, 1); }

internal static void intElem<S>(S s)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    var p = Ꮡ(s, 1);
    p.Value += 5;
    var q = Ꮡ(s, 1);
    q.Value *= 2;
}

internal static slice<ж<E>> /*r*/ ptrs<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    slice<ж<E>> r = default;

    foreach (var i in range(len(s))) {
        r = append(r, Ꮡ(s, i));
    }
    return r;
}

internal static partial void field<S>(S s)
    where S : /* ~[]go2cs/TypeParamSliceElementAddress.P */ ISlice<P>, ISupportMake<S>, ISliceWrap<S, P>, new()
{
    var p = Ꮡ(s, 1).ᏑY;
    p.Value = 42;
    s[0].Inc();
    var q = Ꮡ(s, 2);
    q.X = 9;
    q.Inc();
    var f = Ꮡ(s, 1).Inc;
    f();
}

partial struct Q_In /*dyn*/ {
    public slice<nint> Z;
}

partial struct Q {
    /*embed*/ public P P;
    public array<nint> Arr = new(2);
    public Q_In In;
}

internal static void deep<S>(S s)
    where S : /* ~[]go2cs/TypeParamSliceElementAddress.Q */ ISlice<Q>, ISupportMake<S>, ISliceWrap<S, Q>, new()
{
    var (p, q, r) = (Ꮡ(s, 0).at(Q.ᏑArr, 1), Ꮡ(s, 1).ᏑP.ᏑX, Ꮡ(s, 1).ᏑIn.of(Q_In.ᏑZ));
    (p.Value, q.Value, r.ValueSlot) = (5, 6, append(r.ValueSlot, (nint)7));
    s[1].P.Inc();
    func([GoFunc("deep[...].func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡ(s, 0).of(Q.ᏑP).Inc, ref ᒐ);
        defer(Ꮡ(s, 0).ᏑP.Inc, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var t = builtin.subslice<S, Q>(s, 0, 1);
    var u = Ꮡ(t, 0).ᏑIn;
    u.Value.Z = [8];
    foreach (var i in range(len(s))) {
        var e = Ꮡ(s, i);
        e.Y = i + 50;
        e.Arr[0]--;
    }
}

internal static void rows<S, B>(S s)
    where S : /* ~[]B */ ISlice<B>, ISupportMake<S>, ISliceWrap<S, B>, new()
    where B : /* ~[3]int */ IArray<nint>, new()
{
    var p = Ꮡ(s, 1).at<nint>(2);
    p.Value = 9;
    var q = Ꮡ(s, 0);
    (q.ValueSlot)[1] = 8;
    var r = s[1][..2];
    r[0] = 7;
}

internal static void nested<S, T, E>(S s, E v)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where T : /* ~[]E */ ISlice<E>, ISupportMake<T>, ISliceWrap<T, E>, new()
{
    var p = Ꮡ(s[1], 0);
    global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v);
    var q = Ꮡ(s, 0);
    q.ValueSlot = builtin.subslice<T, E>((q.ValueSlot), 0, 1);
}

internal static void pp<S, E>(ж<S> Ꮡs, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    ref var s = ref Ꮡs.DerefOrNull();

    var p = Ꮡ((s), 1);
    global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v);
}

partial struct holder<S, E>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    internal S s;
}

internal static ж<E> at<S, E>(this ref holder<S, E> h, nint i)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return Ꮡ(h.s, i); }

internal static ж<E> last<S, E>(this holder<S, E> h)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return Ꮡ(h.s, len(h.s) - 1); }

internal static any /*r*/ pan<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new() { any r = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("pan[...].func1")] () => {
        r = recover();
    }, ref ᒐ);
    nint i = 9;
    r = Ꮡ(s, i);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static void clos<S, E>(S s, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new() { GoFrame ᒐ = default; try
{
    v = v.ΔCopy();

    func([GoFunc("clos[...].func1")] () => {
        global::go.golib.GoValueAssign.CopyInto(ref Ꮡ(s, 3).ValueSlot, v);
    })();
    defer([GoFunc("clos[...].func2")] (ж<E> p) => {
        global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, v);
    }, Ꮡ(s, 4), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var b = slice<nint>([1, 2, 3, 4, 5]);
    elem(b, (nint)30);
    elem((S)b, (nint)31);
    fmt.Println(b);
    var p = elemU((S)b, 1, (nint)20);
    p.Value++;
    fmt.Println(b);
    arg((S)b, (nint)7);
    fmt.Println(b, same<S, nint>((S)b), same<slice<nint>, nint>(b));
    intElem((S)b);
    fmt.Println(b);
    foreach (var (i, q) in range(ptrs<S, nint>((S)b))) {
        q.Value = i;
    }
    fmt.Println(b);
    var c = slice<P>([new(1, 2), new(3, 4), new(5, 6)]);
    field((SP)c);
    fmt.Println(c);
    field(c);
    fmt.Println(c);
    var d = new slice<Q>(2, () => new(nil));
    deep(d);
    fmt.Println(d);
    var g = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(3)), 3);
    rows<slice<array<nint>>, array<nint>>(g);
    fmt.Println(g.OrTypedNil(3L));
    var n = slice<slice<nint>>([[1, 2], [3, 4]]);
    nested<slice<slice<nint>>, slice<nint>, nint>(n, (nint)9);
    fmt.Println(n);
    ref var sb = ref heap<S>((S)b, out var Ꮡsb);
    pp(Ꮡsb, (nint)77);
    fmt.Println(b);
    var h = new holder<S, nint>(sb);
    h.at(0).Value = 100;
    h.last().Value = 500;
    fmt.Println(b);
    fmt.Println(pan<S, nint>(sb), pan<slice<@string>, @string>(slice<@string>(["a"])));
    clos(sb, (nint)88);
    fmt.Println(b);
    var str = slice<@string>(["a", "b", "c"]);
    elem(str, (@string)"z");
    fmt.Println(str);
}

} // end main_package
