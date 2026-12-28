namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = UnnamedConstraintParameter.lib_package;
using UnnamedConstraintParameter;

partial class main_package {

partial interface Key<K, V> {
    @string Get(V _);
}
partial interface Stringish<E> {
    @string String();
}
public delegate @string Said();
public delegate @string Gen<U>(U _);
public delegate @string GetSaid(nint _);

public static partial @string Name(this Said f) { return f(); }

public static partial @string Name<U>(this Gen<U> g) {
    U u = builtin.GoZero<U>();
    return "gen "u8 + g(u);
}

public static partial @string Get(this GetSaid g, nint n) { return g(n); }

public static partial @string KeyOf<T, K, V, TΔKey>(T t, K k, V v)
    where TΔKey : struct, KeyΔshape<T, K, V>
{
    k = k.ΔCopy();

    return TΔKey.Get(t, v) + fmt.Sprint((k).OrTypedNilOf());
}

public static partial @string Text<T, E, TΔStringish>(T t, E e)
    where TΔStringish : struct, StringishΔshape<T, E>
{
    e = e.ΔCopy();

    return TΔStringish.String(t) + fmt.Sprintf(" %T"u8, (e).OrTypedNilOf());
}

internal static @string viaFunc<E>(E e) {
    e = e.ΔCopy();

    return NameOf<Gen<E>, E, GenᴠMarkerΔshape<E, E>>([GoFunc("viaFunc[...].func1")] (E _) => "in", e) + NameOf<Gen<E>, slice<E>, GenᴠMarkerΔshape<E, slice<E>>>([GoFunc("viaFunc[...].func2")] (E _) => "in", default) + lib.NameOf<Said, E, lib.MarkerΔshapeDyn<Said, E>>([GoFunc("viaFunc[...].func3")] () => "fn", e);
}

internal static void funcs() {
    var f = new Said([GoFunc("funcs.func1")] () => "f");
    var g = new Gen<nint>([GoFunc("funcs.func2")] (nint i) => fmt.Sprint("g", i));
    fmt.Println(NameOf<Said, nint, SaidᴠMarkerΔshape<nint>>(f, 1), NameOf<Said, @string, SaidᴠMarkerΔshape<@string>>(f, (@string)"s"), NameOf<Gen<nint>, nint, GenᴠMarkerΔshape<nint, nint>>(g, 1), NameOf<Gen<nint>, @string, GenᴠMarkerΔshape<nint, @string>>(g, (@string)"s"));
    fmt.Println(lib.NameOf<Said, nint, lib.MarkerΔshapeDyn<Said, nint>>(f, 1), lib.NameOf<Said, @string, lib.MarkerΔshapeDyn<Said, @string>>(f, (@string)"s"), lib.NameOf<Gen<nint>, nint, lib.MarkerΔshapeDyn<Gen<nint>, nint>>(g, 1), lib.NameOf<Gen<nint>, @string, lib.MarkerΔshapeDyn<Gen<nint>, @string>>(g, (@string)"s"));
    fmt.Println(KeyOf<GetSaid, @string, nint, GetSaidᴠKeyΔshape<@string>>(new GetSaid([GoFunc("funcs.func3")] (nint i) => fmt.Sprint(i, "!")), (@string)"k", 5), KeyOf<GetSaid, float64, nint, GetSaidᴠKeyΔshape<float64>>(new GetSaid([GoFunc("funcs.func4")] (nint i) => "z"), 1.5D, 5));
    fmt.Println(Text<time.Duration, nint, timeꓸDurationᴠStringishΔshape<nint>>(time.Second, 1), Text<time.Duration, @string, timeꓸDurationᴠStringishΔshape<@string>>(time.Second, (@string)"s"), Text<time.Weekday, bool, timeꓸWeekdayᴠStringishΔshape<bool>>(time.Monday, true));
    fmt.Println(viaFunc(true), new Marked<Said, nint, SaidᴠMarkerΔshape<nint>>(f).Say(), new Marked<Said, @string, SaidᴠMarkerΔshape<@string>>(f).Say(), new Marked<Gen<nint>, @string, GenᴠMarkerΔshape<nint, @string>>(g).Say());
    fmt.Printf("%T\n"u8, new Marked<Said, @string, SaidᴠMarkerΔshape<@string>>(f));
}

partial struct Marked<T, U, TΔMarker>
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    public T ΔT;
}

public static partial @string Say<T, U, TΔMarker>(this Marked<T, U, TΔMarker> m)
    where TΔMarker : struct, MarkerΔshape<T, U>
{ return TΔMarker.Name(m.ΔT); }

} // end main_package
