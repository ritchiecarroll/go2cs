namespace go;

using fmt = fmt_package;
using ꓸꓸꓸжdeep = variadic<ж<main_package.deep>>;

partial class main_package {

public partial struct node {
    internal nint v;
}

partial struct NodePtr /*ж<node>*/;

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

partial struct DeepPtr /*ж<deep>*/;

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
{ return /* len(p) */ 3; }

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

/*[3]*/ partial struct ArrPtr /*ж<array<nint>>*/;

internal static nint sumRange<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    nint s = 0;
    foreach (var i in range(/* p */ 3)) {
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
    foreach (var _ᴛ1 in range(/* p */ 3)) {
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
    foreach (var i in range(/* p */ 3)) {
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

internal static nint rangeCmpTilde<P>(P p, P q)
    where P : /* interface{~*[3]int; comparable} */ ICorePointer<P, array<nint>>
{
    nint s = 0;
    foreach (var (_, v) in range(p.Value)) {
        s += v;
    }
    if (AreEqual(p, q)) {
        s += 1000;
    }
    return s;
}

internal static nint rangeCmpExact(ж<array<nint>> Ꮡp, ж<array<nint>> q)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    nint s = 0;
    foreach (var (i, v) in range(p)) {
        s += i * v;
    }
    if (!AreEqual(Ꮡp, q)) {
        s += 2000;
    }
    return s;
}

internal static ж<deep> plainN(ж<deep> q) { return q; }

internal static nint plainV(params ꓸꓸꓸжdeep qsʗp) {
    var qs = qsʗp.sslice();

    return len(qs);
}

partial struct plainHolder {
    internal ж<deep> q;
}

internal static (ж<deep>, nint, slice<ж<deep>>, plainHolder, plainHolder, slice<ж<deep>>) crossP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{
    slice<ж<deep>> qs = default;
    qs = append(qs, (p?.Box));
    return (plainN((p?.Box)), plainV((p?.Box), (p?.Box)), qs, new plainHolder((p?.Box)), new plainHolder(q: (p?.Box)), slice<ж<deep>>([(p?.Box)]));
}

internal static (nint, nint) sizeExact(ж<array<nint>> p)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{ return (/* len(p) */ (nint)3, /* cap(p) */ (nint)3); }

internal static partial nint sizeCall<P>(Func<P> f)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{ return len(f(), 3) + cap(f(), 3); }

internal static partial nint sizeExactCall(Func<ж<array<nint>>> f)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{ return len(f(), 3) + cap(f(), 3); }

internal static nint indexP<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    p.Value[1] = 9;
    p.Value[2] += 1;
    var s = p.Value[..];
    var t = p.Value[1..];
    return p.Value[0] + p.Value[1] + len(s) + len(t) + s[2];
}

partial struct cell {
    internal nint x;
}

internal static nint indexElemP<P>(P p)
    where P : /* ~*[2]go2cs/TypeParamPointerCoreConv.cell */ ICorePointer<P, array<cell>>
{
    p.Value[1].x += 10;
    return p.Value[1].x;
}

partial struct arrHolder {
    internal array<nint> arr = new(3);
}

partial struct arrOuter {
    internal arrHolder @in;
}

internal static nint elemAddrP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.arrHolder */ ICorePointer<P, arrHolder>
{
    var q = (p?.Box).at(arrHolder.Ꮡarr, 1);
    q.Value = 5;
    return (p.Value).arr[1];
}

internal static nint nestedElemAddrP<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.arrOuter */ ICorePointer<P, arrOuter>
{
    var q = (p?.Box).Ꮡin.at(arrHolder.Ꮡarr, 0);
    q.Value = 4;
    return (p.Value).@in.arr[0];
}

internal static void inc(this ref cell c) { c.x++; }

internal static nint elemIndexAddrP<P>(P p, nint i)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    var q = (p?.Box).at<nint>(1);
    q.Value = 41;
    var r = (p?.Box).at<nint>(i);
    r.Value += 1;
    return p.Value[1] + p.Value[i];
}

internal static nint elemFieldAddrP<P>(P p)
    where P : /* ~*[2]go2cs/TypeParamPointerCoreConv.cell */ ICorePointer<P, array<cell>>
{
    var q = (p?.Box).at<cell>(1).Ꮡx;
    q.Value = 7;
    var c = (p?.Box).at<cell>(0);
    c.inc();
    return p.Value[1].x + p.Value[0].x;
}

internal static nint elemIndexAddrExact(ж<array<nint>> Ꮡp, nint i)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var q = Ꮡp.at<nint>(1);
    q.Value = 41;
    var r = Ꮡp.at<nint>(i);
    r.Value += 1;
    return p[1] + p[i];
}

internal static nint elemFieldAddrExact(ж<array<cell>> Ꮡp)
    /* where P : *[2]cell (erased: P renders as ж<array<cell>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var q = Ꮡp.at<cell>(1).Ꮡx;
    q.Value = 7;
    var c = Ꮡp.at<cell>(0);
    c.inc();
    return p[1].x + p[0].x;
}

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
    ref var rc = ref heap<array<nint>>(array<nint>([4, 6, 8]), out var Ꮡrc);
    ref var rd = ref heap<array<nint>>(rc.Clone(), out var Ꮡrd);
    fmt.Println(rangeCmpTilde(Ꮡrc, Ꮡrc), rangeCmpExact(Ꮡrc, Ꮡrd));

    var (cn, cv, cqs, ch1, ch2, cds) = crossP(dp);
    fmt.Println(cn == d, cv, len(cqs), cqs[0] == d, ch1.q == d, ch2.q == d, cds[0] == d);
    nint calls = 0;
    var (sl, sc) = sizeExact(Ꮡ(new nint[]{}.array(3)));
    nint sn = sizeCall([GoFunc("main.func1")] ArrPtr () => {
        calls++;
        return Ꮡrb;
    });
    fmt.Println(sl, sc, sn, calls);
    nint nilCalls = 0;
    var nilP = [GoFunc("main.func2")] ArrPtr () => {
        nilCalls++;
        return default;
    };
    var nilQ = [GoFunc("main.func3")] [return: GoSigDims("func()([3])")] ж<array<nint>> () => {
        nilCalls++;
        return ж<array<nint>>.NilBoxOfDims(3L);
    };
    fmt.Println(sizeCall(nilP), sizeExactCall(nilQ), len(nilQ(), 3), cap(nilP(), 3), nilCalls);
    ref var ia = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡia);
    ref var ic = ref heap<array<cell>>(array<cell>([new(1), new(3)]), out var Ꮡic);
    ref var ah = ref heap(new arrHolder(), out var Ꮡah);
    ref var ao = ref heap(new arrOuter(), out var Ꮡao);
    var evalᴛ21 = indexP(Ꮡia);
    var evalᴛ22 = indexElemP(Ꮡic);
    var evalᴛ23 = elemAddrP(Ꮡah);
    var evalᴛ24 = nestedElemAddrP(Ꮡao);
    fmt.Println(evalᴛ21, ia.Clone(), evalᴛ22, ic.Clone(), evalᴛ23, ah.ΔClone(), evalᴛ24, ao.ΔClone());
    ref var ja = ref heap<array<nint>>(out var Ꮡja);
    ja = array<nint>([1, 2, 3]);
    ref var jc = ref heap<array<cell>>(out var Ꮡjc);
    jc = array<cell>([new(1), new(2)]);
    ref var ka = ref heap<array<nint>>(out var Ꮡka);
    ka = array<nint>([1, 2, 3]);
    ref var kc = ref heap<array<cell>>(out var Ꮡkc);
    kc = array<cell>([new(1), new(2)]);
    var evalᴛ25 = elemIndexAddrP(Ꮡja, 2);
    var evalᴛ26 = elemFieldAddrP(Ꮡjc);
    var evalᴛ27 = elemIndexAddrExact(Ꮡka, 2);
    var evalᴛ28 = elemFieldAddrExact(Ꮡkc);
    fmt.Println(evalᴛ25, ja.Clone(), evalᴛ26, jc.Clone(), evalᴛ27, ka.Clone(), evalᴛ28, kc.Clone());
    nestedIndex();
    slicedConv();
}

} // end main_package
