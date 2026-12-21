namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Lesser<T> {
    bool Less(T _);
}

partial struct node<T> {
    internal nint n;
    internal T v;
}

internal static bool Less<T>(this ref node<T> a, ж<node<T>> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.n < b.n;
}

internal static partial T least<T>(T a, T b)
    where T : Lesser<T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (b.Less(a)) {
        return b;
    }
    return a;
}

partial struct tree<T>
    where T : Lesser<T>
{
    internal T root;
}

internal static partial T min⁔<T>(/*this*/ ref tree<T> t, T v)
    where T : Lesser<T>
{ return least(t.root, v); }

internal static (V, V) @in<V>(V a, V b) {
    var (x, y) = (Ꮡ(new node<V>(2, a.ΔCopy())), Ꮡ(new node<V>(1, b.ΔCopy())));
    var t = Ꮡ(new tree<nodeжLesser<V>>(x));
    ж<node<V>> m = t.min(y);
    return (((ж<node<V>>)(least<nodeжLesser<V>>(x, y))).v.ΔCopy(), m.v.ΔCopy());
}

internal static void selfNaming() {
    var (a, b) = (Ꮡ(new node<nint>(1, 5)), Ꮡ(new node<nint>(2, 6)));
    fmt.Println(((ж<node<nint>>)(least<nodeжLesser<nint>>(a, b))).v);
    var (c, d) = (Ꮡ(new node<@string>(3, "c")), Ꮡ(new node<@string>(2, "d")));
    fmt.Println(((ж<node<@string>>)(least<nodeжLesser<@string>>(c, d))).v);
    var t = Ꮡ(new tree<nodeжLesser<@string>>(c));
    ж<node<@string>> m = t.min(d);
    fmt.Println(m.v);
    fmt.Printf("%T %T\n"u8, t.OrTypedNil(), m.OrTypedNil());
    var (ᴛ1, ᴛ2) = @in<nint>(1, 2);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = @in((@string)"a", (@string)"b");
    fmt.Println(ᴛ3, ᴛ4);
}

} // end main_package
