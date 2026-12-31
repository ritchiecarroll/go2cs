namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface marker<U> {
    @string name();
    nint Up(nint _);
}
partial struct far<E> {
    internal E e;
}

internal static @string name<E>(this far<E> f) {
    f = f.ΔClone();

    return fmt.Sprintf("far %T"u8, (f.e.ΔCopy()).OrTypedNilOf());
}

internal static nint Up<E>(this far<E> f, nint n) { return n + 1; }

partial struct crate<E> {
    internal E e;
}

internal static @string name<E>(this ref crate<E> b) { return fmt.Sprintf("crate %T"u8, (b.e.ΔCopy()).OrTypedNilOf()); }
internal static nint Up<E>(this ref crate<E> b, nint n) { return n + 2; }

partial struct thing {
    internal nint n;
}

internal static @string name(this ref thing i) { return fmt.Sprint("thing ", i.n); }

internal static nint Up(this ref thing i, nint n) {
    i.n += n;
    return i.n;
}

internal static partial @string nameOf<T, U, TΔmarker>(T t, U u)
    where TΔmarker : struct, markerΔshape<T, U>
{
    t = t.ΔCopy();
    u = u.ΔCopy();

    return TΔmarker.name(t) + fmt.Sprintf(" %T %d"u8, (u).OrTypedNilOf(), TΔmarker.Up(t, 5));
}

partial struct held<T, U, TΔmarker>
    where TΔmarker : struct, markerΔshape<T, U>
{
    internal T t;
}

internal static partial @string say<T, U, TΔmarker>(this held<T, U, TΔmarker> h)
    where TΔmarker : struct, markerΔshape<T, U>
{ return TΔmarker.name(h.t); }

internal static @string inside<E>(E e) {
    e = e.ΔCopy();

    return nameOf<far<E>, nint, markerΔshapeDyn<far<E>, nint>>(new far<E>(e.ΔCopy()), 1) + nameOf<far<E>, @string, markerΔshapeDyn<far<E>, @string>>(new far<E>(e.ΔCopy()), (@string)"s");
}

internal static void unexported() {
    var i = Ꮡ(new thing(1));
    fmt.Println(nameOf<ж<thing>, nint, markerΔshapeDyn<ж<thing>, nint>>(i, 1), nameOf<ж<thing>, @string, markerΔshapeDyn<ж<thing>, @string>>(i, (@string)"s"), i.n);
    fmt.Println(nameOf<ж<crate<nint>>, nint, markerΔshapeDyn<ж<crate<nint>>, nint>>(Ꮡ(new crate<nint>(1)), 1), nameOf<ж<crate<nint>>, @string, markerΔshapeDyn<ж<crate<nint>>, @string>>(Ꮡ(new crate<nint>(1)), (@string)"s"), nameOf<far<nint>, nint, markerΔshapeOf<far<nint>, nint>>(new far<nint>(1), 1), nameOf<far<nint>, @string, markerΔshapeDyn<far<nint>, @string>>(new far<nint>(1), (@string)"s"));
    fmt.Println(new held<ж<thing>, bool, markerΔshapeDyn<ж<thing>, bool>>(i).say(), new held<ж<crate<bool>>, bool, markerΔshapeDyn<ж<crate<bool>>, bool>>(Ꮡ(new crate<bool>())).say(), new held<far<bool>, nint, markerΔshapeDyn<far<bool>, nint>>().say(), new held<far<bool>, bool, markerΔshapeOf<far<bool>, bool>>().say());
    fmt.Println(inside(true));
}

} // end main_package
