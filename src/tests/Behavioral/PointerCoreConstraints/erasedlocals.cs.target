namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial struct localErasedTypes_ps /*[]ж<cell>*/;

internal partial struct localErasedTypes_mp /*map[ж<cell>, nint]*/;

internal static (nint, nint) localErasedTypes(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var s = new localErasedTypes_ps(new ж<cell>[]{Ꮡp, Ꮡp}.slice());
    var m = new localErasedTypes_mp(new map<ж<cell>, nint>{[Ꮡp] = 3});
    (s[1].Value).v++;
    return (len(s), m[Ꮡp] + (p).v);
}

internal partial struct localBoundTypes_mp<T> /*map[ж<T>, T]*/;

internal partial struct localBoundTypes_ps<T> /*[2]ж<T>*/;

internal static (nint, bool) localBoundTypes<T>(ж<T> p, T t)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var m = new localBoundTypes_mp<T>(new map<ж<T>, T>{[p] = t.ΔCopy()});
    var a = new localBoundTypes_ps<T>(new array<ж<T>>(2){[1] = p});
    return (len(m), AreEqual(a[1], p) && a[0] == nil);
}

internal static @string pointerIfaceElems(ж<ev> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var s = new slice<fmt.Stringer>(2){[1] = new evжStringer(Ꮡp)};
    var a = new array<fmt.Stringer>(3){[2] = new evжStringer(Ꮡp)};
    var m = new map<nint, fmt.Stringer>{[1] = new evжStringer(Ꮡp)};
    var l = slice<fmt.Stringer>([new evжStringer(Ꮡp)]);
    p.n++;
    return fmt.Sprint(s[1], a[2], m[1], l[0], s[0] == nil, len(a));
}

internal static void erasedLocals() {
    ref var c = ref heap<cell>(new cell(1), out var Ꮡc);
    var (n, m) = localErasedTypes(Ꮡc);
    var (k, ok) = localBoundTypes(Ꮡc, c);
    ref var e = ref heap<ev>(new ev(5), out var Ꮡe);
    fmt.Println("erased locals", n, m, k, ok, pointerIfaceElems(Ꮡe));
}

} // end main_package
