namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static error open(nint n) {
    if (n < 0) {
        return fmt.Errorf("negative %d"u8, n);
    }

    return default;
}

internal static (bool, error) labeledDefine(nint n) {
    if (n != 1) {
        var errΔ1 = open(n); if (errΔ1 != nil) {
            return (false, errΔ1);
        }
    }

    var retried = false;
retry:
    var err = open(n - 5);

    if (err != nil && !retried) {
        retried = true;
        n += 10;
        goto retry;
    }

    return (retried, err);
}

internal static slice<@string> /*out*/ labeledVar(nint n) {
    slice<@string> @out = default;

    foreach (var i in range(2)) {
        @string sΔ1 = fmt.Sprint("loop ", i);
        @out = append(@out, sΔ1);
    }

outer:
inner:
    @string s = default;

    s += "x"u8; if (n > 0) {
        n--;
        @out = append(@out, s);

        if (n % 2 == 0) {
            goto outer;
        }

        goto inner;
    }

    return append(@out, s);
}

internal static slice<nint> /*out*/ labeledBelow(slice<nint> ns) {
    slice<nint> @out = default;

    foreach (var (_, vᴛ1) in range(ns)) {
        var n = vᴛ1;

        nint vΔ1 = n * 2; if (vΔ1 > 4) {
            @out = append(@out, vΔ1);
        }

again:
        nint v = n + 1;
        @out = append(@out, v);

        if (n < 3) {
            n += 2;
            goto again;
        }
    }

    switch (len(ns)) {
    case 3: {
        {
            nint wΔ1 = len(@out);
            @out = append(@out, wΔ1);
        }

last:
        nint w = @out[0];

        if (w < 100) {
            @out[0] = w + 60;
            goto last;
        }

        @out = append(@out, w);
        break;
    }}

    return @out;
}

internal static slice<@string> /*out*/ labeledSwitch(params ꓸꓸꓸany valuesʗp) {
    slice<@string> @out = default;
    var values = valuesʗp.sslice();

    foreach (var (_, vᴛ1) in range(values)) {
        var value = vᴛ1;

        {
            var (x, ok) = value._<nint>(ᐧ); if (ok) {
                @out = append(@out, fmt.Sprint("int first ", x));
            }
        }

names:
        switch (value.type()) {
        case nint x: {
            if (x > 1) {
                value = x - 1;
                goto names;
            }

            @out = append(@out, fmt.Sprint("int ", x));
            break;
        }
        case @string x: {
            if (x == ""u8) {
                goto break_names;
            }

            @out = append(@out, "string "u8 + x);
            break;
        }}
        break_names:;
    }

    return @out;
}

internal static void labeledScopes() {
    var (ᴛ1, ᴛ2) = labeledDefine(-1);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = labeledDefine(1);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = labeledDefine(9);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(labeledVar(3));
    fmt.Println(labeledBelow([1, 2, 3]));
    fmt.Println(labeledSwitch((nint)3, "a", "", (any)(default)));

    func([GoFunc("labeledScopes.func1")] () => {
        var errΔ1 = open(-2); if (errΔ1 != nil) {
            fmt.Println(errΔ1);
        }

        nint tries = 0;
retry:
        var err = open(tries - 2);

        if (err != nil) {
            fmt.Println("retry", err);
            tries++;
            goto retry;
        }

        fmt.Println("opened", err, tries);
    })();
}

} // end main_package
