namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct item {
    internal nint n;
}
partial struct handle /*num:uintptr*/;

internal static handle invalid => /* ^handle(0) */ unchecked((handle)18446744073709551615);
internal static UntypedInt appErr => /* 1 << 29 */ 536870912;
internal static handle big => /* appErr + 5 */ 536870917;

internal static nint idx(this handle h) { return (nint)(h - (handle)appErr); }

internal static (ж<item>, error) find(slice<item> xs, nint want) { GoFrame ᒐ = default; try {
    defer(() => fmt.Println("find done"), ref ᒐ);
    foreach (var i in range(len(xs))) {
        if (xs[i].n == want) {
            return (Ꮡ(xs, i), default);
        }
    }
    return (default, fmt.Errorf("not found"u8));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error closeIt(ж<nint> p, nint tag) {
    fmt.Println("closeIt", p == nil, tag);
    return default;
}

internal static byte first(/*[4]*/ array<byte> valueʗp) {
    ref var value = ref heap(valueʗp.Clone(), out var Ꮡvalue);

    var p = Ꮡvalue.at<byte>(0);
    return p.Value;
}

internal static error errNil;

internal static uint32 width() { return 9; }

internal static (uint32, error) mixedRet(bool ok) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => closeIt(ᴛ1, 4), nil, ref ᒐ);
    if (!ok) {
        return (0, fmt.Errorf("nope"u8));
    }
    return (width(), errNil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial any /*printed*/ literals(nint n) { any printed = default; GoFrame ᒐ = default; try {
    var done = new channel<nint>(3);

    var doneʗ1 = done;
    goǃ(() => func([GoFunc("literals.func1")] error () => {
        doneʗ1.ᐸꟷ(1);
        return default;
    })());
    fmt.Println(ᐸꟷ(done));
    var doneʗ2 = done;
    goǃ(() => func([GoFunc("literals.func2")] (nint, error) () => {
        doneʗ2.ᐸꟷ(2);
        return (1, default);
    })());
    fmt.Println(ᐸꟷ(done));
    var doneʗ3 = done;
    goǃ([GoFunc("literals.func3")] error (nint k) => {
        doneʗ3.ᐸꟷ(k);
        return default;
    }, (nint)3);
    fmt.Println(ᐸꟷ(done));

    deferᶠ([GoFunc("literals.func4")] any () => {
        var r = recover(); if (r != nil) {
            fmt.Println("recovered", r);
            return (nint)1;
        }

        return printed;
    }, ref ᒐ);
    defer([GoFunc("literals.func5")] error (nint k) => {
        fmt.Println("argument", k);
        return default;
    }, (nint)4, ref ᒐ);
    deferᶠ([GoFunc("literals.func6")] error () => {
        fmt.Println("nil only");
        return default;
    }, ref ᒐ);
    deferᶠ([GoFunc("literals.func7")] (nint a, error err) () => {
        nint a = default;
        error err = default;
        fmt.Println("named");
        a = 1;
        return (a, err);
    }, ref ᒐ);
    deferᶠ([GoFunc("literals.func8")] nint () => {
        fmt.Println("paren");
        return 1;
    }, ref ᒐ);

    if (n > 1) {
        throw panic("two");
    }

    printed = n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return printed; }

internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println(literals(1), literals(2));
    defer(ᴛ1 => closeIt(ᴛ1, 3), nil, ref ᒐ);
    ref var h = ref heap<res>(new res(id: 4), out var Ꮡh);
    var hʗ1 = h;
    defer(() => hʗ1.close(), ref ᒐ);
    var (w, werr) = mixedRet(true);
    fmt.Println(w, werr == nil);
    var (_, werr2) = mixedRet(false);
    fmt.Println(werr2);
    var xs = slice<item>([new(1), new(2)]);
    var (p, err) = find(xs, 2);
    fmt.Println(p != nil, err == nil);
    (_, err) = find(xs, 9);
    fmt.Println(err);
    fmt.Println(first(array<byte>([7, 8, 9, 10])));
    fmt.Println(big.idx());
    fmt.Println(invalid == big, invalid == invalid);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct res {
    internal nint id;
}

internal static error close⁔(/*this*/ res h) {
    fmt.Println("closed", h.id);
    return default;
}

} // end main_package
