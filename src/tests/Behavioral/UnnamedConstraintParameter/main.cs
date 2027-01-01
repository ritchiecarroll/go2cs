namespace go;

using fmt = fmt_package;
using @base = UnnamedConstraintParameter.base_package;
using lib = UnnamedConstraintParameter.lib_package;
using UnnamedConstraintParameter;

partial class main_package {

partial interface Marker<U> {
    @string Name();
}
partial struct Far<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Tag Tag;
    public E ΔE;
}
partial struct Near<E> {
    internal E e;
}
partial struct Plain {
    internal @string s;
}
partial struct Num<E> /*num:nint*/;
partial struct List<E> /*[]E*/;
public delegate @string Fn<E>(E _);
partial struct Count<E> {
    internal nint n;
}

partial struct Own<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Tag Tag;
    public E ΔE;
}

public static @string Name<E>(this Own<E> o) { return "own "u8 + o.Tag.Name(); }

public static @string Name<E>(this Near<E> n) {
    n = n.ΔClone();

    return fmt.Sprintf("near %T"u8, (n.e.ΔCopy()).OrTypedNilOf());
}

public static @string Name(this Plain p) { return "plain "u8 + p.s; }
public static @string Name<E>(this Num<E> n) { return fmt.Sprintf("num %d"u8, (nint)n); }
public static @string Name<E>(this List<E> l) { return fmt.Sprintf("list %v"u8, (slice<E>)l); }

public static partial @string Name<E>(this Fn<E> f) {
    E e = builtin.GoZero<E>();
    return "fn "u8 + f(e);
}

public static @string Name<E>(this Count<E> c) {
    c.n++;
    return fmt.Sprint("count ", c.n);
}

public static partial @string NameOf<T, U, TΔMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    u = u.ΔCopy();

    return TΔMarker.Name(t) + fmt.Sprintf(" %T"u8, (u).OrTypedNilOf());
}

public static @string Pass<T, U, TΔMarker, TΔlibꓸMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
    where TΔlibꓸMarker : struct, lib.MarkerΔshape<T, U>
{
    t = t.ΔCopy();
    u = u.ΔCopy();

    return NameOf<T, U, TΔMarker>(t, u) + "/"u8 + lib.NameOf<T, U, TΔlibꓸMarker>(t, u);
}

public static partial nint /*n*/ Many<T, U, TΔMarker>(U u, params variadic<T> tsʗp)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    nint n = default;
    var ts = tsʗp.sslice();

    foreach (var (_, t) in range(ts)) {
        n += len(TΔMarker.Name(t));
    }
    return n;
}
public static partial @string Conv<T, U, TΔMarker>(T t, U u)
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    t = t.ΔCopy();

    Marker<U> m = ((any)(t.ΔCopy()).OrTypedNilOf())?._<Marker<U>>();
    var (_, ok) = ((any)(t.ΔCopy()).OrTypedNilOf())._<Marker<nint>>(ᐧ);
    var tʗ1 = t.ΔReceiver();
    var f = [GoWrapper("Conv[...].func1")] () => TΔMarker.Name(tʗ1);
    return m.Name() + fmt.Sprint(ok) + f();
}

public static (T, map<@string, T>) Make<T, U>(U u) {
    T t = builtin.GoZero<T>();
    return (t.ΔCopy(), new map<@string, T>{["a"] = t});
}

partial interface Two<A, B> {
    @string Name();
}

public static partial @string Pair<T, A, B, TΔTwo>(T t, A a, B b)
    where TΔTwo : struct, TwoΔshape<T, A, B>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    return TΔTwo.Name(t) + fmt.Sprintf(" %T %T"u8, (a).OrTypedNilOf(), (b).OrTypedNilOf());
}

internal static void main() {
    values();
    pointers();
    unexported();
    selfNamed();
    funcs();
    packages();
    embeds();
}

internal static partial void values() {
    var f = new Far<nint>(Tag: new @base.Tag(S: "f"));
    var n = new Near<nint>(1);
    var p = new Plain("p");
    fmt.Println(NameOf<Far<nint>, nint, MarkerΔshapeOf<Far<nint>, nint>>(f, 1), NameOf<Far<nint>, @string, MarkerΔshapeDyn<Far<nint>, @string>>(f, (@string)"s"), NameOf<Near<nint>, nint, MarkerΔshapeOf<Near<nint>, nint>>(n, 1), NameOf<Near<nint>, float64, MarkerΔshapeDyn<Near<nint>, float64>>(n, 2.5D), NameOf<Plain, nint, MarkerΔshapeOf<Plain, nint>>(p, 1), NameOf<Plain, @string, MarkerΔshapeOf<Plain, @string>>(p, (@string)"s"));
    fmt.Println(NameOf<Num<nint>, @string, MarkerΔshapeDyn<Num<nint>, @string>>((Num<nint>)3, (@string)"s"), NameOf<List<nint>, @string, MarkerΔshapeDyn<List<nint>, @string>>(new List<nint>(new nint[]{1, 2}.slice()), (@string)"s"));
    var o = new Own<nint>(Tag: new @base.Tag(S: "o"));
    fmt.Println(Pass<Own<nint>, nint, MarkerΔshapeOf<Own<nint>, nint>, lib.MarkerΔshapeDyn<Own<nint>, nint>>(o, 1), Pass<Own<nint>, @string, MarkerΔshapeDyn<Own<nint>, @string>, lib.MarkerΔshapeDyn<Own<nint>, @string>>(o, (@string)"s"), Pass<Near<nint>, bool, MarkerΔshapeDyn<Near<nint>, bool>, lib.MarkerΔshapeDyn<Near<nint>, bool>>(n, true), Pass<Plain, rune, MarkerΔshapeOf<Plain, rune>, lib.MarkerΔshapeDyn<Plain, rune>>(p, (rune)'r'));
    fmt.Println(Many<Far<nint>, @string, MarkerΔshapeDyn<Far<nint>, @string>>((@string)"u", f, f), Many<Near<nint>, nint, MarkerΔshapeOf<Near<nint>, nint>>(1, n), Many<Near<nint>, @string, MarkerΔshapeDyn<Near<nint>, @string>>((@string)"u"));
    fmt.Println(Conv<Far<nint>, nint, MarkerΔshapeOf<Far<nint>, nint>>(f, 1), Conv<Far<nint>, @string, MarkerΔshapeDyn<Far<nint>, @string>>(f, (@string)"s"), Conv<Near<nint>, @string, MarkerΔshapeDyn<Near<nint>, @string>>(n, (@string)"s"));
    var (m, mm) = Make<Near<nint>, @string>((@string)"u");
    fmt.Println(m.Name(), len(mm), fmt.Sprintf("%T %T"u8, m, mm));
    fmt.Println(lib.NameOf<Own<nint>, nint, lib.MarkerΔshapeDyn<Own<nint>, nint>>(o, 1), lib.NameOf<Own<nint>, @string, lib.MarkerΔshapeDyn<Own<nint>, @string>>(o, (@string)"s"), lib.NameOf<Near<nint>, @string, lib.MarkerΔshapeDyn<Near<nint>, @string>>(n, (@string)"s"), lib.NameOf<lib.Box<nint>, nint, lib.MarkerΔshapeDyn<lib.Box<nint>, nint>>(new lib.Box<nint>(1), 1), lib.NameOf<lib.Box<nint>, @string, lib.MarkerΔshapeDyn<lib.Box<nint>, @string>>(new lib.Box<nint>(1), (@string)"s"), lib.NameOf<Plain, @string, lib.MarkerΔshapeDyn<Plain, @string>>(p, (@string)"s"));
    fmt.Println(lib.New<Own<nint>, nint, lib.MarkerΔshapeDyn<Own<nint>, nint>>(o, (nint)1).Say(), lib.New<Own<nint>, @string, lib.MarkerΔshapeDyn<Own<nint>, @string>>(o, (@string)"s").Say(), lib.New<lib.Box<nint>, @string, lib.MarkerΔshapeDyn<lib.Box<nint>, @string>>(new lib.Box<nint>(4), (@string)"s").Say(), new lib.Holder<Near<bool>, @string, lib.MarkerΔshapeDyn<Near<bool>, @string>>().Say());
    fmt.Printf("%T\n"u8, lib.New<Own<nint>, @string, lib.MarkerΔshapeDyn<Own<nint>, @string>>(o, (@string)"s").OrTypedNil());
    fmt.Println(NameOf<lib.Box<nint>, nint, libꓸBoxᴠMarkerΔshape<nint, nint>>(new lib.Box<nint>(5), 1), NameOf<lib.Box<nint>, @string, libꓸBoxᴠMarkerΔshape<nint, @string>>(new lib.Box<nint>(5), (@string)"s"));
    fmt.Println(Pair<Near<nint>, nint, @string, TwoΔshapeDyn<Near<nint>, nint, @string>>(n, 1, (@string)"s"), Pair<Near<nint>, @string, nint, TwoΔshapeDyn<Near<nint>, @string, nint>>(n, (@string)"s", 1), Pair<Far<nint>, nint, nint, TwoΔshapeOf<Far<nint>, nint, nint>>(f, 1, 1), Pair<Plain, nint, bool, TwoΔshapeOf<Plain, nint, bool>>(p, 1, true));
    var g = NameOf<Far<nint>, @string, MarkerΔshapeDyn<Far<nint>, @string>>;
    var h = NameOf<Far<nint>, nint, MarkerΔshapeOf<Far<nint>, nint>>;
    fmt.Println(g(f, "x"), h(f, 1));
    var c = new Count<nint>();
    fmt.Println(NameOf<Count<nint>, @string, MarkerΔshapeDyn<Count<nint>, @string>>(c, (@string)"s"), NameOf<Count<nint>, nint, MarkerΔshapeOf<Count<nint>, nint>>(c, 1), c.n);
}

} // end main_package
