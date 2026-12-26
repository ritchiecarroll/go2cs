namespace go;

using fmt = fmt_package;

partial class main_package {

internal delegate bool byKey<T>(T a, T b);

internal static ж<node> numbered(nint n) { return Ꮡ(new node(n: n)); }
internal static ж<node> seventh() { return numbered(7); }

internal static partial bool madeBefore<T, TΔLesser>(Func<T> made, T v)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    v = v.ΔCopy();

    return TΔLesser.Less(made(), v);
}

internal static partial void visit<T, TΔLesser>(Action<T> f, T a, T b)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (TΔLesser.Less(a, b)) {
        f(a);
    }
    f(b);
}

internal static partial T pick<T, TΔLesser>(byKey<T> less, T a, T b)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (less(a, b) != TΔLesser.Less(a, b)) {
        return a;
    }
    return b;
}

internal static Func<T> always<T>(T v) {
    v = v.ΔCopy();

    return [GoFunc("always[...].func1")] () => v.ΔCopy();
}

internal static T /*low*/ lowest<T, TΔLesser>(params variadic<Func<T>> makersʗp)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    T low = builtin.GoZero<T>();
    var makers = makersʗp.sslice();

    foreach (var (i, made) in range(makers)) {
        var v = made(); if (i == 0 || TΔLesser.Less(v, low)) {
            low = v;
        }
    }
    return low;
}

internal static partial void lower<T, TΔLesser>(ж<T> Ꮡp, T v)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    v = v.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    if (TΔLesser.Less(v, p)) {
        global::go.golib.GoValueAssign.CopyInto(ref p, v);
    }
}

internal static void funcs() {
    fmt.Println(madeBefore<ж<node>, nodeжLesserΔshape>([GoFunc("funcs.func1")] ж<node> () => numbered(1), numbered(2)), madeBefore<ж<node>, nodeжLesserΔshape>(seventh, numbered(2)));
    var before = madeBefore<ж<node>, nodeжLesserΔshape>;
    fmt.Println(before([GoFunc("funcs.func2")] () => numbered(3), numbered(2)), before(seventh, numbered(9)));

    nint total = 0;
    visit<ж<node>, nodeжLesserΔshape>([GoFunc("funcs.func3")] (ж<node> v) => {
        total += v.n;
        v.n++;
    }, numbered(1), numbered(2));
    var visitor = visit<ж<node>, nodeжLesserΔshape>;
    visitor([GoFunc("funcs.func4")] (ж<node> v) => {
        total += 10 * v.n;
    }, numbered(1), numbered(2));
    fmt.Println(total);

    ref var a = ref heap<ж<node>>(out var Ꮡa);
    a = numbered(4);
    ref var b = ref heap<ж<node>>(out var Ꮡb);
    b = numbered(5);
    fmt.Println(pick<ж<node>, nodeжLesserΔshape>([GoFunc("funcs.func5")] (ж<node> x, ж<node> y) => x.n > y.n, a, b) == a, pick<ж<node>, nodeжLesserΔshape>(new byKey<ж<node>>(((Func<ж<node>, ж<node>, bool>)(main_package.Less))), a, b) == b);
    fmt.Println(always(a)() == a, always<ж<node>>(b)() == b, lowest<ж<node>, nodeжLesserΔshape>(seventh, [GoFunc("funcs.func6")] ж<node> () => Ꮡb.ValueSlot, always(a)) == a);

    lower<ж<node>, nodeжLesserΔshape>(Ꮡb, a);
    var set = lower<ж<node>, nodeжLesserΔshape>;
    set(Ꮡa, numbered(0));
    fmt.Println(a.n, b.n);

    var sorter = sortAll<ж<node>, nodeжLesserΔshape>;
    var kept = global::go.golib.GoFuncValue.Of<Func<ж<node>, ж<node>, slice<ж<node>>>>("SelfConstraintStorage.keep[*SelfConstraintStorage.node]", [GoWrapper("keep[...]")] (ж<node> ᴛ0, ж<node> ᴛ1) => keep<ж<node>>(ᴛ0, ᴛ1));
    Funcꓸꓸꓸ<ж<node>, ж<node>, ж<node>> minimum = last<ж<node>, nodeжLesserΔshape>;
    var s = kept(numbered(2), numbered(1));
    sorter(s);
    var evalᴛ1 = minimum(s[0], s.ꓸꓸꓸ);
    fmt.Println(s[0].n, s[1].n, evalᴛ1 == s[1]);
}

} // end main_package
