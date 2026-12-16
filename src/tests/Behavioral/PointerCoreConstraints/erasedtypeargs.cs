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

    var s = new slotOf<ж<T>, T>(p: Ꮡp);
    var u = new slotOf<ж<T>, T>(Ꮡp);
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

    var s = new intSlot<ж<nint>>(p: Ꮡp);
    s.p.Value += 1;
    return s.p.Value;
}

internal static (nint, nint, nint, nint) viaContainers(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    (p).v++;
    var q = identity<ж<cell>>(Ꮡp);
    var s = slice<ж<cell>>([Ꮡp, q]);
    var a = array<ж<cell>>([Ꮡp, q]);
    var plain = slice<ж<cell>>([Ꮡp]);
    var keys = new map<ж<cell>, nint>{[Ꮡp] = 1};
    var vals = new map<nint, ж<cell>>{[1] = Ꮡp};
    keys[Ꮡp] += 2;
    var (n, ok) = keys[Ꮡp, ꟷ];
    var ch = new channel<ж<cell>>(1);
    ch.ᐸꟷ(Ꮡp);
    var got = ᐸꟷ(ch);
    (got.Value).v += 10;
    if (!ok || !AreEqual(s[1], a[0]) || !AreEqual(plain[0], vals[1])) {
        return (0, 0, 0, 0);
    }
    return ((q.Value).v, len(s) + len(a) + len(plain), n + keys[Ꮡp], (vals[1].Value).v);
}

internal static void erasedTypeArgs() {
    ref var c = ref heap<cell>(new cell(v: 7), out var Ꮡc);
    ref var x = ref heap<nint>(4, out var Ꮡx);
    var (a, b, d, e) = viaContainers(Ꮡc);
    fmt.Println("erased type arguments", viaSlot<cell>(Ꮡc).v, viaIntSlot(Ꮡx), x, a, b, d, e, c.v);
}

} // end main_package
