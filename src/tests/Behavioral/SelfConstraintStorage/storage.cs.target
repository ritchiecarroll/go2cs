namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Lesser<T> {
    bool Less(T _);
}

partial struct node {
    internal nint n;
}

internal static bool Less(this ref node a, ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.n < b.n;
}

partial struct tree<T, TΔLesser>
    where TΔLesser : struct, LesserΔshape<T, T>
{
    internal T root;
    internal slice<T> kids;
}

internal static partial T min⁔<T, TΔLesser>(/*this*/ ref tree<T, TΔLesser> t, T v)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    v = v.ΔCopy();

    if (TΔLesser.Less(v, t.root)) {
        return v;
    }
    return t.root.ΔCopy();
}

internal static (T, T) both⁔<T, TΔLesser>(/*this*/ ref tree<T, TΔLesser> t)
    where TΔLesser : struct, LesserΔshape<T, T>
{ return (t.root.ΔCopy(), t.root.ΔCopy()); }

partial struct pair<T> {
    internal T a, b;
}

internal static pair<T> mk<T, TΔLesser>(T a, T b)
    where TΔLesser : struct, LesserΔshape<T, T>
{ return new pair<T>(a.ΔCopy(), b.ΔCopy()); }

internal static void storage() {
    var (a, b) = (Ꮡ(new node(1)), Ꮡ(new node(2)));
    var t = Ꮡ(new tree<ж<node>, nodeжLesserΔshape>(root: a, kids: [a, b]));
    fmt.Println(t.min(b).n, t.root.n, t.kids[1].n);
    var x = t.root;
    x.n = 5;
    var (y, z) = t.both();
    y.n += z.n;
    var evalᴛ1 = x == a;
    var evalᴛ2 = t.root == a;
    var evalᴛ3 = t.min(b);
    fmt.Println(a.n, evalᴛ1, evalᴛ2, evalᴛ3 != nil);
    foreach (var (_, k) in range(t.kids)) {
        k.n++;
        var evalᴛ4 = k.Less(b);
        fmt.Println(k.n, evalᴛ4);
    }
    var p = mk<ж<node>, nodeжLesserΔshape>(a, b);
    p.a.n = 7;
    fmt.Println(a.n, p.b.n, p.a.Value);
    ж<node> q = p.a;
    q.n++;
    var ks = t.kids;
    ks[0] = b;
    fmt.Println(q.n, t.kids[0].n, len(ks));
    var evalᴛ5 = t.min(b);
    fmt.Printf("%T %v\n"u8, t.root.OrTypedNil(), evalᴛ5 == b);
    var w = t.root.Value;
    w.n = 9;
    var evalᴛ6 = t.root.Less(b);
    fmt.Println(w, a.n, evalᴛ6);
}

} // end main_package
