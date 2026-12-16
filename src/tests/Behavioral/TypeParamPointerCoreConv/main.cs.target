namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct node {
    internal nint v;
}

partial class NodePtr /*ж<node>*/;

internal static nint value<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return (p?.Box).Value.v; }

internal static T wrap<T>(ж<node> q)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return T.FromBox(q); }

internal static nint read<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return (p.Value).v; }

internal static void bump<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{
    (p.Value).v++;
    p.Value = new node(v: (p.Value).v * 10);
}

internal static nint either<T>(T p)
    where T : /* *go2cs/TypeParamPointerCoreConv.node | go2cs/TypeParamPointerCoreConv.NodePtr */ ICorePointer<T, node>
{ return (p?.Box).Value.v + (p.Value).v; }

internal static nint exact(ж<node> p)
    /* where T : *node (erased: T renders as ж<node>) */
{ return (p).Value.v; }

partial struct holder<P>
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{
    internal P p;
}

internal static nint get<P>(this holder<P> h)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{ return (h.p?.Box).Value.v; }

internal static bool same<P>(this holder<P> h, ж<node> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{ return h.p?.Box == q; }

internal static NodePtr named<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return new NodePtr(p?.Box); }

internal static T fromNamed<T>(NodePtr np)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return T.FromBox(((ж<node>)np)); }

internal static U across<T, U>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
    where U : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<U, node>
{ return U.FromBox(p?.Box); }

internal static bool isZero<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return p?.Box == nil; }

internal static holder<P> set<P>(this holder<P> h, ж<node> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{
    h.p = P.FromBox(q);
    return h;
}

internal static P make1<P>(ж<node> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{
    P p = P.FromBox(q);
    return p;
}

internal static P ret<P>(ж<node> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<P, node>
{ return P.FromBox(q); }

partial struct exactHolder<P, T>
    where P : /* *T */ ICorePointer<P, T>
{
    internal P p;
}

internal static exactHolder<P, T> set<P, T>(this exactHolder<P, T> h, ж<T> q)
    where P : /* *T */ ICorePointer<P, T>
{
    h.p = P.FromBox(q);
    return h;
}

partial struct inner {
    internal nint v;
}

public partial struct deep {
    internal nint v;
    internal inner @in;
}

partial class DeepPtr /*ж<deep>*/;

internal static ж<nint> addrField<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).Ꮡv; }

internal static ж<deep> addrSelf<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).nilcheck(); }

internal static ж<nint> addrNested<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).Ꮡin.Ꮡv; }

internal static ж<nint> addrExact(ж<deep> p)
    /* where P : *deep (erased: P renders as ж<deep>) */
{ return p.Ꮡv; }

partial struct derefHolder<P>
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{
    internal P p;
}

internal static nint read⁔<P>(/*this*/ derefHolder<P> h)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (h.p.Value).v; }

internal static void write⁔<P>(/*this*/ derefHolder<P> h, deep d)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ h.p.Value = d; }

partial struct exactDerefHolder<P, T>
    where P : /* *T */ ICorePointer<P, T>
{
    internal P p;
}

internal static T get<P, T>(this exactDerefHolder<P, T> h)
    where P : /* *T */ ICorePointer<P, T>
{ return h.p.ValueSlot.ΔCopy(); }

internal static nint useP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p.Value).v; }

internal static nint callUseP<P>(ж<deep> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return useP<P>(P.FromBox(q)); }

internal static (derefHolder<P>, slice<P>) literalsP<P>(ж<deep> q)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{
    var ps = slice<P>([P.FromBox(q)]);
    ps = append(ps, P.FromBox(q));
    return (new derefHolder<P>(P.FromBox(q)), ps);
}

internal static nint plainDeep(ref deep q) { return q.v; }

internal static (nint, ж<deep>, ж<deep>) toPlainP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{
    ж<deep> q = (p?.Box);
    ж<deep> r = default;
    r = (p?.Box);
    return (plainDeep(ref (p?.Box).DerefOrNull()), q, r);
}

internal static ж<deep> backP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box); }

internal static nint sizeP<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{ return 3; }

partial interface Cmp {
}

internal static void incAny(ж<nint> Ꮡp)
    /* where T : *int (erased: T renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    p += 1;
}

internal static nint readAny<T>(T p)
    where T : /* interface{~*go2cs/TypeParamPointerCoreConv.node; any} */ ICorePointer<T, node>
{
    return (p?.Box).Value.v + (p.Value).v;
}

partial struct cmpHolder<P>
    where P : /* interface{*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node>
{
    internal P p;
}

internal static nint read⁔<P>(/*this*/ cmpHolder<P> c)
    where P : /* interface{*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node>
{ return (c.p.Value).v; }

partial struct approxCmpHolder<P>
    where P : /* interface{~*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node>
{
    internal P p;
}

internal static nint read⁔<P>(/*this*/ approxCmpHolder<P> c)
    where P : /* interface{~*go2cs/TypeParamPointerCoreConv.node; go2cs/TypeParamPointerCoreConv.Cmp} */ ICorePointer<P, node>
{ return (c.p.Value).v + (c.p?.Box).Value.v; }

/*[3]*/ partial class ArrPtr /*ж<array<nint>>*/;

internal static nint sumRange<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    nint s = 0;
    foreach (var i in range(3)) {
        s += i;
    }
    foreach (var (_, v) in range(p.Value)) {
        s += v;
    }
    foreach (var (i, v) in range(p.Value)) {
        (p.Value)[2] = 10;
        s += i * v;
    }
    nint n = 0;
    foreach (var _ᴛ1 in range(3)) {
        n++;
    }
    return s * 10 + n;
}

internal static nint sumRangeExact(ж<array<nint>> Ꮡp)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    nint s = 0;
    foreach (var (i, v) in range(p)) {
        s += i + v;
    }
    return s;
}

internal static nint sumKeys<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    nint s = 0;
    foreach (var i in range(3)) {
        s += i;
    }
    return s;
}

internal static (T, bool) setPair<T>(T t)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var a = ref heap(builtin.GoZero<T>(), out var Ꮡa);
    var p = Ꮡa;
    p.ValueSlot = t.ΔCopy();
    var q = @new<T>();
    return (p.ValueSlot.ΔCopy(), !AreEqual(p, q) && p != nil);
}

partial struct pairHolder<T, P>
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{
    internal T t;
}

internal static P ptr<T, P>(this ж<pairHolder<T, P>> Ꮡh)
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{ return P.FromBox((Ꮡh.Ꮡt)); }

internal static bool same<T, P>(this ж<pairHolder<T, P>> Ꮡh)
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{ return AreEqual(Ꮡh.ptr(), Ꮡh.ptr()); }

internal static void main() {
    var n = Ꮡ(new node(v: 7));
    var np = new NodePtr(n);

    fmt.Println(value(n), value(np));

    var w1 = wrap<ж<node>>(n);
    var w2 = wrap<NodePtr>(n);
    fmt.Println(w1 == n, (ж<node>)(w2) == n, w1.v, (w2.Value).v);

    fmt.Println(read(n), read(np));
    bump(n);
    fmt.Println(n.v);
    bump(np);
    var evalᴛ1 = read(np);
    fmt.Println(n.v, evalᴛ1);

    fmt.Println(either(n), either(np));
    fmt.Println(exact(n));

    var h = new holder<NodePtr>(p: np);
    fmt.Println(h.get(), h.same(n), h.same(Ꮡ(new node(v: n.v))));

    fmt.Println((ж<node>)(named(n)) == n, fromNamed<ж<node>>(np) == n, (across<NodePtr, ж<node>>(np)).Value.v);

    holder<ж<node>> zero = default;
    fmt.Println(zero.same(nil), zero.same(n), isZero(zero.p), isZero(np));

    NodePtr nilp = default;
    fmt.Println((ж<node>)(nilp) == nil, wrap<NodePtr>(nil) == nil);

    var s1 = new holder<NodePtr>().set(n);
    var s2 = new holder<ж<node>>().set(nil);
    fmt.Println(s1.get(), s1.same(n), s2.p == nil);
    var evalᴛ2 = make1<NodePtr>(n);
    var evalᴛ3 = (ж<node>)(evalᴛ2) == n;
    var evalᴛ4 = make1<ж<node>>(n);
    var evalᴛ5 = ret<NodePtr>(n);
    var evalᴛ6 = ret<ж<node>>(nil);
    fmt.Println(evalᴛ3, evalᴛ4.v, ((ж<node>)(evalᴛ5)).Value.v, evalᴛ6 == nil);
    var e = new exactHolder<ж<node>, node>().set(n);
    fmt.Println(e.p == n, e.p.v);

    var d = Ꮡ(new deep(v: 1));
    var dp = new DeepPtr(d);
    addrField(d).Value = 10;
    addrNested(dp).Value = 20;
    var evalᴛ7 = addrSelf(d);
    var evalᴛ8 = evalᴛ7 == d;
    var evalᴛ9 = addrSelf(dp);
    fmt.Println(d.v, d.@in.v, evalᴛ8, evalᴛ9 == d);
    addrExact(d).Value = 70;
    fmt.Println(d.v);

    var dh = new derefHolder<DeepPtr>(p: dp);
    dh.write(new deep(v: 30));
    var evalᴛ10 = dh.read();
    var evalᴛ11 = new exactDerefHolder<ж<deep>, deep>(p: d).get();
    fmt.Println(evalᴛ10, d.v, evalᴛ11.v);

    fmt.Println(callUseP<DeepPtr>(d));
    var (lh, lps) = literalsP<DeepPtr>(d);
    fmt.Println(len(lps), (ж<deep>)(lps[1]) == d, lh.read());
    var (pa, pq, pr) = toPlainP(dp);
    fmt.Println(pa, pq == d, pr == d, backP(dp) == d);
    fmt.Println(sizeP(Ꮡ(array<nint>([1, 2, 3]))));
    ref var x = ref heap<nint>(4, out var Ꮡx);
    incAny(Ꮡx);
    var evalᴛ12 = readAny(n);
    var evalᴛ13 = readAny(np);
    var evalᴛ14 = new cmpHolder<ж<node>>(p: n).read();
    var evalᴛ15 = new approxCmpHolder<NodePtr>(p: np).read();
    fmt.Println(x, evalᴛ12, evalᴛ13, evalᴛ14, evalᴛ15);

    ref var ra = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡra);
    fmt.Println(sumRange(Ꮡra), ra[2]);
    ref var rb = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡrb);
    var evalᴛ16 = sumRange(new ArrPtr(Ꮡrb));
    var evalᴛ17 = sumRangeExact(Ꮡ(array<nint>([1, 2, 3])));
    var evalᴛ18 = sumKeys<ArrPtr>(nil);
    fmt.Println(evalᴛ16, rb[2], evalᴛ17, evalᴛ18);

    var (pv, pok) = setPair<nint>(5);
    var ph = Ꮡ(new pairHolder<node, ж<node>>(t: new node(v: 3)));
    (ph.ptr().Value).v = 4;
    var evalᴛ19 = ph.ptr();
    var evalᴛ20 = ph.same();
    fmt.Println(pv, pok, ph.t.v, (evalᴛ19.Value).v, evalᴛ20);
}

} // end main_package
