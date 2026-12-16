namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct slotOf<P, T>
    where P : /* *T */ ICorePointer<P, T>
{
    internal P p;
}

internal static T read<P, T>(this slotOf<P, T> s)
    where P : /* *T */ ICorePointer<P, T>
{ return s.p.ValueSlot.ΔCopy(); }

partial struct intSlot<P>
    where P : /* ~*int */ ICorePointer<P, nint>
{
    internal P p;
}

internal static T identity<T>(T t) {
    t = t.ΔCopy();

    return t;
}

internal static T viaSlot<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var s = new slotOf<P, T>(p: p);
    var u = new slotOf<P, T>(p);
    if (!AreEqual(u.p, s.p)) {
        T zero = builtin.GoZero<T>();
        return zero;
    }
    return u.read();
}

internal static nint viaIntSlot(ж<nint> Ꮡp)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var s = new intSlot<P>(p: p);
    ж<s.p> += 1;
    return ж<s.p>;
}

internal static (nint, nint, nint, nint) viaContainers(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    (p).v++;
    var q = identity<P>(Ꮡp);
    var s = slice<ж<cell>>([p, q]);
    var a = array<ж<cell>>([p, q]);
    var plain = slice<ж<cell>>([p]);
    var keys = new map<ж<cell>, nint>{[p] = 1};
    var vals = new map<nint, ж<cell>>{[1] = p};
    keys[p] += 2;
    var (n, ok) = keys[p, ꟷ];
    var ch = new channel<ж<cell>>(1);
    ch.ᐸꟷ(p);
    var got = ᐸꟷ(ch);
    (got.Value).v += 10;
    if (!ok || !AreEqual(s[1], a[0]) || !AreEqual(plain[0], vals[1])) {
        return (0, 0, 0, 0);
    }
    return ((q.Value).v, len(s) + len(a) + len(plain), n + keys[p], (vals[1].Value).v);
}

internal static void erasedTypeArgs() {
    ref var c = ref heap<cell>(new cell(v: 7), out var Ꮡc);
    ref var x = ref heap<nint>(4, out var Ꮡx);
    var (a, b, d, e) = viaContainers(Ꮡc);
    fmt.Println("erased type arguments", viaSlot<cell>(Ꮡc).v, viaIntSlot(Ꮡx), x, a, b, d, e, c.v);
}

} // end main_package
