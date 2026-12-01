namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Tally {
    public nint N;
}

public static void Set(this ref Tally t, @string s) { t.N += len(s); }
public static @string Get(this ref Tally t) { return fmt.Sprint("tally:", t.N); }

partial interface SetGetter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
    @string Get();
}

public static @string Direct<T, PTΔSetGetter>(ж<T> Ꮡv, @string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var v = ref Ꮡv.DerefOrNull();

    PTΔSetGetter.Set(v, s);
    var q = v;
    return PTΔSetGetter.Get(q);
}

partial struct Signal {
    internal channel<@string> ch;
}

public static void Set(this ref Signal s, @string x) { s.ch.ᐸꟷ("got "u8 + x); }
public static @string Get(this ref Signal s) { return "signal"; }

public static partial void StartSet<T, PTΔSetGetter>(ж<T> v, @string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    goǃ(v.Value.Set, s);
}

internal static void setVia<T, PTΔSetGetter>(ж<T> p, @string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{ PTΔSetGetter.Set(p, s); }

public static @string Inferred<T, PTΔSetGetter>(@string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    var p = Ꮡv;
    setVia<T, PTΔSetGetter>(Ꮡp, s);
    return PTΔSetGetter.Get(p);
}

public static (bool, bool, bool, @string) Compare<T, PTΔSetGetter>()
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    ref var w = ref heap<T>(out var Ꮡw);
    var q = Ꮡv;
    var r = Ꮡv;
    var other = Ꮡw;
    any x = (Ꮡq).OrTypedNilOf();
    var back = x._<PT>();
    PTΔSetGetter.Set(back, "abc");
    return (AreEqual(Ꮡq, Ꮡr), AreEqual(Ꮡq, Ꮡother), x != nil, PTΔSetGetter.Get(q));
}

public static @string Explicit<T, PTΔSetGetter>(nint n, ж<T> Ꮡp)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var p = ref Ꮡp.DerefOrNull();

    if (n == 0) {
        return PTΔSetGetter.Get(Ꮡp);
    }
    PTΔSetGetter.Set(Ꮡp, "x");
    return Explicit<T, PTΔSetGetter>(n - 1, p);
}

public static @string FromClosure<T, PTΔSetGetter>(nint n, ж<T> p)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    if (n == 0) {
        return PTΔSetGetter.Get(p);
    }
    PTΔSetGetter.Set(p, "y");
    [GoFunc("FromClosure[...].func1")] @string f() => FromClosure<T, PTΔSetGetter>(n - 1, p.Value);
    return f();
}

internal static void helpers() {
    ref var t = ref heap(new Tally(), out var Ꮡt);
    fmt.Println(Direct<Tally, TallyжSetGetterΔshape>(Ꮡt, "four"), t.N);
    ref var s = ref heap<Signal>(new Signal(ch: new channel<@string>(0)), out var Ꮡs);
    StartSet<Signal, SignalжSetGetterΔshape>(Ꮡs, "go");
    fmt.Println(ᐸꟷ(s.ch));
    fmt.Println(Inferred<Tally, TallyжSetGetterΔshape>("abcd"));
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = Compare<Tally, TallyжSetGetterΔshape>();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4);
    ref var e = ref heap(new Tally(), out var Ꮡe);
    ref var c = ref heap(new Tally(), out var Ꮡc);
    var evalᴛ1 = Explicit<Tally, TallyжSetGetterΔshape>(2, Ꮡe);
    var evalᴛ2 = FromClosure<Tally, TallyжSetGetterΔshape>(3, Ꮡc);
    fmt.Println(evalᴛ1, e.N, evalᴛ2, c.N);
}

} // end main_package
