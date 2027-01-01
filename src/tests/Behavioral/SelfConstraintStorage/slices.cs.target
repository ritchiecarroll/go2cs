namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial T minOf<T, TΔLesser>(slice<T> s)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    var m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(s[1..])) {
        var v = vᴛ1.ΔCopy();

        if (TΔLesser.Less(v, m)) {
            m = v;
        }
    }
    return m;
}

internal static partial void sortAll<T, TΔLesser>(slice<T> s)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    foreach (var i in range(len(s))) {
        for (nint j = i; j > 0 && TΔLesser.Less(s[j], s[j - 1]); j--) {
            swap(ref s[j], ref s[j - 1]);
        }
    }
}

internal static slice<T> keep<T>(T a, T b) { return [a, b]; }

internal static partial void each<T>(slice<T> s, Action<T> f) {
    foreach (var (_, v) in range(s)) {
        f(v);
    }
}

internal static partial T last<T, TΔLesser>(T first, params variadic<T> restʗp)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    var rest = restʗp.sslice();
    first = first.ΔCopy();

    foreach (var (_, vᴛ1) in range(rest)) {
        var v = vᴛ1.ΔCopy();

        if (TΔLesser.Less(first, v)) {
            first = v;
        }
    }
    return first;
}

partial struct num /*num:nint*/;

internal static bool Less(this num a, num b) { return a < b; }

internal static void overSlices() {
    var s = slice<ж<node>>([Ꮡ(new node(3)), Ꮡ(new node(1)), Ꮡ(new node(2))]);
    fmt.Println(minOf<ж<node>, nodeжLesserΔshape>(s).n);
    sortAll<ж<node>, nodeжLesserΔshape>(s);
    fmt.Println(s[0].n, s[1].n, s[2].n);
    var k = keep(s[0], s[1]);
    fmt.Println(len(k), k[1].n);
    each(s, [GoFunc("overSlices.func1")] (ж<node> p) => {
        fmt.Println(p.n);
    });
    var m = slice<num>([3, 1, 2]);
    sortAll<num, LesserΔshapeOf<num, num>>(m);
    fmt.Println(minOf<num, LesserΔshapeOf<num, num>>(m), m);
    fmt.Println(last<ж<node>, nodeжLesserΔshape>(s[0], s.ꓸꓸꓸ) == s[2], last<num, LesserΔshapeOf<num, num>>((num)2, (num)5, (num)4));
}

} // end main_package
