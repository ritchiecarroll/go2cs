namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial nint run(Action f) {
    f();
    return 7;
}

internal static partial error fail(Func<error> f) { return f(); }

internal static void forms() {
    nint x = 1;
    {
        nint xΔ1 = func([GoFunc("forms.func1")] nint () => {
            x = 5;
            return 7;
        })();
        fmt.Println("call:", xΔ1);
    }
    fmt.Println("call, outer:", x);

    {
        nint xΔ2 = run([GoFunc("forms.func2")] () => {
            x += 10;
        });
        fmt.Println("argument:", xΔ2);
    }
    fmt.Println("argument, outer:", x);

    {
        nint xΔ3 = run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("forms.func3")] () => {
            run([GoFunc("forms.func3.1")] () => {
                x = 20;
            });
        });
        fmt.Println("two deep:", xΔ3);
    }
    fmt.Println("two deep, outer:", x);

    {
        nint xΔ4 = run([GoFunc("forms.func4")] () => {
            x = 21;
        });
        fmt.Println("var:", xΔ4);
    }
    fmt.Println("var, outer:", x);

    {
        nint xΔ5 = run([GoFunc("forms.func5")] () => {
            x++;
        });
        fmt.Println("inc:", xΔ5);
    }
    fmt.Println("inc, outer:", x);

    {
        nint xΔ6 = run([GoFunc("forms.func6")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("forms.func6.1")] () => {
                x *= 2;
            }, ref ᒐ);
            x -= 2;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        fmt.Println("deferred:", xΔ6);
    }
    fmt.Println("deferred, outer:", x);

    {
        nint xΔ7 = run([GoFunc("forms.func7")] () => {
            x = 30;
        }); if (xΔ7 == 7) {
            fmt.Println("if:", xΔ7);
        } else {
            nint xΔ8 = run([GoFunc("forms.func8")] () => {
                xΔ7 = 31;
            }); if (xΔ8 == 8) {
                fmt.Println("else if:", xΔ8);
            }
        }
    }
    fmt.Println("if, outer:", x);

    for (nint xΔ9 = run([GoFunc("forms.func9")] () => {
        x = 40;
    }); xΔ9 < 9; xΔ9++) {
        fmt.Println("for:", xΔ9);
    }
    fmt.Println("for, outer:", x);

    {
        nint xΔ10 = run([GoFunc("forms.func10")] () => {
            x = 50;
        });
        switch (xΔ10) {
        case 7: {
            fmt.Println("switch:", xΔ10);
            break;
        }}
    }

    fmt.Println("switch, outer:", x);

    foreach (var xΔ11 in range(run([GoFunc("forms.func11")] () => {
        x = 60;
    }) - 5)) {
        fmt.Println("range:", xΔ11);
    }
    fmt.Println("range, outer:", x);

    switch (((any)run([GoFunc("forms.func12")] () => {
        x = 70;
    })).type()) {
    case nint xΔ12: {
        fmt.Println("type switch:", xΔ12);
        break;
    }}
    fmt.Println("type switch, outer:", x);

    {
        nint xΔ13 = run([GoFunc("forms.func13")] () => {
            x = 71;
        });
        switch (((any)xΔ13).type()) {
        case nint y: {
            fmt.Println("type switch, init:", xΔ13, y);
            break;
        }}
    }
    fmt.Println("type switch, init, outer:", x);
}

internal static void boxedForms() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    var p = Ꮡx;
    {
        nint xΔ1 = func([GoFunc("boxedForms.func1")] nint () => {
            Ꮡx.Value = 5;
            return 7;
        })();
        fmt.Println("boxed call:", xΔ1);
    }
    fmt.Println("boxed call, outer:", x, p.Value);

    {
        nint xΔ2 = run([GoFunc("boxedForms.func2")] () => {
            Ꮡx.Value += 10;
        });
        fmt.Println("boxed argument:", xΔ2);
    }
    fmt.Println("boxed argument, outer:", x, p.Value);

    {
        ref var xΔ3 = ref heap<nint>(run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedForms.func3")] () => {
            run([GoFunc("boxedForms.func3.1")] () => {
                Ꮡx.Value = 20;
            });
        }), out var ᏑxΔ3);
        var q = ᏑxΔ3;
        fmt.Println("boxed two deep:", xΔ3, q.Value);
    }
    fmt.Println("boxed two deep, outer:", x, p.Value);

    {
        nint xΔ4 = run([GoFunc("boxedForms.func4")] () => {
            Ꮡx.Value = 21;
        });
        fmt.Println("boxed var:", xΔ4);
    }
    fmt.Println("boxed var, outer:", x, p.Value);

    {
        nint xΔ5 = run([GoFunc("boxedForms.func5")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("boxedForms.func5.1")] () => {
                Ꮡx.Value *= 2;
            }, ref ᒐ);
            Ꮡx.Value -= 2;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        fmt.Println("boxed deferred:", xΔ5);
    }
    fmt.Println("boxed deferred, outer:", x, p.Value);

    {
        nint xΔ6 = run([GoFunc("boxedForms.func6")] () => {
            Ꮡx.Value = 30;
        }); if (xΔ6 == 7) {
            fmt.Println("boxed if:", xΔ6);
        }
    }
    fmt.Println("boxed if, outer:", x, p.Value);

    for (nint xΔ7 = run([GoFunc("boxedForms.func7")] () => {
        Ꮡx.Value = 40;
    }); xΔ7 < 9; xΔ7++) {
        fmt.Println("boxed for:", xΔ7);
    }
    fmt.Println("boxed for, outer:", x, p.Value);

    {
        nint xΔ8 = run([GoFunc("boxedForms.func8")] () => {
            Ꮡx.Value = 50;
        });
        switch (xΔ8) {
        case 7: {
            fmt.Println("boxed switch:", xΔ8);
            break;
        }}
    }

    fmt.Println("boxed switch, outer:", x, p.Value);

    foreach (var xΔ9 in range(run([GoFunc("boxedForms.func9")] () => {
        Ꮡx.Value = 60;
    }) - 5)) {
        fmt.Println("boxed range:", xΔ9);
    }
    fmt.Println("boxed range, outer:", x, p.Value);

    switch (((any)run([GoFunc("boxedForms.func10")] () => {
        Ꮡx.Value = 70;
    })).type()) {
    case nint xΔ10: {
        fmt.Println("boxed type switch:", xΔ10);
        break;
    }}
    fmt.Println("boxed type switch, outer:", x, p.Value);
}

internal static error errs() {
    ref var err = ref heap<error>(out var Ꮡerr);
    {
        var errΔ1 = fail([GoFunc("errs.func1")] () => {
            Ꮡerr.ValueSlot = errors.New("inner");
            return default;
        }); if (errΔ1 != nil) {
            fmt.Println("not reached", errΔ1);
        }
    }
    fmt.Println("err, outer:", err);

    var perr = Ꮡerr;
    {
        var errΔ2 = fail([GoFunc("errs.func2")] () => {
            Ꮡerr.ValueSlot = errors.New("inner 2");
            return errors.New("new");
        }); if (errΔ2 != nil) {
            fmt.Println("err:", errΔ2);
        }
    }
    fmt.Println("boxed err, outer:", err, perr.ValueSlot);
    return err;
}

partial struct rec {
    internal nint n;
    internal slice<nint> s;
}

internal static void targets() {
    ref var r = ref heap<rec>(new rec(1, [1, 2]), out var Ꮡr);
    var m = new map<@string, nint>{};
    ref var pr = ref heap<ж<rec>>(Ꮡ(new rec()), out var Ꮡpr);
    nint i = 0;
    {
        nint rΔ1 = run([GoFunc("targets.func1")] () => {
            Ꮡr.Value.n = 2;
            Ꮡr.Value.s[1] = 9;
            Ꮡr.Value.s = append(Ꮡr.Value.s, (nint)3);
        });
        var mʗ1 = m;
        nint mΔ1 = run([GoFunc("targets.func2")] () => {
            mʗ1["k"] = 4;
            mʗ1["k"]++;
        });
        nint prΔ1 = run([GoFunc("targets.func3")] () => {
            Ꮡpr.ValueSlot.n = 6;
            (Ꮡpr.ValueSlot.Value).s = [i];
            Ꮡpr.ValueSlot = Ꮡ(new rec(Ꮡpr.ValueSlot.n + 1, Ꮡpr.ValueSlot.s));
        });
        nint iΔ1 = run([GoFunc("targets.func4")] () => {
            i = 3;
            _ = 4;
        });
        fmt.Println("targets:", rΔ1, mΔ1, prΔ1, iΔ1);
    }
    fmt.Println("targets, outer:", r, m, pr.Value, i);

    nint a = 1;
    nint b = 2;
    {
        var (aΔ1, bΔ1) = func([GoFunc("targets.func5")] (nint, nint) () => {
            (a, b) = (b, a);
            return (7, 8);
        })();
        fmt.Println("tuple:", aΔ1, bΔ1);
    }
    fmt.Println("tuple, outer:", a, b);

    {
        nint aΔ2 = run([GoFunc("targets.func6")] () => {
            (a, b) = (b + 10, a);
        });
        nint bΔ2 = 0; if (aΔ2 > bΔ2) {
            fmt.Println("if, tuple:", aΔ2, bΔ2);
        }
    }
    fmt.Println("if, tuple, outer:", a, b);

    ref var name = ref heap<@string>(out var Ꮡname);
    name = "none";
    var done = false;
    var pname = Ꮡname;
    {
        nint nameΔ1 = run([GoFunc("targets.func7")] () => {
            Ꮡname.Value = "set";
        });
        nint doneΔ1 = run([GoFunc("targets.func8")] () => {
            done = !done;
        });
        fmt.Println("types:", nameΔ1, doneΔ1);
    }
    fmt.Println("types, outer:", name, done, pname.Value);

    nint n = 1;
    @string s = "s";
    {
        var (nΔ1, sΔ1) = func([GoFunc("targets.func9")] (nint, @string) () => {
            n += 10;
            s += "!"u8;
            return (n * 2, s + "?");
        })();
        fmt.Println("results:", nΔ1, sΔ1);
    }
    fmt.Println("results, outer:", n, s);

    {
        nint nΔ2 = run([GoFunc("targets.func10")] () => {
            nint k = 1;
            var err = ((error)default);
            (n, err) = (k + 100, errors.New("e"));
            nint j = 2;
            err = err;
            _ = j;
            _ = err;
        });
        fmt.Println("mixed:", nΔ2);
    }
    fmt.Println("mixed, outer:", n);
}

internal static void funcs() {
    nint x = 1;
    {
        [GoFunc("funcs.func1")] nint xΔ1() {
            x = 2;
            return 3;
        }
        fmt.Println("func:", xΔ1(), xΔ1());
    }
    fmt.Println("func, outer:", x);

    ref var f = ref heap<Func<@string>>([GoFunc("funcs.func2")] @string () => "outer", out var Ꮡf);
    {
        [GoFunc("funcs.func3")] @string fΔ1() {
            Ꮡf.ValueSlot = [GoFunc("funcs.func3.1")] @string () => "replaced";
            return "inner";
        }
        fmt.Println("func over func:", fΔ1());
    }
    fmt.Println("func over func, outer:", f());
}

internal static nint /*res*/ param(nint x, ж<nint> y) {
    nint res = default;

    {
        nint xΔ1 = run([GoFunc("param.func1")] () => {
            x = 11;
        });
        nint yΔ1 = run([GoFunc("param.func2")] () => {
            y.DerefOrNull() = 12;
            y = default;
        });
        nint resΔ1 = run([GoFunc("param.func3")] () => {
            res = 13;
        });
        fmt.Println("param:", xΔ1, yΔ1, resΔ1);
    }
    return x + res;
}

internal static @string /*out*/ selects(channel<@string> ch) {
    @string @out = default;

    @string s = "outer";
    var chᴛ1 = ch;
    switch (builtin.trySelect(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var sΔ1): {
        sΔ1 += "!"u8;
        @out = sΔ1;
        break;
    }
    default: {
        s = "default";
        break;
    }}
    return @out + "/"u8 + s;
}

internal static @string boxedSelects(channel<@string> ch) {
    ref var s = ref heap<@string>(out var Ꮡs);
    s = "outer";
    var ok = false;
    var p = Ꮡs;
    var chᴛ1 = ch;
    switch (builtin.trySelect(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var sΔ1, out var okΔ1): {
        sΔ1 = sΔ1 + "!"u8;
        return fmt.Sprint(sΔ1, okΔ1);
    }
    default: {
        (s, ok) = ("default", true);
        break;
    }}
    return fmt.Sprint(s, p.Value, ok);
}

internal static nint global = 1;

internal static void globals() {
    {
        nint globalΔ1 = run([GoFunc("globals.func1")] () => {
            global = 5;
        });
        fmt.Println("global:", globalΔ1);
    }
    fmt.Println("global, outer:", global);
}

internal static (T, T) gen<T>(T v, T w) {
    v = v.ΔCopy();
    w = w.ΔCopy();

    {
        var vΔ1 = func([GoFunc("gen[...].func1")] T () => {
            v = w.ΔCopy();
            return v.ΔCopy();
        })();
        _ = vΔ1;
    }
    return (v.ΔCopy(), w.ΔCopy());
}

internal static void set(slice<nint> s, nint i, nint v) { s[i] = v; }

internal static void headers() {
    var s = slice<nint>([0, 0, 0]);
    nint i = 0;
    nint x = 1;
    {
        var sΔ1 = slice<nint>([10, 20, 30]);
        nint iΔ1 = 2;
        sΔ1[iΔ1] = 5; if (sΔ1[iΔ1] == 5) {
            fmt.Println("if", sΔ1);
        }
        set(sΔ1, iΔ1, 6); if (iΔ1 == 2) {
            fmt.Println("if call", sΔ1);
        }
        sΔ1[iΔ1]++; if (iΔ1 == 2) {
            fmt.Println("if inc", sΔ1);
        }
        sΔ1[iΔ1] = 7;
        switch (iΔ1) {
        case 2: {
            fmt.Println("switch", sΔ1);
            break;
        }}

        set(sΔ1, iΔ1, 8);
        switch (iΔ1) {
        case 2: {
            fmt.Println("switch call", sΔ1);
            break;
        }}

        sΔ1[iΔ1]++;
        switch (iΔ1) {
        case 2: {
            fmt.Println("switch inc", sΔ1);
            break;
        }}

        for (sΔ1[iΔ1] = 1; sΔ1[iΔ1] < 3; sΔ1[iΔ1]++) {
            fmt.Println("for", sΔ1);
        }
        for (set(sΔ1, iΔ1, 1); sΔ1[iΔ1] < 3; sΔ1[iΔ1] += 1) {
            fmt.Println("for call", sΔ1);
        }
        for (sΔ1[iΔ1]++; sΔ1[iΔ1] < 6; sΔ1[iΔ1]++) {
            fmt.Println("for inc", sΔ1);
        }
        {
            sΔ1[iΔ1] = 4;
            switch (((any)sΔ1[iΔ1]).type()) {
            case nint v: {
                fmt.Println("ts", sΔ1, v);
                break;
            }}
        }
        {
            set(sΔ1, iΔ1, 9);
            switch (((any)sΔ1[iΔ1]).type()) {
            case nint v: {
                fmt.Println("ts call", sΔ1, v);
                break;
            }}
        }
        iΔ1 = 1;
        switch (((any)iΔ1).type()) {
        case nint: {
            fmt.Println("ts plain", iΔ1);
            break;
        }}

        nint y = iΔ1 + 1;
        switch (((any)y).type()) {
        case nint: {
            fmt.Println("ts define", y);
            break;
        }}

        nint xΔ1 = 7;
        var ch = new channel<nint>(1);
        ch.ᐸꟷ(xΔ1); if (true) {
            fmt.Println("send", ᐸꟷ(ch));
        }
    }
    fmt.Println(s, i, x);
}

internal static void main() {
    forms();
    boxedForms();
    fmt.Println(errs());
    targets();
    funcs();
    ref var y = ref heap<nint>(1, out var Ꮡy);
    fmt.Println(param(1, Ꮡy), y);
    var ch = new channel<@string>(2);
    fmt.Println(selects(ch));
    fmt.Println(boxedSelects(ch));
    ch.ᐸꟷ("a");
    ch.ᐸꟷ("b");
    fmt.Println(selects(ch));
    fmt.Println(boxedSelects(ch));
    globals();
    var (ᴛ1, ᴛ2) = gen((@string)"a", (@string)"b");
    fmt.Println(ᴛ1, ᴛ2);
    headers();
}

} // end main_package
