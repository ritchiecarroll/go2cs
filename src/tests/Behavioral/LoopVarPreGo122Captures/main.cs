namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct T {
    internal nint n;
}

partial interface I {
    nint get();
}

internal static nint get(this T t) { return t.n; }

internal static void show(@string label, slice<Func<nint>> fs) {
    fmt.Print(label, ":");
    foreach (var (_, f) in range(fs)) {
        fmt.Print(" ", f());
    }
    fmt.Println();
}

internal static void main() {
    slice<Func<nint>> fs = default;
    {
        ж<T> p = default;
        foreach (var (_, vᴛ1) in range(slice<ж<T>>([Ꮡ(new T(1)), Ꮡ(new T(2))]))) {
            p = vᴛ1;

            var pʗ1 = p;
            fs = append(fs, [GoFunc("main.func1")] () => pʗ1.n);
        }
    }
    show("pointer element", fs);

    fs = default;
    {
        I x = default;
        foreach (var (_, vᴛ2) in range(slice<I>([new T(1), new T(2)]))) {
            x = vᴛ2;

            var xʗ1 = x;
            fs = append(fs, [GoFunc("main.func2")] () => xʗ1.get());
        }
    }
    show("interface element", fs);

    fs = default;
    {
        slice<nint> s = default;
        foreach (var (_, vᴛ3) in range(slice<slice<nint>>([[1], [2, 3]]))) {
            s = vᴛ3;

            var sʗ1 = s;
            fs = append(fs, [GoFunc("main.func3")] () => len(sʗ1));
        }
    }
    show("slice element", fs);

    fs = default;
    {
        map<@string, nint> m = default;
        foreach (var (_, vᴛ4) in range(slice<map<@string, nint>>([new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 2, ["b"] = 3}]))) {
            m = vᴛ4;

            var mʗ1 = m;
            fs = append(fs, [GoFunc("main.func4")] () => len(mʗ1));
        }
    }
    show("map element", fs);

    fs = default;
    {
        Func<nint> g = default;

        foreach (var (_, vᴛ5) in range(new Func<nint>[]{[GoFunc("main.func5")] () => 1, [GoFunc("main.func6")] () => 2}.slice())) {
            g = vᴛ5;

            var gʗ1 = g;
            fs = append(fs, [GoFunc("main.func7")] () => gʗ1());
        }
    }
    show("func element", fs);

    fs = default;
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ6) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ6;

            var tʗ1 = t;
            fs = append(fs, [GoFunc("main.func8")] () => tʗ1.n);
        }
    }
    show("struct element", fs);

    slice<Func<@string>> es = default;
    {
        error e = default;
        foreach (var (_, vᴛ7) in range(slice<error>([errors.New("a"), errors.New("b")]))) {
            e = vᴛ7;

            var eʗ1 = e;
            es = append(es, [GoFunc("main.func9")] () => eʗ1.Error());
        }
    }
    fmt.Println("error element:", es[0](), es[1]());

    fs = default;
    for (var p = (Ꮡ(new T(1))); p.n < 3; p = (Ꮡ(new T(p.n + 1)))) {
        var pʗ2 = p;
        fs = append(fs, [GoFunc("main.func10")] () => pʗ2.n);
    }
    show("three-clause pointer", fs);

    deferred();
    goroutines();

    slice<ж<nint>> ps = default;
    fs = default;
    {
        ref var v = ref heap(new nint(), out var Ꮡv);
        foreach (var (_, vᴛ8) in range(slice<nint>([1, 2]))) {
            v = vᴛ8;

            ps = append(ps, Ꮡv);
            var vʗ1 = v;
            fs = append(fs, [GoFunc("main.func11")] () => vʗ1);
        }
    }
    ps[0].Value = 9;
    show("address stored and captured", fs);

    fs = default;
    ref var i = ref heap<nint>(out var Ꮡi);
    for (i = 0; i < 2; i++) {
        var p = Ꮡi;
        var iʗ1 = i;
        var pʗ3 = p;
        fs = append(fs, [GoFunc("main.func12")] () => iʗ1 + pʗ3.Value);
    }
    show("three-clause boxed", fs);

    slice<Action> ws = default;
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ9) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ9;

            var tʗ2 = t;
            ws = append(ws, [GoFunc("main.func13")] () => {
                tʗ2.n += 10;
                fmt.Print(" ", tʗ2.n);
            });
        }
    }
    fmt.Print("closure writes:");
    foreach (var (_, w) in range(ws)) {
        w();
    }
    fmt.Println();

    perIteration();
}

internal static void deferred() {
    GoFrame ᒐ = default;
    try {
        fmt.Print("deferred:");
        defer(() => fmt.Println(), ref ᒐ);
        {
            ref var t = ref heap(new T(), out var Ꮡt);
            foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
                t = vᴛ1;

                var tʗ1 = t;
                defer([GoFunc("deferred.func1")] () => {
                    fmt.Print(" ", tʗ1.n);
                }, ref ᒐ);
            }
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goroutines() {
    var start = new channel<EmptyStruct>(0);
    var done = new channel<nint>(0);
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ1;

            var doneʗ1 = done;
            var startʗ1 = start;
            var tʗ1 = t;
            goǃ([GoFunc("goroutines.func1")] () => {
                ᐸꟷ(startʗ1);
                doneʗ1.ᐸꟷ(tʗ1.n);
            });
        }
    }
    close(start);
    nint a = ᐸꟷ(done);
    nint b = ᐸꟷ(done);
    fmt.Println("goroutines:", a, b);
}

} // end main_package
