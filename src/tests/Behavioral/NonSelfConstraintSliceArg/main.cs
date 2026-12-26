namespace go;

using fmt = fmt_package;
using slices = slices_package;
using strings = strings_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface Named {
    @string Name();
}

partial struct item {
    internal @string n;
}

internal static @string Name(this ref item i) { return i.n; }

internal static nint compareItems(ж<item> Ꮡa, ж<item> Ꮡb) {
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    return strings.Compare(a.n, b.n);
}

internal static slice<ж<item>> wrap(params ꓸꓸꓸstring nsʗp) {
    var ns = nsʗp.sslice();

    var @out = new slice<ж<item>>(len(ns));
    foreach (var (i, vᴛ1) in range(ns)) {
        ref var n = ref heap(new @string(), out var Ꮡn);
        n = vᴛ1;

        @out[i] = Ꮡ(new item(n));
    }
    return @out;
}

internal static @string join<T>(slice<T> xs, Func<T, T, nint> cmp)
    where T : Named
{
    return strings.Join(sortedNames(xs, cmp), ",");
}

internal static slice<@string> sortedNames<T>(slice<T> xs, Func<T, T, nint> cmp)
    where T : Named
{
    var ys = slices.Clone<slice<T>, T>(xs);
    slices.SortFunc(ys, cmp);
    var names = new slice<@string>(len(ys));
    foreach (var (i, y) in range(ys)) {
        names[i] = y.Name();
    }
    return names;
}

internal static (T, bool) find<T, TΔNamed>(slice<T> xs, @string name)
    where TΔNamed : struct, NamedΔshape<T>
{
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (TΔNamed.Name(x) == name) {
            return (x, true);
        }
    }
    T zero = builtin.GoZero<T>();
    return (zero, false);
}

internal static partial T firstOr<T>(slice<T> xs, Func<T> fallback) {
    if (len(xs) == 0) {
        return fallback();
    }
    return xs[0].ΔCopy();
}

internal static nint countLike<T>(slice<T> xs, T like)
    where T : Named
{
    like = like.ΔCopy();

    nint n = 0;
    foreach (var (_, x) in range(xs)) {
        if (x.Name() == like.Name()) {
            n++;
        }
    }
    return n;
}

partial interface mover {
    void Move(nint _);
}

internal static void Move(this ref item i, nint d) {
    var evalᴛ1 = strings.Repeat("+", d);
    i.n += evalᴛ1;
}

partial struct step {
    internal ж<nint> at;
}

internal static void Move(this step s, nint d) { s.at.Value += d; }

internal static void reverse<M, MΔmover>(slice<M> ms)
    where MΔmover : struct, moverΔshape<M>
{
    for ((nint i, nint j) = (0, len(ms) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        global::go.golib.GoValueAssign.Swap(ref ms[i], ref ms[j]);
    }
    foreach (var (i, m) in range(ms)) {
        MΔmover.Move(m, i);
    }
}

internal static slice<M> reversed<M, MΔmover>(params variadic<M> msʗp)
    where MΔmover : struct, moverΔshape<M>
{
    var ms = msʗp.slice();

    reverse<M, MΔmover>(ms);
    return ms;
}

internal static partial void store<M, MΔmover>(slice<M> ms, M m)
    where MΔmover : struct, moverΔshape<M>
{
    global::go.golib.GoValueAssign.CopyInto(ref ms[0], m);
    MΔmover.Move(ms[1], 1);
}

internal static void main() {
    var items = wrap("b", "a");

    fmt.Println("join:", join<itemжNamedᴾ>(builtin.widen<ж<item>, itemжNamedᴾ>(items, elemᴛ0 => new itemжNamedᴾ(elemᴛ0)), (Δp0, Δp1) => compareItems(Δp0, Δp1)), len(items), items[0].n);

    fmt.Println("literal:", join<itemжNamedᴾ>(builtin.widen<ж<item>, itemжNamedᴾ>(items, elemᴛ0 => new itemжNamedᴾ(elemᴛ0)), [GoFunc("main.func1")] (itemжNamedᴾ aΔp, itemжNamedᴾ bΔp) => {
        var a = (ж<item>)aΔp;
        var b = (ж<item>)bΔp;
        return strings.Compare(b.n, a.n);
    }));

    var (got, ok) = find<ж<item>, itemжNamedΔshape>(items, "a");
    fmt.Println("find:", ok, got == items[1]);
    got.n = "a2";
    fmt.Println("write-through:", items[1].n);
    (var missing, ok) = find<ж<item>, itemжNamedΔshape>(items, "zz");
    fmt.Println("missing:", ok, missing == nil);

    var spare = Ꮡ(new item("spare"));
    var spareʗ1 = spare;

    var spareʗ2 = spare;
    fmt.Println("firstOr:", firstOr(items, [GoFunc("main.func2")] ж<item> () => spareʗ1) == items[0], firstOr(default, [GoFunc("main.func3")] ж<item> () => spareʗ2) == spare);

    fmt.Println("countLike:", countLike<itemжNamedᴾ>(builtin.widen<ж<item>, itemжNamedᴾ>(items, elemᴛ0 => new itemжNamedᴾ(elemᴛ0)), Ꮡ(new item("b"))), countLike<itemжNamedᴾ>(builtin.widen<ж<item>, itemжNamedᴾ>(wrap("b", "c", "b"), elemᴛ0 => new itemжNamedᴾ(elemᴛ0)), items[0]));
    stored();
}

internal static partial void stored() {
    var (a, b, c) = (Ꮡ(new item("a")), Ꮡ(new item("b")), Ꮡ(new item("c")));
    var xs = slice<ж<item>>([a, b, c]);
    reverse<ж<item>, itemжmoverΔshape>(xs);
    fmt.Println("reverse:", xs[0] == c, xs[1] == b, xs[2] == a, a.n, b.n, c.n);
    reverse<ж<item>, itemжmoverΔshape>(xs[1..]);
    fmt.Println("part:", xs[0] == c, xs[1] == a, xs[2] == b, a.n, b.n, c.n);
    var ys = reversed<ж<item>, itemжmoverΔshape>(xs.ꓸꓸꓸ);
    fmt.Println("spread:", Ꮡelem(ys, 0) == Ꮡelem(xs, 0), xs[0] == b, xs[2] == c);
    store<ж<item>, itemжmoverΔshape>(xs, c);
    fmt.Println("store:", xs[0] == c, xs[1].n);
    var f = reverse<ж<item>, itemжmoverΔshape>;
    f(xs);
    fmt.Println("value:", xs[0] == c, xs[1] == a, xs[2] == c, c.n);
    reverse<ж<item>, itemжmoverΔshape>(default);
    ref var i = ref heap<nint>(out var Ꮡi);
    i = 1;
    ref var j = ref heap<nint>(out var Ꮡj);
    j = 2;
    var steps = slice<step>([new(Ꮡi), new(Ꮡj)]);
    reverse<step, moverΔshapeOf<step>>(steps);
    fmt.Println("struct:", steps[0].at == Ꮡj, steps[1].at == Ꮡi, i, j);
}

} // end main_package
