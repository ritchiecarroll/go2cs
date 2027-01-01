namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct cell {
    internal nint n;
    internal F f;
    internal error err;
    internal ж<cell> next;
}

internal static nint row;
internal static @string name;
internal static ж<cell> here;
internal static slice<nint> cells;
internal static slice<@string> trace;

internal static nint mark(@string s, nint i) {
    trace = append(trace, s);
    return i;
}

internal static ж<cell> of(ж<cell> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var evalᴛ1 = fmt.Sprint("of", p.n);
    trace = append(trace, evalᴛ1);
    return Ꮡp;
}

internal static void start() {
    (row, name, trace) = (0, "a", default);
    here = Ꮡ(new cell(n: 1, next: Ꮡ(new cell(n: 2))));
    cells = new slice<nint>(3);
}
internal static (nint, nint) moves(nint n) {
    trace = append(trace, (@string)"moves");
    (row, name, here, cells) = (row + 1, name + "b", here.next, new slice<nint>(4));
    return (n, n + 1);
}
internal static (Func<nint>, ж<stringer>, nint) movesFunc(nint n) {
    ref var a = ref heap<nint>(out var Ꮡa);
    (a, _) = moves(n);
    var aʗ1 = a;
    return ([GoFunc("movesFunc.func1")] () => aʗ1, Ꮡ(new stringer(a)), a);
}

internal static partial void targetCalls() {
    start();
    var old = cells;
    ref var first = ref heap<ж<cell>>(out var Ꮡfirst);
    first = here;
    var (ᴛ1, ᴛ2) = moves(1);
    (cells[row], cells[2]) = (ᴛ1, ᴛ2);
    fmt.Println(old, cells, row);

    here = first;
    var (ᴛ3, ᴛ4) = func([GoFunc("targetCalls.func1")] (nint, ж<cell>) () => {
        here = Ꮡfirst.ValueSlot.next;
        return (7, default);
    })();
    (here.n, here.next) = (ᴛ3, ᴛ4);
    fmt.Println(first.n, first.next != nil, here.n, here.next == nil);

    start();
    first = here;
    ref var fs = ref heap(new array<F>(4), out var Ꮡfs);
    var strs = new map<@string, fmt.Stringer>{};
    var (ᴛ5, ᴛ6, ᴛ7) = movesFunc(10);
    (fs[row], strs[name], here.n) = ((ᴛ5 is {} fnᴛ1 ? new F(fnᴛ1) : null), new stringerжStringer(ᴛ6), ᴛ7);
    fmt.Println(vals(fs[..]), len(strs), strs["ab"], first.n, here.n);

    start();
    first = here;
    fs.Assign(new F[]{}.array(4));
    var evalᴛ1 = of(here);
    var evalᴛ2 = mark("k", 3);
    var evalᴛ3 = fmt.Sprint(name, evalᴛ2);

    var (ᴛ8, ᴛ9, ᴛ10) = func([GoFunc("targetCalls.func2")] (Func<nint>, ж<stringer>, Func<nint>) () => {
        var (f, sΔ1, _) = movesFunc(20);
        return (f, sΔ1, f);
    })();
    (evalᴛ1.f, strs[evalᴛ3], fs[row]) = ((ᴛ8 is {} fnᴛ2 ? new F(fnᴛ2) : null), new stringerжStringer(ᴛ9), (ᴛ10 is {} fnᴛ3 ? new F(fnᴛ3) : null));
    var evalᴛ4 = val((first.f is {} fnᴛ4 ? new Func<nint>(fnᴛ4) : null));
    var evalᴛ5 = here.f == nil;
    var evalᴛ6 = fs[..];
    var evalᴛ7 = vals(evalᴛ6);
    fmt.Println(evalᴛ4, evalᴛ5, strs["a3"], evalᴛ7, trace);

    start();
    F g = default;
    fmt.Stringer s = default;
    var (ᴛ11, ᴛ12, ᴛ13) = movesFunc(30);
    (g, s, cells[row]) = ((ᴛ11 is {} fnᴛ5 ? new F(fnᴛ5) : null), new stringerжStringer(ᴛ12), ᴛ13);
    fmt.Println(val((g is {} fnᴛ6 ? new Func<nint>(fnᴛ6) : null)), s, cells);

    start();
    nint n = default;
    var evalᴛ8 = mark("at", row);

    var (ᴛ14, ᴛ15) = moves(40);
    (n, cells[evalᴛ8]) = (ᴛ14, ᴛ15);
    fmt.Println(n, cells, trace);

    start();
    nint i = 0;
    [GoFunc("targetCalls.func3")] (nint, bool) next() {
        i++;
        return (i * 10, true);
    }
    var (a, oks) = (new slice<nint>(3), new slice<bool>(3));
    var (ᴛ16, ᴛ17) = next();
    (a[i], oks[i]) = (ᴛ16, ᴛ17);
    var (ᴛ18, ᴛ19) = next();
    for ((a[i], oks[2]) = (ᴛ18, ᴛ19); i < 2; ) {
        var (ᴛ20, ᴛ21) = next();
        (a[i], oks[0]) = (ᴛ20, ᴛ21);
    }
    fmt.Println(a, oks, i);

    var c = new channel<nint>(1);
    c.ᐸꟷ(5);
    (a[ᐸꟷ(c) - 4], c) = func([GoFunc("targetCalls.func4")] (nint, channel<nint>) () => {
        trace = append(trace, (@string)"fn");
        return (6, default);
    })();
    fmt.Println(a, c == nil, trace);

    start();
    func([GoFunc("targetCalls.func5")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("targetCalls.func5.1")] () => {
            fmt.Println(recover() != nil, trace);
        }, ref ᒐ);
        var evalᴛ9 = mark("far", 9);

        var (ᴛ22, ᴛ23) = fn(1);
        (Ꮡfs.Value[evalᴛ9], row) = ((ᴛ22 is {} fnᴛ7 ? new F(fnᴛ7) : null), ᴛ23);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("targetCalls.func6")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("targetCalls.func6.1")] () => {
            fmt.Println(recover() != nil, trace);
        }, ref ᒐ);
        here = default;
        cells = new slice<nint>(4);
        (of(Ꮡ(new cell())).next.err, row) = (default, 1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("targetCalls.func7")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("targetCalls.func7.1")] () => {
            fmt.Println(recover() != nil, row, len(cells));
        }, ref ᒐ);
        var (ᴛ24, ᴛ25) = moves(50);
        (cells[row + 3], row) = (ᴛ24, ᴛ25);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
