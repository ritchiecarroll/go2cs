namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct T {
    internal nint n;
}

internal static nint val(this T t) { return t.n; }
internal static void inc(this ref T t, nint k) { t.n += k; }

internal static partial bool ok(Func<nint> f, nint lim) { return f() < lim; }

internal static partial void @do(Action f) { f(); }

internal static void structCond() {
    bool againᴛ1 = false;
    for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            t.n += 10;
        }
        if (!(ok([GoFunc("structCond.func1")] () => Ꮡt.Value.n, 30))) break;
        fmt.Println(t.n);
        tᴛ1 = t;
    }
}

internal static partial void structCondCaptured() {
    slice<Func<nint>> fs = default;
    bool againᴛ1 = false;
    for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            t.n += 10;
        }
        if (!(ok([GoFunc("structCondCaptured.func1")] () => Ꮡt.Value.n, 30))) break;
        fs = append(fs, [GoFunc("structCondCaptured.func2")] () => {
            Ꮡt.Value.n++;
            return Ꮡt.Value.n;
        });
        tᴛ1 = t;
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println(f(), f());
    }
}

internal static void structPost() {
    bool againᴛ1 = false;
    for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            @do([GoFunc("structPost.func1")] () => {
            Ꮡt.Value.n += 10;
        });
        }
        if (!(t.n < 30)) break;
        fmt.Println("post", t.n);
        tᴛ1 = t;
    }
}

internal static void structInitLit() {
    for ((var t, nint g) = ((new T(0)), 1); ; t.inc(g)) {
        var tʗ1 = t;
        if (!(ok([GoWrapper("T.val-fm")] () => tʗ1.val(), 3))) break;
        fmt.Println("mv", t.n);
    }
}

internal static void arr() {
    bool againᴛ1 = false;
    for (var aᴛ1 = array<nint>([0, 5]); ; againᴛ1 = true) {
        ref var a = ref heap<array<nint>>(out var Ꮡa);
        a = aᴛ1.Clone();
        if (againᴛ1) {
            a[0]++;
        }
        if (!(ok([GoFunc("arr.func1")] () => Ꮡa.Value[0], 3))) break;
        var p = Ꮡa;
        p.Value[1]++;
        fmt.Println(a);
        aᴛ1 = a.Clone();
    }
}

internal static void whileForm() {
    ref var t = ref heap<T>(new T(0), out var Ꮡt);
    while (ok([GoFunc("whileForm.func1")] () => Ꮡt.Value.n, 3)) {
        t.n++;
    }
    fmt.Println("while", t);
}

internal static void intCond() {
    bool againᴛ1 = false;
    for (nint iᴛ1 = 0; ; againᴛ1 = true) {
        var i = iᴛ1;
        if (againᴛ1) {
            i++;
        }
        if (!(ok([GoFunc("intCond.func1")] () => i, 3))) break;
        fmt.Println(i);
        iᴛ1 = i;
    }
}

internal static partial void continued() {
    slice<Func<nint>> fs = default;
    bool againᴛ1 = false;
    for ((nint iᴛ1, var tᴛ1) = (0, (new T(1))); ; againᴛ1 = true) {
        var i = iᴛ1;
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            (i, t.n) = (i + 1, t.n * 3);
        }
        if (!(ok([GoFunc("continued.func1")] () => Ꮡt.Value.n, 200))) break;
        if (i % 2 == 1) {
            t.n++;
            iᴛ1 = i;
            tᴛ1 = t;
            continue;
        }
        fs = append(fs, [GoFunc("continued.func2")] () => i * 1000 + Ꮡt.Value.n);
        t.n += 2;
        iᴛ1 = i;
        tᴛ1 = t;
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println(f());
    }
}

internal static void nested() {
outer:
    bool againᴛ1 = false;
    for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            @do([GoFunc("nested.func2")] () => {
            Ꮡt.Value.n++;
        });
        }
        if (!(ok([GoFunc("nested.func1")] () => Ꮡt.Value.n, 3))) break;
        bool againᴛ2 = false;
        for (var uᴛ1 = (new T(t.n)); ; againᴛ2 = true) {
            ref var u = ref heap<T>(out var Ꮡu);
            u = uᴛ1;
            if (againᴛ2) {
                @do([GoFunc("nested.func4")] () => {
                Ꮡu.Value.n += 2;
            });
            }
            if (!(ok([GoFunc("nested.func3")] () => Ꮡu.Value.n + Ꮡt.Value.n, 9))) break;
            switch (ᐧ) {
            case {} when u.n is 3: {
                uᴛ1 = u;
                continue;
                break;
            }
            case {} when u.n is > 4: {
                goto continue_outer;
                break;
            }}

            fmt.Println("nested", t.n, u.n);
            uᴛ1 = u;
        }
continue_outer:;
        tᴛ1 = t;
    }
break_outer:;
}

internal static void sliceCond() {
    bool againᴛ1 = false;
    for (var sᴛ1 = slice<nint>([]); ; againᴛ1 = true) {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        s = sᴛ1;
        if (againᴛ1) {
            s = append(s, len(s));
        }
        if (!(ok([GoFunc("sliceCond.func1")] () => len(Ꮡs.ValueSlot), 3))) break;
        fmt.Println(s);
        sᴛ1 = s;
    }
}

internal static partial void savedInCond() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("savedInCond.func1")] bool keep(Func<nint> f) {
        Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, f);
        return f() < 2;
    }
    bool againᴛ1 = false;
    for (var tᴛ1 = (new T(0)); ; againᴛ1 = true) {
        ref var t = ref heap<T>(out var Ꮡt);
        t = tᴛ1;
        if (againᴛ1) {
            t.n++;
        }
        if (!(keep([GoFunc("savedInCond.func2")] () => Ꮡt.Value.n))) break;
        t.n += 0;
        tᴛ1 = t;
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println("saved", f());
    }
}

internal static partial void savedBasic() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("savedBasic.func1")] bool keep(Func<nint> f, nint lim) {
        Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, f);
        return f() < lim;
    }
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("savedBasic.func2")] void show(@string name) {
        fmt.Print("saved ", name);
        foreach (var (_, f) in range(Ꮡfs.ValueSlot)) {
            fmt.Print(" ", f());
        }
        fmt.Println();
        Ꮡfs.ValueSlot = default;
    }
    bool againᴛ1 = false;
    for (nint iᴛ1 = 0; ; againᴛ1 = true) {
        var i = iᴛ1;
        if (againᴛ1) {
            i++;
        }
        if (!(keep([GoFunc("savedBasic.func3")] () => i, 2))) break;
        iᴛ1 = i;
    }
    show("int");
    bool againᴛ2 = false;
    for (nint iᴛ2 = 0; ; againᴛ2 = true) {
        var i = iᴛ2;
        if (againᴛ2) {
            i++;
        }
        if (!(keep([GoFunc("savedBasic.func4")] () => i, 2))) break;
        if (i == 1) {
            i += 5;
        }
        iᴛ2 = i;
    }
    show("int written");
    bool againᴛ3 = false;
    for (nint iᴛ3 = 0; ; againᴛ3 = true) {
        var i = iᴛ3;
        if (againᴛ3) {
            keep([GoFunc("savedBasic.func5")] () => i, 0);
        }
        if (!(i < 3)) break;
        i++;
        iᴛ3 = i;
    }
    show("post");
    bool againᴛ4 = false;
    for (@string sᴛ1 = "a"; ; againᴛ4 = true) {
        var s = sᴛ1;
        if (againᴛ4) {
            s += "b"u8;
        }
        if (!(keep([GoFunc("savedBasic.func6")] () => len(s), 3))) break;
        fs = append(fs, [GoFunc("savedBasic.func7")] () => 10 * len(s));
        sᴛ1 = s;
    }
    show("string");
    bool againᴛ5 = false;
    for ((nint iᴛ4, nint jᴛ1) = (0, 10); ; againᴛ5 = true) {
        var i = iᴛ4;
        ref var j = ref heap<nint>(out var Ꮡj);
        j = jᴛ1;
        if (againᴛ5) {
            (i, j) = (i + 2, j - 1);
        }
        if (!(keep([GoFunc("savedBasic.func8")] () => i + Ꮡj.Value, 13))) break;
        var q = Ꮡj;
        _ = q;
        iᴛ4 = i;
        jᴛ1 = j;
    }
    show("pair");
    bool againᴛ6 = false;
    for (nint iᴛ5 = 0; ; againᴛ6 = true) {
        var i = iᴛ5;
        if (againᴛ6) {
            func([GoFunc("savedBasic.func9")] () => {
            i++;
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("savedBasic.func9.1")] () => i);
        })();
        }
        if (!(i < 5)) break;
        if (i % 2 == 0) {
            iᴛ5 = i;
            continue;
        }
        fs = append(fs, [GoFunc("savedBasic.func10")] () => 100 + i);
        iᴛ5 = i;
    }
    show("post write");
outer:
    bool againᴛ7 = false;
    for (nint iᴛ6 = 0; ; againᴛ7 = true) {
        var i = iᴛ6;
        if (againᴛ7) {
            i++;
        }
        if (!(keep([GoFunc("savedBasic.func11")] () => i, 3))) break;
        bool againᴛ8 = false;
        for (nint jᴛ2 = 0; ; againᴛ8 = true) {
            var j = jᴛ2;
            if (againᴛ8) {
                j++;
            }
            if (!(keep([GoFunc("savedBasic.func12")] () => 10 * i + j, 100))) break;
            if (j == i) {
                goto continue_outer;
            }
            if (i == 2) {
                goto break_outer;
            }
            jᴛ2 = j;
        }
continue_outer:;
        iᴛ6 = i;
    }
break_outer:;
    show("nested");
}

internal static void forClauses() {
    structCond();
    structCondCaptured();
    structPost();
    structInitLit();
    arr();
    whileForm();
    intCond();
    continued();
    nested();
    sliceCond();
    savedInCond();
    savedBasic();
}

} // end main_package
