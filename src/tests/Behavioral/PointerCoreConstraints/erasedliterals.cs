namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (nint, nint, bool, nint) keyedElems(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var a = new array<ж<cell>>(2){[1] = p};
    var s = new slice<ж<cell>>(3){[2] = p};
    (a[1].Value).v++;
    (s[2].Value).v++;
    return (len(a), len(s), a[0] == nil && AreEqual(a[1], Ꮡp) && AreEqual(s[2], Ꮡp), (p).v);
}

internal static (nint, nint, bool, nint) keyedPlainElems(ж<cell> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var a = new array<ж<cell>>(2){[1] = p};
    var s = new slice<ж<cell>>(3){[2] = p};
    a[1].v++;
    s[2].v++;
    return (len(a), len(s), a[0] == nil && a[1] == Ꮡp && s[2] == Ꮡp, p.v);
}

internal static (bool, nint) nestedElided(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var ss = slice<slice<ж<cell>>>([[p]]);
    var m = new map<ж<cell>, slice<ж<cell>>>{[Ꮡp] = [p]};
    var aa = new array<ж<cell>>[]{array<ж<cell>>([p])}.array(2, () => new(1));
    (ss[0][0].Value).v++;
    (m[Ꮡp][0].Value).v++;
    (aa[0][0].Value).v++;
    return (AreEqual(ss[0][0], Ꮡp) && AreEqual(m[Ꮡp][0], Ꮡp) && AreEqual(aa[0][0], Ꮡp) && aa[1][0] == nil, (p).v);
}

internal partial struct anonStruct_st<P> /*dyn*/ {
    internal ж<cell> p;
}

internal static (bool, nint) anonStruct(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var st = new anonStruct_st<P>(Ꮡp);
    var kt = new anonStruct_st<P>(p: Ꮡp);
    (st.p.Value).v++;
    (kt.p.Value).v++;
    return (AreEqual(st.p, Ꮡp) && AreEqual(kt.p, Ꮡp), (p).v);
}

internal partial struct localPair_st<P> /*dyn*/ {
    internal ж<T> p;
}

internal partial struct localPair_pair<P> /*dyn*/ {
    internal ж<T> a, b;
}

internal static T localPair<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var st = new localPair_st<P>(Ꮡp);
    var pr = new localPair_pair<P>(Ꮡp, st.p);
    if (!AreEqual(pr.a, pr.b)) {
        T zero = builtin.GoZero<T>();
        return zero;
    }
    return pr.a.ValueSlot.ΔCopy();
}

internal static void erasedLiterals() {
    ref var c1 = ref heap<cell>(out var Ꮡc1);
    c1 = new cell(1);
    ref var c2 = ref heap<cell>(out var Ꮡc2);
    c2 = new cell(2);
    ref var c3 = ref heap<cell>(out var Ꮡc3);
    c3 = new cell(3);
    ref var c4 = ref heap<cell>(out var Ꮡc4);
    c4 = new cell(4);
    ref var c5 = ref heap<cell>(out var Ꮡc5);
    c5 = new cell(5);
    var (a, s, ok, v) = keyedElems(Ꮡc1);
    var (pa, ps, pok, pv) = keyedPlainElems(Ꮡc2);
    var (nok, nv) = nestedElided(Ꮡc3);
    var (sok, sv) = anonStruct(Ꮡc4);
    fmt.Println("erased literals", a, s, ok, v, pa, ps, pok, pv, nok, nv, sok, sv, localPair<cell>(Ꮡc5).v, c1.v, c3.v, c4.v);
}

} // end main_package
