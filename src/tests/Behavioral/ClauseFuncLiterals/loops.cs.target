namespace go;

using fmt = fmt_package;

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

internal static void structCondCaptured() {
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
        if (!(ok(() => tʗ1.val(), 3))) break;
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
    for (nint i = 0; ok([GoFunc("intCond.func1")] () => i, 3); i++) {
        fmt.Println(i);
    }
}

internal static void continued() {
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

internal static void savedInCond() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    [GoFunc("savedInCond.func1")] bool keep(Func<nint> f) {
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
}

} // end main_package
