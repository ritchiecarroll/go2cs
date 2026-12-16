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
}

} // end main_package
