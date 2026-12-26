namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

public delegate nint F();

partial struct S {
    internal F f;
    internal nint n;
    internal ж<S> next;
}

partial struct E {
    /*embed*/ public S S;
}

internal static ж<S> held = Ꮡ(new S(next: Ꮡ(new S())));

partial struct stringer {
    internal nint n;
}

internal static @string String(this ref stringer s) { return fmt.Sprint("str ", s.n); }

internal static (Func<nint>, nint) fn(nint n) {
    fmt.Print("fn ");
    return ([GoFunc("fn.func1")] () => n, 1);
}

internal static (F, nint) def(nint n) { return ([GoFunc("def.func1")] () => n, 1); }
internal static (Func<nint>, ж<S>) fnS(nint n, ж<S> s) { return ([GoFunc("fnS.func1")] () => n, s); }
internal static (Func<nint>, Func<nint>) pair() { return ([GoFunc("pair.func1")] () => 21, [GoFunc("pair.func2")] () => 22); }
internal static (Func<nint>, ж<stringer>, error) mixed(nint n) {
    return ([GoFunc("mixed.func1")] () => n, Ꮡ(new stringer(n)), errors.New("mixed"));
}
internal static (Func<nint>, nint) replace(nint n) {
    held = Ꮡ(new S(next: Ꮡ(new S())));
    return ([GoFunc("replace.func1")] () => n, 1);
}
internal static (Func<nint>, Func<nint>) replaceBoth() {
    held = Ꮡ(new S(next: Ꮡ(new S())));
    return pair();
}

internal static (ж<stringer>, nint) named(nint n) {
    fmt.Print("named ");
    return (Ꮡ(new stringer(n)), 1);
}

internal static nint at(@string s, nint i) {
    fmt.Print(s, " ");
    return i;
}

internal static ж<S> get(ж<S> s) {
    fmt.Print("get ");
    return s;
}

internal static partial nint val(Func<nint> f) {
    if (f == nil) {
        return -1;
    }
    return f();
}

internal static slice<nint> /*r*/ vals(slice<F> fs) {
    slice<nint> r = default;

    foreach (var (_, f) in range(fs)) {
        r = append(r, val((f is {} fnᴛ1 ? new Func<nint>(fnᴛ1) : null)));
    }
    return r;
}

internal static void main() {
    var f = new slice<F>(3);
    nint i = 0;
    var (ᴛ1, ᴛ2) = fn(4);
    (f[i], i) = ((ᴛ1 is {} fnᴛ1 ? new F(fnᴛ1) : null), ᴛ2);
    fmt.Println(vals(f), i);

    var u = new slice<Func<nint>>(2);
    i = 0;
    var (ᴛ3, ᴛ4) = def(5);
    (u[i], i) = ((ᴛ3 is {} fnᴛ2 ? new Func<nint>(fnᴛ2) : null), ᴛ4);
    fmt.Println(val(u[0]), val(u[1]), i);

    var m = new map<nint, F>{};
    i = 0;
    var (ᴛ5, ᴛ6) = fn(6);
    (m[i], i) = ((ᴛ5 is {} fnᴛ3 ? new F(fnᴛ3) : null), ᴛ6);
    fmt.Println(val(((m[0]) is {} fnᴛ4 ? new Func<nint>(fnᴛ4) : null)), val(((m[1]) is {} fnᴛ5 ? new Func<nint>(fnᴛ5) : null)), len(m), i);

    var s = Ꮡ(new S(next: Ꮡ(new S())));
    var p = s;
    var (ᴛ7, ᴛ8) = fnS(7, s.next);
    (p.f, p) = ((ᴛ7 is {} fnᴛ6 ? new F(fnᴛ6) : null), ᴛ8);
    fmt.Println(val((s.f is {} fnᴛ7 ? new Func<nint>(fnᴛ7) : null)), val((s.next.f is {} fnᴛ8 ? new Func<nint>(fnᴛ8) : null)), p == s.next);

    s.next.next = Ꮡ(new S());
    var (ᴛ9, ᴛ10) = func([GoFunc("main.func1")] (ж<S>, Func<nint>) () => {
        return (Ꮡ(new S(n: 1)), [GoFunc("main.func1.1")] () => 8);
    })();
    (s.next, s.next.f) = (ᴛ9, (ᴛ10 is {} fnᴛ9 ? new F(fnᴛ9) : null));
    var evalᴛ1 = val((s.next.f is {} fnᴛ10 ? new Func<nint>(fnᴛ10) : null));
    var evalᴛ2 = val((p.f is {} fnᴛ11 ? new Func<nint>(fnᴛ11) : null));
    fmt.Println(s.next.n, evalᴛ1, evalᴛ2);

    var evalᴛ3 = at("a", 2);

    var (ᴛ11, ᴛ12) = fn(9);
    (f[evalᴛ3], i) = ((ᴛ11 is {} fnᴛ12 ? new F(fnᴛ12) : null), ᴛ12);
    fmt.Println(vals(f), i);
    var evalᴛ4 = get(s);

    var (ᴛ13, ᴛ14) = fn(10);
    (evalᴛ4.f, i) = ((ᴛ13 is {} fnᴛ13 ? new F(fnᴛ13) : null), ᴛ14);
    fmt.Println(val((s.f is {} fnᴛ14 ? new Func<nint>(fnᴛ14) : null)));
    var evalᴛ5 = at("b", 2);
    var evalᴛ6 = at("c", 3);

    var (ᴛ15, ᴛ16) = pair();
    (m[evalᴛ5], m[evalᴛ6]) = ((ᴛ15 is {} fnᴛ15 ? new F(fnᴛ15) : null), (ᴛ16 is {} fnᴛ16 ? new F(fnᴛ16) : null));
    fmt.Println(val(((m[2]) is {} fnᴛ17 ? new Func<nint>(fnᴛ17) : null)), val(((m[3]) is {} fnᴛ18 ? new Func<nint>(fnᴛ18) : null)));

    var (ᴛ17, ᴛ18) = fn(11);
    (s.f, s.n) = ((ᴛ17 is {} fnᴛ19 ? new F(fnᴛ19) : null), ᴛ18);
    fmt.Println(val((s.f is {} fnᴛ20 ? new Func<nint>(fnᴛ20) : null)), s.n);
    (_, s.n) = fn(12);
    var old = held;
    var (ᴛ19, ᴛ20) = replace(12);
    (held.f, held.n) = ((ᴛ19 is {} fnᴛ21 ? new F(fnᴛ21) : null), ᴛ20);
    var evalᴛ7 = val((held.f is {} fnᴛ22 ? new Func<nint>(fnᴛ22) : null));
    var evalᴛ8 = val((old.f is {} fnᴛ23 ? new Func<nint>(fnᴛ23) : null));
    fmt.Println(evalᴛ7, held.n, evalᴛ8, old.n);
    var (ᴛ21, ᴛ22) = replaceBoth();
    (held.f, held.next.f) = ((ᴛ21 is {} fnᴛ24 ? new F(fnᴛ24) : null), (ᴛ22 is {} fnᴛ25 ? new F(fnᴛ25) : null));
    fmt.Println(val((held.f is {} fnᴛ26 ? new Func<nint>(fnᴛ26) : null)), val((held.next.f is {} fnᴛ27 ? new Func<nint>(fnᴛ27) : null)), val((old.f is {} fnᴛ28 ? new Func<nint>(fnᴛ28) : null)));
    var e = new E();
    var (ᴛ23, ᴛ24) = fn(13);
    (e.f, e.n) = ((ᴛ23 is {} fnᴛ29 ? new F(fnᴛ29) : null), ᴛ24);
    fmt.Println(val((e.f is {} fnᴛ30 ? new Func<nint>(fnᴛ30) : null)), e.n, s.n);

    F g = default;
    (var gᴛ1, i) = fn(14);
    g = (gᴛ1 is {} fnᴛ31 ? new F(fnᴛ31) : null);
    fmt.Println(val((g is {} fnᴛ32 ? new Func<nint>(fnᴛ32) : null)), i);
    var pf = Ꮡ(f, 0);
    var fʗ1 = f;

    var (ᴛ25, ᴛ26) = func([GoFunc("main.func2")] (Func<nint>, ж<F>) () => {
        return ([GoFunc("main.func2.1")] () => 15, Ꮡ(fʗ1, 1));
    })();
    (pf.ValueSlot, pf) = ((ᴛ25 is {} fnᴛ33 ? new F(fnᴛ33) : null), ᴛ26);
    fmt.Println(vals(f), pf == Ꮡ(f, 1));

    fmt.Stringer str = default;
    error err = default;
    i = 1;
    var (ᴛ27, ᴛ28, ᴛ29) = mixed(16);
    (f[i], str, err) = ((ᴛ27 is {} fnᴛ34 ? new F(fnᴛ34) : null), new stringerжStringer(ᴛ28), ᴛ29);
    fmt.Println(vals(f), str, err);
    var strs = new map<@string, fmt.Stringer>{};
    var (ᴛ30, ᴛ31, ᴛ32) = mixed(17);
    (f[0], strs["x"], err) = ((ᴛ30 is {} fnᴛ35 ? new F(fnᴛ35) : null), new stringerжStringer(ᴛ31), ᴛ32);
    fmt.Println(vals(f), strs["x"], err);

    var src = new map<@string, Func<nint>>{["k"] = [GoFunc("main.func3")] () => 18};
    var oks = new bool[]{}.array(2);
    i = 0;
    var (ᴛ33, ᴛ34) = src["k", ꟷ];
    (f[i], oks[i]) = ((ᴛ33 is {} fnᴛ36 ? new F(fnᴛ36) : null), ᴛ34);
    fmt.Println(vals(f), oks.Clone());
    var c = new channel<Func<nint>>(1);
    c.ᐸꟷ([GoFunc("main.func4")] () => 19);
    var (ᴛ35, ᴛ36) = ᐸꟷ(c, ꟷ);
    (f[i + 1], oks[i + 1]) = ((ᴛ35 is {} fnᴛ37 ? new F(fnᴛ37) : null), ᴛ36);
    fmt.Println(vals(f), oks.Clone());

    any x = [GoFunc("main.func5")] nint () => 20;
    var (ᴛ37, ᴛ38) = x._ᶠ<Func<nint>>(ᐧ);
    (f[2], oks[0]) = ((ᴛ37 is {} fnᴛ38 ? new F(fnᴛ38) : null), ᴛ38);
    fmt.Println(vals(f), oks.Clone());
    var (ᴛ39, ᴛ40) = src["none", ꟷ];
    (f[2], oks[0]) = ((ᴛ39 is {} fnᴛ39 ? new F(fnᴛ39) : null), ᴛ40);
    fmt.Println(vals(f), oks.Clone(), f[2] == nil);

    i = 0;
    var (ᴛ41, ᴛ42) = fn(23);
    for ((f[i], i) = ((ᴛ41 is {} fnᴛ40 ? new F(fnᴛ40) : null), ᴛ42); i < 3; ) {
        fmt.Println(vals(f), i);
        var (ᴛ43, ᴛ44) = def3(i);
        (f[i], i) = ((ᴛ43 is {} fnᴛ41 ? new F(fnᴛ41) : null), ᴛ44);
    }
    fmt.Println(vals(f), i);

    func([GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func6.1")] () => {
            fmt.Println(recover() != nil, i);
        }, ref ᒐ);
        ж<S> none = default;
        var (ᴛ45, ᴛ46) = fn(24);
        (none.f, i) = ((ᴛ45 is {} fnᴛ42 ? new F(fnᴛ42) : null), ᴛ46);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var (ᴛ47, ᴛ48, ᴛ49) = store<slice<@string>, @string>([GoFunc("main.func7")] (slice<@string>, nint) () => (slice<@string>(["a"]), 1));
    fmt.Println(ᴛ47, ᴛ48, ᴛ49);

    var (ᴛ50, ᴛ51, ᴛ52) = storeCore<names, @string>([GoFunc("main.func8")] () => (slice<@string>(["a", "b"]), 1));
    fmt.Println(ᴛ50, ᴛ51, ᴛ52);

    var (ᴛ53, ᴛ54, ᴛ55) = storeMap<ages, @string, nint>([GoFunc("main.func9")] (ages, bool) () => (new ages(new map<@string, nint>{["a"] = 1}), true));
    fmt.Println(ᴛ53, ᴛ54, ᴛ55);

    var (ᴛ56, ᴛ57) = storeField([GoFunc("main.func10")] (names, ж<box<@string>>) () => (new names(new @string[]{"c"}.slice()), Ꮡ(new box<@string>())));
    fmt.Println(ᴛ56, ᴛ57);
    var (ᴛ58, ᴛ59) = src["k", ꟷ];
    (f[i - 3], oks[1]) = ((ᴛ58 is {} fnᴛ43 ? new F(fnᴛ43) : null), ᴛ59); if (oks[1]) {
        fmt.Println("if", vals(f));
    } else {
        var (ᴛ60, ᴛ61) = fn(25);
        (f[1], i) = ((ᴛ60 is {} fnᴛ44 ? new F(fnᴛ44) : null), ᴛ61); if (i == 1) {
            fmt.Println("else");
        }
    }
    var (ᴛ62, ᴛ63) = fn(26);
    (f[1], i) = ((ᴛ62 is {} fnᴛ45 ? new F(fnᴛ45) : null), ᴛ63);
    switch (i) {
    case 1: {
        fmt.Println("switch", vals(f), i);
        break;
    }}

    var evalᴛ9 = at("d", 1);
    var evalᴛ10 = fmt.Sprint(evalᴛ9);

    var (ᴛ64, ᴛ65) = named(27);
    (strs[evalᴛ10], i) = (new stringerжStringer(ᴛ64), ᴛ65);
    fmt.Println(strs["1"], i);
    var fʗ2 = f;
    func([GoFunc("main.func11")] () => { GoFrame ᒐ = default; try {
        var (ᴛ66, ᴛ67) = pair();
        (fʗ2[0], fʗ2[1]) = ((ᴛ66 is {} fnᴛ46 ? new F(fnᴛ46) : null), (ᴛ67 is {} fnᴛ47 ? new F(fnᴛ47) : null));
        var fʗ3 = fʗ2;
        defer([GoFunc("main.func11.1")] () => {
            (fʗ3[0], fʗ3[1]) = (fʗ3[1], fʗ3[0]);
            fmt.Println(vals(fʗ3));
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    targetCalls();
}

internal static (Func<nint>, nint) def3(nint i) { return ([GoFunc("def3.func1")] () => 30 + i, i + 1); }

partial struct names /*[]@string*/;
partial struct ages /*map[@string, nint]*/;
partial struct box<E> {
    internal slice<E> v;
    internal nint n;
}

internal static partial (nint, nint, nint) store<S, E>(Func<(S, nint)> mk)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var t = new slice<slice<E>>(2);
    nint i = 0;
    var (ᴛ68, ᴛ69) = mk();
    (t[i], i) = (new slice<E>(ᴛ68), ᴛ69);
    return (len(t[0]), len(t[1]), i);
}

internal static partial (S, S, nint) storeCore<S, E>(Func<(slice<E>, nint)> mk)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var t = new slice<S>(2);
    nint i = 0;
    var (ᴛ70, ᴛ71) = mk();
    (t[i], i) = (S.Wrap(ᴛ70), ᴛ71);
    return (t[0], t[1], i);
}

internal static partial (nint, bool, bool) storeMap<M, K, V>(Func<(M, bool)> mk)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    var t = new map<bool, map<K, V>>{};
    var b = false;
    var (ᴛ72, ᴛ73) = mk();
    (t[b], b) = (ᴛ72.AsMap(), ᴛ73);
    return (len(t[false]), t[true] == nil, b);
}

internal static partial (nint, nint) storeField<S, E>(Func<(S, ж<box<E>>)> mk)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var old = Ꮡ(new box<E>());
    var p = old;
    var (ᴛ74, ᴛ75) = mk();
    (p.v, p) = (new slice<E>(ᴛ74), ᴛ75);
    return (len(old.v), len(p.v));
}

} // end main_package
