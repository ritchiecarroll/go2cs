namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct T {
    internal nint n;
}

partial interface I {
    nint get();
}

internal static nint get(this T t) { return t.n; }

internal static partial void show(@string label, slice<Func<nint>> fs) {
    fmt.Print(label, ":");
    foreach (var (_, f) in range(fs)) {
        fmt.Print(" ", f());
    }
    fmt.Println();
}

internal static partial void main() {
    slice<Func<nint>> fs = default;
    {
        ref var p = ref heap<ж<T>>(out var Ꮡp);
        foreach (var (_, vᴛ1) in range(slice<ж<T>>([Ꮡ(new T(1)), Ꮡ(new T(2))]))) {
            p = vᴛ1;

            fs = append(fs, [GoFunc("main.func1")] () => Ꮡp.ValueSlot.n);
        }
    }
    show("pointer element", fs);

    fs = default;
    {
        ref var x = ref heap<I>(out var Ꮡx);
        foreach (var (_, vᴛ2) in range(slice<I>([new T(1), new T(2)]))) {
            x = vᴛ2;

            fs = append(fs, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => Ꮡx.ValueSlot.get());
        }
    }
    show("interface element", fs);

    fs = default;
    {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        foreach (var (_, vᴛ3) in range(slice<slice<nint>>([[1], [2, 3]]))) {
            s = vᴛ3;

            fs = append(fs, [GoFunc("main.func3")] () => len(Ꮡs.ValueSlot));
        }
    }
    show("slice element", fs);

    fs = default;
    {
        ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
        foreach (var (_, vᴛ4) in range(slice<map<@string, nint>>([new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 2, ["b"] = 3}]))) {
            m = vᴛ4;

            fs = append(fs, [GoFunc("main.func4")] () => len(Ꮡm.ValueSlot));
        }
    }
    show("map element", fs);

    fs = default;
    {
        ref var g = ref heap<Func<nint>>(out var Ꮡg);
        foreach (var (_, vᴛ5) in range(new Func<nint>[]{[GoFunc("main.func5")] () => 1, [GoFunc("main.func6")] () => 2}.slice())) {
            g = vᴛ5;

            fs = append(fs, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => Ꮡg.ValueSlot());
        }
    }
    show("func element", fs);

    fs = default;
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ6) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ6;

            fs = append(fs, [GoFunc("main.func8")] () => Ꮡt.Value.n);
        }
    }
    show("struct element", fs);

    slice<Func<@string>> es = default;
    {
        ref var e = ref heap<error>(out var Ꮡe);
        foreach (var (_, vᴛ7) in range(slice<error>([errors.New("a"), errors.New("b")]))) {
            e = vᴛ7;

            es = append(es, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => Ꮡe.ValueSlot.Error());
        }
    }
    fmt.Println("error element:", es[0](), es[1]());

    fs = default;
    {
        ref var p = ref heap<ж<T>>(out var Ꮡp);
        for (p = (Ꮡ(new T(1))); p.n < 3; p = (Ꮡ(new T(p.n + 1)))) {
            fs = append(fs, [GoFunc("main.func10")] () => Ꮡp.ValueSlot.n);
        }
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
            fs = append(fs, [GoFunc("main.func11")] () => Ꮡv.Value);
        }
    }
    ps[0].Value = 9;
    show("address stored and captured", fs);

    fs = default;
    {
        ref var i = ref heap<nint>(out var Ꮡi);
        for (i = 0; i < 2; i++) {
            var p = Ꮡi;
            var pʗ1 = p;
            fs = append(fs, [GoFunc("main.func12")] () => Ꮡi.Value + pʗ1.Value);
        }
    }
    show("three-clause boxed", fs);

    slice<Action> ws = default;
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ9) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ9;

            ws = append(ws, [GoFunc("main.func13")] () => {
                Ꮡt.Value.n += 10;
                fmt.Print(" ", Ꮡt.Value.n);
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

internal static void deferred() { GoFrame ᒐ = default; try {
    fmt.Print("deferred:");
    defer(() => fmt.Println(), ref ᒐ);
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ1;

            defer([GoFunc("deferred.func1")] () => {
                fmt.Print(" ", Ꮡt.Value.n);
            }, ref ᒐ);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goroutines() {
    var start = new channel<EmptyStruct>(0);
    var done = new channel<nint>(0);
    {
        ref var t = ref heap(new T(), out var Ꮡt);
        foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
            t = vᴛ1;

            var doneʗ1 = done;
            var startʗ1 = start;
            goǃ([GoFunc("goroutines.func1")] () => {
                ᐸꟷ(startʗ1);
                doneʗ1.ᐸꟷ(Ꮡt.Value.n);
            });
        }
    }
    close(start);
    nint a = ᐸꟷ(done);
    nint b = ᐸꟷ(done);
    fmt.Println("goroutines:", a, b);
}

} // end main_package
