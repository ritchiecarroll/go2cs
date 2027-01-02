namespace go;

using fmt = fmt_package;
using lib = ForeignUnnamedStructMove.lib_package;
using pos = ForeignUnnamedStructMove.v2.pos_package;
using ForeignUnnamedStructMove;
using ꓸꓸꓸEmptyStruct = variadic<EmptyStruct>;
using ꓸꓸꓸlibꓸNone = variadic<ForeignUnnamedStructMove.lib_package.None>;

partial class main_package {

partial struct own {
}

partial struct holder {
    internal lib.None n;
    internal EmptyStruct s;
}

partial interface maker {
    lib.None make();
}

internal static lib.None make⁔(/*this*/ holder h) { return libꓸNone(h.s); }

internal static EmptyStruct plain() {
    calls++;
    return new EmptyStruct();
}

internal static lib.None named() {
    calls++;
    return new lib.None();
}

internal static (EmptyStruct, lib.None) swapped() { return (golibꓸEmptyStruct(named()), libꓸNone(plain())); }

internal static EmptyStruct /*s*/ back() {
    EmptyStruct s = default;

    s = golibꓸEmptyStruct(named());
    return s;
}

internal static nint countNamed(params ꓸꓸꓸlibꓸNone nsʗp) {
    var ns = nsʗp.sslice();

    return len(ns);
}

internal static nint countPlain(params ꓸꓸꓸEmptyStruct ssʗp) {
    var ss = ssʗp.sslice();

    return len(ss);
}

internal static @string typeOf<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
}

internal static partial void empty() { GoFrame ᒐ = default; try {
    calls = 0;

    ref var n = ref heap(new lib.None(), out var Ꮡn);

    n = libꓸNone(plain());
    EmptyStruct s = golibꓸEmptyStruct(named());
    fmt.Println(n, s, n == new lib.None(), new lib.None() == n, n == libꓸNone(s), libꓸNone(s) != n);

    var h = new holder(new lib.None(), golibꓸEmptyStruct(n));
    fmt.Println(h == new holder(n: libꓸNone(s), s: golibꓸEmptyStruct(new lib.None())), h.make(), lib.Take(libꓸNone(s)), lib.Take(new lib.None()), lib.Take(libꓸNone(plain())));
    (h.s, h.n) = (golibꓸEmptyStruct(h.n), libꓸNone(h.s));

    var (a, b) = swapped();
    (a, b) = (golibꓸEmptyStruct(b), libꓸNone(a));
    var evalᴛ1 = back();
    var evalᴛ2 = libꓸNone(plain());
    var evalᴛ3 = countNamed(libꓸNone(s), new lib.None(), n, evalᴛ2);
    var evalᴛ4 = golibꓸEmptyStruct(named());
    fmt.Println(a, b, evalᴛ1, evalᴛ3, countPlain(golibꓸEmptyStruct(n), evalᴛ4, s));

    var set = new map<@string, EmptyStruct>{["a"] = golibꓸEmptyStruct(n)};
    set["b"] = golibꓸEmptyStruct(named());
    var keys = new map<lib.None, nint>{[libꓸNone(s)] = 1};
    keys[libꓸNone(plain())]++;
    fmt.Println(len(set), keys[libꓸNone(s)], len(keys));

    [GoFunc("empty.func1")] EmptyStruct f(lib.None nΔ1) => golibꓸEmptyStruct(nΔ1);
    fmt.Println(f(new lib.None()), f(libꓸNone(s)));

    var done = new channel<EmptyStruct>(2);
    done.ᐸꟷ(golibꓸEmptyStruct(n));
    done.ᐸꟷ(golibꓸEmptyStruct(named()));
    n = libꓸNone(ᐸꟷ(done));
    fmt.Println(libꓸNone(ᐸꟷ(done)), golibꓸEmptyStruct(named()), libꓸNone(plain()), new own(), new lib.None(), golibꓸEmptyStruct(n));

    var unit = libꓸUnit(n);
    n = libꓸNone(unit);
    s = golibꓸEmptyStruct(unit);
    any x = golibꓸEmptyStruct(unit);
    var (_, isNamed) = x._<lib.None>(ᐧ);
    var (_, isPlain) = x._<EmptyStruct>(ᐧ);
    fmt.Println(isNamed, isPlain, typeOf(golibꓸEmptyStruct(n)), typeOf(libꓸNone(s)));

    var p = Ꮡn;
    p.Value = new lib.None();
    var cells = new array<lib.None>(2){[1] = libꓸNone(s)};
    cells[0] = libꓸNone(plain());

    switch (n) {
    case var ᴛ when ᴛ == new lib.None(): {
        fmt.Println("same");
        break;
    }}

    foreach (var (_, vᴛ1) in range(new EmptyStruct[]{}.array(3))) {
        n = libꓸNone(vᴛ1);

        calls++;
    }

    defer([GoFunc("empty.func2")] (lib.None nΔ2) => {
        fmt.Println("deferred", nΔ2, calls);
    }, libꓸNone(plain()), ref ᒐ);

    var doneᴛ1 = done.ᐸꟷ(golibꓸEmptyStruct(n), ꓸꓸꓸ);
    switch (builtin.trySelect(doneᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}

    maker m = h;
    s = golibꓸEmptyStruct(m.make());
    lib.Done = golibꓸEmptyStruct(n);
    n = libꓸNone(lib.Done);
    n = libꓸNone(lib.Give());
    fmt.Println(cells.Clone(), p.Value, libꓸNone(lib.Done) == n, len(done));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal delegate @string taker(lib.None n, pos.Pos p);

internal static (EmptyStruct, ForeignUnnamedStructMove.lib_package.Span_Start) bothPlain() {
    calls++;
    return (new EmptyStruct(), lib.Origin());
}

internal static (lib.None, pos.Pos) bothNamed() {
    calls++;
    return (new lib.None(), next());
}

internal static (lib.None, pos.Pos) forwarded() {
    var (ᴛ1, ᴛ2) = bothPlain();
    return (libꓸNone(ᴛ1), posꓸPos(ᴛ2));
}

internal static @string takeBoth(lib.None n, pos.Pos p) { return fmt.Sprint(n, p); }

internal static partial void several() {
    calls = 0;

    lib.None n = default;
    pos.Pos p = default;
    (var nᴛ1, var pᴛ1) = bothPlain();
    n = libꓸNone(nᴛ1);
    p = posꓸPos(pᴛ1);
    fmt.Println(n, p);

    var (s, start) = (lib.Done, lib.Last);
    (var sᴛ1, var startᴛ1) = bothNamed();
    s = golibꓸEmptyStruct(sᴛ1);
    start = libꓸSpan_Start(startᴛ1);
    fmt.Println(s, start);
    var (ᴛ3, ᴛ4) = forwarded();
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = bothPlain();
    fmt.Println(takeBoth(libꓸNone(ᴛ5), posꓸPos(ᴛ6)));

    foreach (var (_, vᴛ1) in range(slice<EmptyStruct>([new(), new()]))) {
        n = libꓸNone(vᴛ1);

        fmt.Print(n, " ");
    }

    var ends = slice<ForeignUnnamedStructMove.lib_package.Span_Start>([new(5, 6), start]);

    foreach (var (_, vᴛ2) in range(ends)) {
        p = posꓸPos(vᴛ2);

        fmt.Print(p, " ");
    }

    p.Line = 1;
    fmt.Println(start.Line != 1);

    var byName = new map<@string, ForeignUnnamedStructMove.lib_package.Span_Start>{["a"] = new(9, 9)};
    bool ok = default;
    (var pᴛ2, ok) = byName["a", ꟷ];
    p = posꓸPos(pᴛ2);
    fmt.Println(p, ok);

    var waiting = new channel<EmptyStruct>(1);
    waiting.ᐸꟷ(golibꓸEmptyStruct(n));
    (var nᴛ2, ok) = ᐸꟷ(waiting, ꟷ);
    n = libꓸNone(nᴛ2);
    fmt.Println(n, ok);

    any x = start;
    (var pᴛ3, ok) = x._<ForeignUnnamedStructMove.lib_package.Span_Start>(ᐧ);
    p = posꓸPos(pᴛ3);
    fmt.Println(p, ok);

    var names = new map<pos.Pos, @string>{[new(9, 9)] = "nine", [new(7, 8)] = "origin"};
    (start.Line, start.Column) = (9, 9);
    var evalᴛ1 = posꓸPos(lib.Origin());
    fmt.Println(names[posꓸPos(start)], names[evalᴛ1], names[posꓸPos(new ForeignUnnamedStructMove.lib_package.Span_Start(9, 9))]);

    var (name, found) = names[posꓸPos(start), ꟷ]; if (found) {
        names[posꓸPos(start)] = name + "!"u8;
    }

    delete(names, posꓸPos(lib.Origin()));
    fmt.Println(names);

    switch ((new pos.Pos(Line: 9, Column: 9))) {
    case var ᴛ when ᴛ == posꓸPos(lib.Origin()): {
        fmt.Println("origin");
        break;
    }
    case var ᴛ when ᴛ == posꓸPos(start): {
        fmt.Println("start");
        break;
    }}

    switch (start) {
    case var ᴛ when posꓸPos(ᴛ) == new pos.Pos(Line: 1) || posꓸPos(ᴛ) == new pos.Pos(Line: 9, Column: 9): {
        fmt.Println("pos");
        break;
    }}

    taker take = takeBoth;
    fmt.Println(take(libꓸNone(s), posꓸPos(start)), take(new lib.None(), posꓸPos(lib.Origin())), calls);
}

} // end main_package
