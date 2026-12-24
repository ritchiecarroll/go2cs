namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct bay<E> {
    public E V;
    internal nint n;
}

partial struct twin<E> {
    public E V;
    internal nint n;
}

partial struct rack<E> {
    internal bay<E> s;
}

partial struct mark {
    internal array<nint> at = new(2);
    internal @string name;
}

internal static slice<bay<E>> wholeKept<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeSwapped<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    (var xᴛ1, var yᴛ1) = (y, x);
    x.AssignFrom(xᴛ1);
    y.AssignFrom(yᴛ1);
    return [o.ΔClone()];
}

internal static map<nint, bay<E>> wholeMapped<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    x.AssignFrom(y);
    return new map<nint, bay<E>>{[1] = o.ΔClone()};
}

internal static slice<E> wholeField<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.V.ΔCopy();
    x.AssignFrom(y);
    return [o.ΔCopy()];
}

internal static slice<bay<E>> wholeInner<E>(rack<E> x, bay<E> y) {
    x = x.ΔClone();

    var o = x.s.ΔClone();
    x.s.AssignFrom(y);
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeOuter<E>(rack<E> x, rack<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.s.ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone()];
}

internal static slice<E> wholeElement<E>(E a, E b) {
    var (x, y) = (array<E>([a.ΔCopy(), a.ΔCopy()]), array<E>([b.ΔCopy(), b.ΔCopy()]));
    var o = x[1].ΔCopy();
    x.Assign(y);
    return [o.ΔCopy()];
}

internal static slice<bay<E>> wholeElements<E>(bay<E> a, bay<E> b) {
    var x = array<bay<E>>([a.ΔClone(), a.ΔClone()]);
    var o = x[1].ΔClone();
    x[1].AssignFrom(b);
    return [o.ΔClone(), x[1].ΔClone()];
}

internal static slice<bay<E>> wholeVar<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    bay<E> o = x.ΔClone();
    bay<E> u = x.ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone(), u.ΔClone()];
}

internal static slice<bay<E>> wholeTwo<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    nint n = 1;
    x.AssignFrom(y);
    return slice<bay<E>>([o.ΔClone()]).slice(0, n);
}

internal static slice<bay<E>> wholeIf<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone(); if (y.n > 0) {
        x.AssignFrom(y);
        return [o.ΔClone()];
    }
    return default;
}

internal static slice<bay<E>> wholeLiteral<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var yʗ1 = y;
    return func([GoFunc("wholeLiteral[...].func1")] slice<bay<E>> () => {
        var o = x.ΔClone();
        x.AssignFrom(yʗ1);
        return slice<bay<E>>([o.ΔClone()]);
    })();
}

internal static slice<bay<E>> wholeRange<E>(bay<E> xΔ1, slice<bay<E>> ys) {
    xΔ1 = xΔ1.ΔClone();

    var o = xΔ1.ΔClone();
    foreach (var (_, vᴛ1) in range(ys)) {
        xΔ1.AssignFrom(vᴛ1);

    }
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeLookup<E>(bay<E> x, map<@string, bay<E>> m) {
    x = x.ΔClone();

    var o = x.ΔClone();
    (var xᴛ1, _) = m["k", builtin.GoZero<bay<E>, E>, ꟷ];
    x.AssignFrom(xᴛ1);
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeReceiver<E>(this bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone()];
}

internal static slice<E> wholeCore<E>(E x, E y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    var o = x.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref x, y);
    return [o.ΔCopy(), x.ΔCopy()];
}

internal static slice<twin<E>> wholeConverted<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = builtin.structcast<bay<E>, twin<E>>(x).ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeTwice<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = builtin.structcast<bay<E>, twin<E>>(x).ΔClone();
    var b = builtin.structcast<twin<E>, bay<E>>(o).ΔClone();
    o.AssignFrom(builtin.structcast<bay<E>, twin<E>>(y));
    return [b.ΔClone()];
}

internal static void wholeAssigns<E>(@string name, Func<E> a, Func<E> b) {
    [GoFunc("wholeAssigns[...].func1")] bay<E> s(Func<E> f) => new bay<E>(V: f(), n: 1);
    fmt.Println(name, "kept", wholeKept(s(a), s(b)), wholeSwapped(s(a), s(b)), wholeMapped(s(a), s(b)));
    fmt.Println(name, "part", wholeField(s(a), s(b)), wholeInner(new rack<E>(s(a)), s(b)), wholeOuter(new rack<E>(s(a)), new rack<E>(s(b))));
    fmt.Println(name, "element", wholeElement(a(), b()), wholeElements(s(a), s(b)));
    fmt.Println(name, "declared", wholeVar(s(a), s(b)), wholeTwo(s(a), s(b)), wholeIf(s(a), s(b)), wholeLiteral(s(a), s(b)));
    fmt.Println(name, "written", wholeRange(s(a), slice<bay<E>>([s(b)])), wholeLookup(s(a), new map<@string, bay<E>>{["k"] = s(b)}), s(a).wholeReceiver(s(b)));
    fmt.Println(name, "converted", wholeConverted(s(a), s(b)), wholeTwice(s(a), s(b)));
}

internal static void laterWrites() {
    wholeAssigns("array", [GoFunc("laterWrites.func1")] [return: GoSigDims("func()([2])")] array<nint> () => array<nint>([1, 2]), [GoFunc("laterWrites.func2")] [return: GoSigDims("func()([2])")] array<nint> () => array<nint>([8, 9]));
    wholeAssigns("struct", [GoFunc("laterWrites.func3")] mark () => new mark(array<nint>([1, 2]), "a"), [GoFunc("laterWrites.func4")] mark () => new mark(array<nint>([8, 9]), "b"));
    wholeAssigns("int", [GoFunc("laterWrites.func5")] nint () => 1, [GoFunc("laterWrites.func6")] nint () => 8);
    fmt.Println("core", (wholeCore(array<nint>([1, 2]), array<nint>([8, 9]))).OrTypedNil(2L));
}

} // end main_package
