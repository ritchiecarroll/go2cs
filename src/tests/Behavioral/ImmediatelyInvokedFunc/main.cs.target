namespace go;

using fmt = fmt_package;

partial class main_package {

internal static @string drain(@string _Δp0, channel<EmptyStruct> ch) {
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out _): {
        return "drained";
    }}
    return default;
}

internal static nint /*n*/ pairs(@string _Δp0) {
    nint n = default;

    foreach ((_, _) in new map<nint, bool>{[1] = true, [2] = false}) {
        n++;
    }
    foreach ((_, _) in (@string)"añb") {
        n++;
    }
    return n;
}

[GoLazy] partial class lazyᴛwaits { internal static slice<Func<channel<nint>, @string, @string>> waits = new Func<channel<nint>, @string, @string>[]{
    [GoFunc("init.func1")] (channel<nint> ch, @string _Δp1) => {
        var chᴛ1 = ch;
        switch (builtin.trySelect(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when chᴛ1.ꟷᐳ(out _): {
            return "received";
        }
        default: {
            return "empty";
        }}
    },
    [GoFunc("init.func2")] (channel<nint> ch, @string _Δp1) => {
        _ = cap(ch);
        return func([GoFunc("init.func2.1")] @string () => {
            var (_, err) = fmt.Sscan("7", @new<nint>());
            return fmt.Sprint("nested ", err);
        })();
    }
}.slice(); }

internal static partial void main() {
    func([GoFunc("main.func1")] () => {
        fmt.Println("a");
    })();

    nint x = func([GoFunc("main.func2")] nint () => {
        return 6 * 7;
    })();
    fmt.Println(x);

    func([GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func3.1")] () => {
            var r = recover(); if (r != nil) {
                fmt.Println("recovered:", r);
            }
        }, ref ᒐ);
        throw panic("boom");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("after recover");

    nint total = 10 + func([GoFunc("main.func4")] nint () => {
        nint sum = 0;
        for (nint i = 1; i <= 4; i++) {
            sum += i;
        }
        return sum;
    })();
    fmt.Println(total);

    nint y = func([GoFunc("main.func5")] nint () => {
        return func([GoFunc("main.func5.1")] nint () => {
            return 5;
        })() * 2;
    })();
    fmt.Println(y);

    func([GoFunc("main.func6")] (nint n) => {
        fmt.Println("n =", n);
    })(7);

    nint tri = func([GoFunc("main.func7")] nint (nint a, nint b, nint c) => {
        return a + b + c;
    })(1, 2, 3);
    fmt.Println(tri);

    for (nint k = 0; k < 3; k++) {
        func([GoFunc("main.func8")] (nint xΔ1) => {
            fmt.Print(xΔ1, " ");
        })(k);
    }
    fmt.Println();

    func([GoFunc("main.func9")] (@string label) => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func9.1")] () => {
            var r = recover(); if (r != nil) {
                fmt.Println(label, "recovered:", r);
            }
        }, ref ᒐ);
        throw panic("argboom");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })("scope");
    fmt.Println("after arg recover");

    nint calls = 0;
    [GoFunc("main.func10")] nint bump() {
        calls++;
        return 99;
    }
    func([GoFunc("main.func11")] (nint _) => {
        fmt.Println("ignored arg; calls =", calls);
    })(bump());

    var done = new channel<EmptyStruct>(0);
    close(done);
    fmt.Println(drain("unused", done));

    var ch = new channel<nint>(1);
    ch.ᐸꟷ(1);
    foreach (var (_, wait) in range(waits)) {
        fmt.Println(wait(ch, "unused"), len(ch));
    }
    var doneʗ1 = done;
    func([GoFunc("main.func12")] (nint _Δp0, @string name) => {
        var doneᴛ1 = doneʗ1;
        switch (select(ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
        case 0 when doneᴛ1.ꟷᐳ(out _): {
            fmt.Println(name);
            break;
        }}
        _ = "text"u8;
    })(1, "closed");
    fmt.Println(pairs("unused"));
    fmt.Println(func([GoFunc("main.func13")] nint (@string _Δp0) => {
        _ = 1.5D;
        return 2;
    })("unused"));
}

} // end main_package
