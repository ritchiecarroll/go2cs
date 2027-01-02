namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal nint v;
    internal bool ok;
    internal slice<nint> s;
    internal ж<node> p;
}

internal static nint raise() {
    count++;
    return count;
}

internal static nint up(this ref node b) {
    b.v++;
    return b.v;
}

internal static bool yes(this ref node b) {
    b.v++;
    return true;
}

internal static nint set(this ref node b) {
    b.s = [b.v, 9];
    b.v++;
    return 1;
}

internal static (nint, nint) raiseTwo() {
    count += 10;
    return (count, 1);
}

internal static bool eq(nint a, nint b) {
    count++;
    return a == b;
}

internal static nint b2i(bool b) {
    if (b) {
        return 1;
    }
    return 0;
}

internal static bool say(@string s) {
    fmt.Print(" ", s);
    return true;
}

internal static @string ifs(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = "";
    var evalᴛ1 = b.up();
    if (b.v == evalᴛ1 && b.ok) {
        r += "a"u8;
    }
    var evalᴛ2 = b.up();
    if (b.v != evalᴛ2 || b.ok) {
        r += "b"u8;
    } else {
        r += "B"u8;
    }
    nint x = b.v;
    var evalᴛ3 = b.up();
    if (b.v == evalᴛ3 && x < b.v) {
        r += "c"u8;
    } else {
        var evalᴛ4 = b.up();
        if (b.v == evalᴛ4 && !b.ok) {
            r += "d"u8;
        } else {
            var evalᴛ5 = b.up();
            if (b.v + evalᴛ5 == 2 * b.v && b.yes()) {
                r += "e"u8;
            }
        }
    }
    var evalᴛ6 = b.up();
    if ((b.v == evalᴛ6 && b.ok) || b.v > 100) {
        r += "f"u8;
    }
    var evalᴛ7 = b.up();
    if (!(b.v == evalᴛ7 && b.ok) && b.v < 100) {
        r += "g"u8;
    }
    if (b.ok && ((b.up()) is var evalᴛ8 && b.v == evalᴛ8) && ((b.up()) is var evalᴛ9 && b.v == evalᴛ9) || ((b.up()) is var evalᴛ10 && b.v == evalᴛ10)) {
        r += "h"u8;
    }
    return r;
}

internal static @string loops(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = "";
    for (;;) {
        var evalᴛ1 = b.up();
        if (!(b.v == evalᴛ1 && b.v < 20)) break;
        r += "l"u8;
        if (b.v % 7 == 0) {
            b.v += 2;
            continue;
        }
    }
    for (nint i = 0; ; i++) {
        var evalᴛ2 = b.up();
        if (!(b.v + i == evalᴛ2 + i && i < 3)) break;
        r += "m"u8;
    }
    for (;;) {
        var evalᴛ3 = b.up();
        if (!(b.v * 2 < evalᴛ3 + 20 || b.v < 0)) break;
        r += "n"u8;
    }
    return r;
}

internal static bool rets(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var evalᴛ1 = b.up();
    return b.v == evalᴛ1 && b.ok;
}

internal static (bool, nint) rets2(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return (((b.up()) is var evalᴛ1 && b.v == evalᴛ1) && b.ok, b.v);
}

internal static any anyRet(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var evalᴛ1 = b.up();
    return b.v == evalᴛ1 && b.ok;
}

internal static bool nots(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var evalᴛ1 = b.up();
    return !(b.v == evalᴛ1 || !b.ok);
}

partial struct flag /*bool*/;

internal static flag named(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var evalᴛ1 = b.up();
    return ((flag)((bool)((flag)(b.v == evalᴛ1))  &&  (bool)((flag)b.ok)));
}

internal static @string stores(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var evalᴛ1 = b.up();
    var x = b.v == evalᴛ1 && b.ok;
    var evalᴛ2 = b.up();
    bool y = b.v == evalᴛ2 && b.ok;
    b.ok = ((b.up()) is var evalᴛ3 && b.v == evalᴛ3) && b.ok;
    var evalᴛ5 = ((b.up()) is var evalᴛ4 && b.v == evalᴛ4) || b.ok;
    b.p.ok = evalᴛ5;
    var m = new map<nint, bool>{};
    var evalᴛ7 = ((b.up()) is var evalᴛ6 && b.v == evalᴛ6) && b.v > 1;
    m[b.v] = evalᴛ7;
    var evalᴛ8 = b.up();
    x = b.v == evalᴛ8 && x;
    x = ((b.up()) is var evalᴛ9 && b.v == evalᴛ9) && x;
    nint z = b.up();
    return fmt.Sprint(x, y, b.ok, b.p.ok, m, z);
}

internal static partial @string inside(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = fmt.Sprint(b2i(((b.up()) is var evalᴛ1 && b.v == evalᴛ1) && b.ok), b.v);
    var evalᴛ3 = ((b.up()) is var evalᴛ2 && b.v == evalᴛ2) && b.ok;
    var evalᴛ4 = b2i(evalᴛ3);
    r += fmt.Sprint(b.v, evalᴛ4 + b.v);
    r += fmt.Sprint(slice<bool>([((b.up()) is var evalᴛ5 && b.v == evalᴛ5) && b.ok, ((b.up()) is var evalᴛ6 && b.v == evalᴛ6) || b.ok]));
    r += fmt.Sprint(new map<@string, bool>{["k"] = ((b.up()) is var evalᴛ7 && b.v == evalᴛ7) && b.ok}["k"]);
    [GoFunc("inside.func1")] bool f() {
        var evalᴛ8 = Ꮡb.up();
        return Ꮡb.Value.v == evalᴛ8 && Ꮡb.Value.ok;
    }
    r += fmt.Sprint(f());
    return r;
}

internal static @string spreads(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = "";
    var (ᴛ1, ᴛ2) = raiseTwo();
    if (eq(ᴛ1, ᴛ2) && ((b.up()) is var evalᴛ1 && b.v == evalᴛ1)) {
        r += "a"u8;
    }
    var evalᴛ2 = raise();
    if (count == evalᴛ2 && (raiseTwo() is var (ᴛ3, ᴛ4) && eq(ᴛ3, ᴛ4))) {
        r += "b"u8;
    }
    var evalᴛ3 = raise();
    if (count + evalᴛ3 > 0 && (raiseTwo() is var (ᴛ5, ᴛ6) && !eq(ᴛ5, ᴛ6)) && ((raise()) is var evalᴛ4 && count == evalᴛ4)) {
        r += "c"u8;
    }
    var (ᴛ7, ᴛ8) = raiseTwo();
    var evalᴛ5 = eq(ᴛ7, ᴛ8);
    var evalᴛ6 = b2i(evalᴛ5);
    var evalᴛ7 = raise();
    if (evalᴛ6 + count == evalᴛ7 && b.ok) {
        r += "d"u8;
    }
    var (ᴛ9, ᴛ10) = raiseTwo();
    var evalᴛ8 = eq(ᴛ9, ᴛ10);
    var evalᴛ9 = b2i(evalᴛ8);
    if (count == evalᴛ9 && b.ok || count > 0) {
        r += "e"u8;
    }
    return r + fmt.Sprint(count);
}

internal static @string sw(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = "";
    switch (ᐧ) {
    case {} when ((b.up()) is var evalᴛ1 && b.v == evalᴛ1) && !b.ok: {
        r += "1"u8;
        break;
    }
    case {} when ((b.up()) is var evalᴛ2 && b.v == evalᴛ2) || b.ok: {
        r += "2"u8;
        break;
    }}

    var evalᴛ3 = b.up();
    switch (b.v == evalᴛ3 && b.ok) {
    case var ᴛ when ᴛ == true: {
        r += "3"u8;
        break;
    }
    case var ᴛ when ᴛ == (((b.up()) is var evalᴛ4 && b.v == evalᴛ4) && b.ok): {
        r += "4"u8;
        break;
    }}

    var evalᴛ5 = b.set();
    switch (b.s[0] == evalᴛ5 || ((b.set()) is var evalᴛ6 && b.s[0] == evalᴛ6)) {
    case var ᴛ when ᴛ == true: {
        r += "5"u8;
        break;
    }
    case var ᴛ when ᴛ == false: {
        r += "6"u8;
        break;
    }}

    return r + fmt.Sprint(b.v);
}

internal static partial @string chans(ref node b) {
    var c = new channel<nint>(4);
    c.ᐸꟷ(1);
    c.ᐸꟷ(2);
    c.ᐸꟷ(3);
    c.ᐸꟷ(4);
    @string r = "";
    nint n = 0;
    [GoFunc("chans.func1")] nint add() {
        n++;
        return n;
    }
    var evalᴛ1 = ᐸꟷ(c);
    if (n == evalᴛ1 && n == 0) {
        r += "a"u8;
    }
    var evalᴛ2 = add();
    if (n == evalᴛ2 && ᐸꟷ(c) == 2) {
        r += "b"u8;
    }
    for (;;) {
        var evalᴛ3 = add();
        if (!(n < evalᴛ3 && ᐸꟷ(c) > 0 && len(c) > 0)) break;
        r += "c"u8;
    }
    return r + fmt.Sprint(n, len(c));
}

internal static @string elements(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.s = [5, 6];
    @string r = "";
    if (b.s[0] == 0 && b.set() > 0 || ((b.set()) is var evalᴛ1 && b.s[evalᴛ1] == 9) && b.s[0] > 0) {
        r += "a"u8;
    }
    if (len(b.s) > b.set() && cap(b.s) == b.set() || b.v > 3) {
        r += "b"u8;
    }
    var evalᴛ2 = func([GoFunc("elements.func1")] nint () => {
        counts = [7];
        return 7;
    })();
    if (counts[0] == evalᴛ2 && len(counts) == 1) {
        r += "c"u8;
    }
    return r + fmt.Sprint(b.v, b.s);
}

internal static @string /*r*/ firstDiv(nint a, nint b) { @string r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("firstDiv.func1")] () => {
        var evalᴛ1 = fmt.Sprint(" ", recover());
        r += evalᴛ1;
    }, ref ᒐ);
    var evalᴛ2 = say("div");
    var evalᴛ3 = b2i(evalᴛ2);
    if (quo(a, b) > evalᴛ3 && say("no")) {
        r = "x"; goto ᒐdone;
    }
    r = "y";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; }

internal static @string labelled(ж<node> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string r = "";
outer:
    for (;;) {
        var evalᴛ1 = b.up();
        if (!(b.v == evalᴛ1 && b.v < 40)) break;
        for (nint i = 0; ; i++) {
            var evalᴛ2 = b.up();
            if (b.v + i == evalᴛ2 + i && i > 1) {
                r += "o"u8;
                goto continue_outer;
            }
            if (b.v > 30) {
                goto break_outer;
            }
        }
continue_outer:;
    }
break_outer:;
    return r + fmt.Sprint(b.v);
}

partial struct table {
    internal slice<slice<nint>> rows;
    internal map<nint, slice<nint>> cols;
    internal array<nint> line = new(4);
    internal @string text;
    internal array<array<nint>> grid = new(3, () => new(4));
    internal ж<table> next;
}

internal static nint at(nint i) {
    fmt.Print("at", i, " ");
    return i;
}

internal static bool wide(this ref table t, nint i) {
    var evalᴛ1 = at(i);
    if (len(t.rows[evalᴛ1]) > 4 && at(9) > 0) {
        return true;
    }
    return false;
}

internal static bool wideOf(ж<table> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    return t.wide(0);
}

internal static void firstNil(ж<table> t) {
    @try("slice", [GoFunc("firstNil.func1")] () => {
        var evalᴛ1 = at(0);
        if (len(t.Value.rows[evalᴛ1]) > 4 && at(9) > 0) {
            fmt.Print(" long");
        }
    });
    @try("map", [GoFunc("firstNil.func2")] () => {
        var evalᴛ2 = at(0);
        if (len(t.Value.cols[evalᴛ2]) > 4 || at(9) > 0) {
            fmt.Print(" long");
        }
    });
    @try("array", [GoFunc("firstNil.func3")] () => {
        fmt.Print(" ", ((at(0)) is var evalᴛ3 && t.Value.line[evalᴛ3] > 4) && at(9) > 0);
    });
    @try("string", [GoFunc("firstNil.func4")] () => {
        for (;;) {
            var evalᴛ4 = at(0);
            if (!(t.Value.text[evalᴛ4] > 4 && at(9) < 0)) break;
        }
    });
    @try("grid", [GoFunc("firstNil.func5")] () => {
        fmt.Print(" ", ((at(0)) is var evalᴛ5 && (at(1)) is var evalᴛ6 && t.Value.grid[evalᴛ5][evalᴛ6] >= 0) && at(9) > 0);
    });
    @try("next", [GoFunc("firstNil.func6")] () => {
        fmt.Print(" ", ((at(0)) is var evalᴛ7 && len(t.Value.next.rows[evalᴛ7]) > 4) && at(9) > 0);
    });
    @try("case", [GoFunc("firstNil.func7")] () => {
        switch (ᐧ) {
        case {} when ((at(0)) is var evalᴛ8 && len(t.Value.rows[evalᴛ8]) > 4) && at(9) > 0: {
            fmt.Print(" long");
            break;
        }}

    });
    @try("method", [GoFunc("firstNil.func8")] () => {
        fmt.Print(" ", wideOf(t));
    });
}
internal static void firstOperands() {
    fmt.Println(firstVar, firstOr, firstInCall, count);
    foreach (var (_, vᴛ1) in range(slice<bool>([false, true]))) {
        ref var ok = ref heap(new bool(), out var Ꮡok);
        ok = vᴛ1;

        var b = Ꮡ(new node(ok: ok, s: [1], p: Ꮡ(new node())));
        fmt.Println(ifs(b), b.v);
        fmt.Println(loops(b), b.v);
        fmt.Println(rets(b), anyRet(b), nots(b), named(b), b.v);
        var (ᴛ11, ᴛ12) = rets2(b);
        fmt.Println(ᴛ11, ᴛ12);
        fmt.Println(stores(b), b.v);
        b.ok = ok;
        fmt.Println(inside(b), b.v);
        fmt.Println(spreads(b), b.v);
        fmt.Println(sw(b));
        fmt.Println(chans(ref (b).DerefOrNull()));
        fmt.Println(elements(b));
        b.v = 0;
        fmt.Println(labelled(b));
    }
    fmt.Println(firstDiv(1, 0), firstDiv(6, 2));

    firstNil(nil);
    firstNil(Ꮡ(new table(rows: [[1, 2, 3, 4, 5]], line: array<nint>(4, [5]), text: "a", next: Ꮡ(new table()))));
    firstNil(Ꮡ(new table()));
}

} // end main_package
