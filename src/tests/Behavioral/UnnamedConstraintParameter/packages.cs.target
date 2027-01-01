namespace go;

using fmt = fmt_package;
using time = time_package;
using api = UnnamedConstraintParameter.api_package;
using over = UnnamedConstraintParameter.over_package;
using UnnamedConstraintParameter;

partial class main_package {

partial struct Crate<E> {
    public E ΔE;
}
partial struct Count2 {
    internal nint n;
}
partial struct Holds<E> {
    /*embed*/ public UnnamedConstraintParameter.api_package.Has Has;
    public E ΔE;
}

public static @string Name<E>(this Crate<E> b) {
    b = b.ΔClone();

    return fmt.Sprintf("box %v"u8, (b.ΔE.ΔCopy()).OrTypedNilOf());
}

public static @string Name(this ref Count2 p) {
    p.n++;
    return fmt.Sprint("p", p.n);
}

public static partial @string Marks<T, U, TΔMarker, UΔStringer>(T t, U u)
    where TΔMarker : struct, apiꓸMarkerΔshape<T, U>
    where UΔStringer : struct, fmtꓸStringerΔshape<U>
{
    u = u.ΔCopy();

    return TΔMarker.Name(t) + "/"u8 + UΔStringer.String(u);
}

internal static void packages() {
    var f = new Said([GoFunc("packages.func1")] () => "f");
    var b = new Crate<nint>(3);
    var p = Ꮡ(new Count2());
    fmt.Println(over.M<Said, time.Duration, over.apiꓸMarkerΔshapeDyn<Said, time.Duration>, over.fmtꓸStringerΔshapeDyn<time.Duration>>(f, time.Second), over.M<Crate<nint>, time.Duration, over.apiꓸMarkerΔshapeDyn<Crate<nint>, time.Duration>, over.fmtꓸStringerΔshapeDyn<time.Duration>>(b, time.Second), over.M<ж<Count2>, time.Weekday, over.apiꓸMarkerΔshapeDyn<ж<Count2>, time.Weekday>, over.fmtꓸStringerΔshapeDyn<time.Weekday>>(p, time.Monday), Marks<Said, time.Duration, SaidᴠapiꓸMarkerΔshape<time.Duration>, timeꓸDurationᴠfmtꓸStringerΔshape>(f, time.Second), Marks<Crate<nint>, time.Duration, apiꓸMarkerΔshapeDyn<Crate<nint>, time.Duration>, timeꓸDurationᴠfmtꓸStringerΔshape>(b, time.Second), Marks<ж<Count2>, time.Weekday, apiꓸMarkerΔshapeDyn<ж<Count2>, time.Weekday>, timeꓸWeekdayᴠfmtꓸStringerΔshape>(p, time.Monday));
    fmt.Println(over.F<Said, nint, over.apiꓸFreeΔshapeDyn<Said, nint>>(f, 1), over.F<Crate<nint>, nint, over.apiꓸFreeΔshapeDyn<Crate<nint>, nint>>(b, 1), over.F<Crate<nint>, @string, over.apiꓸFreeΔshapeDyn<Crate<nint>, @string>>(b, (@string)"s"), over.F<ж<Count2>, @string, over.apiꓸFreeΔshapeDyn<ж<Count2>, @string>>(p, (@string)"s"), over.F<ж<Count2>, nint, over.apiꓸFreeΔshapeDyn<ж<Count2>, nint>>(p, 1));
    fmt.Println(over.N<Said, nint, over.apiꓸNumΔshapeDyn<Said, nint>>(f, 1), over.N<Crate<nint>, nint, over.apiꓸNumΔshapeDyn<Crate<nint>, nint>>(b, 1), over.N<Crate<nint>, @string, over.apiꓸNumΔshapeDyn<Crate<nint>, @string>>(b, (@string)"s"), over.N<ж<Count2>, @string, over.apiꓸNumΔshapeDyn<ж<Count2>, @string>>(p, (@string)"s"));
    fmt.Println(over.Outer<Said, nint, over.apiꓸFreeΔshapeDyn<Said, nint>>(f, 1), over.Outer<Crate<nint>, nint, over.apiꓸFreeΔshapeDyn<Crate<nint>, nint>>(b, 1), over.Outer<Crate<nint>, @string, over.apiꓸFreeΔshapeDyn<Crate<nint>, @string>>(b, (@string)"s"), over.Outer<ж<Count2>, @string, over.apiꓸFreeΔshapeDyn<ж<Count2>, @string>>(p, (@string)"s"));
    var r = (Ꮡ(new over.Reg<ж<Count2>, @string, over.apiꓸFreeΔshapeDyn<ж<Count2>, @string>>())).Add(p).Add(p);
    var q = (Ꮡ(new over.Reg<Crate<nint>, @string, over.apiꓸFreeΔshapeDyn<Crate<nint>, @string>>())).Add(b);
    fmt.Println(r.All(), q.All(), p.n);
    fmt.Println(over.H<api.Has, nint, over.apiꓸHidΔshapeDyn<api.Has, nint>>(new api.Has(), 1), over.H<Holds<nint>, nint, over.apiꓸHidΔshapeDyn<Holds<nint>, nint>>(new Holds<nint>(), 1), over.H<Holds<nint>, @string, over.apiꓸHidΔshapeDyn<Holds<nint>, @string>>(new Holds<nint>(), (@string)"s"), over.H<ж<Holds<nint>>, @string, over.apiꓸHidΔshapeDyn<ж<Holds<nint>>, @string>>(Ꮡ(new Holds<nint>()), (@string)"s"));
}

} // end main_package
