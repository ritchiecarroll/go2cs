namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct key {
    internal nint n;
}

internal static (nint, error) join(this ref key k, nint other) { return (k.n * 100 + other, default); }
internal static nint @public(this ref key k) { return k.n + 1; }

partial struct cell {
    internal nint f;
    internal array<nint> a = new(2);
}

[MethodImpl(MethodImplOptions.NoInlining)] internal static void initΔ2() {
    [GoFunc("init.2.func1")] @string both(any a, any b) => fmt.Sprint(a, " ", b);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func2")] void run(@string name, Func<@string> f) {
        fmt.Println(name, f());
    }

    var (mine, theirs) = (Ꮡ(new key(1)), Ꮡ(new key(2)));
    nint @base = 5;
    var bothʗ1 = both;
    var mineʗ1 = mine;
    var theirsʗ1 = theirs;
    run("read, call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func3")] () => {
        var (v, err) = mineʗ1.join(theirsʗ1.@public());
        return bothʗ1(v, err);
    });
    var bothʗ2 = both;
    var theirsʗ2 = theirs;
    run("read, argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func4")] () => bothʗ2(@base, theirsʗ2.@public()));
    var bothʗ3 = both;
    var runʗ1 = run;
    var theirsʗ3 = theirs;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func5")] (nint param) => {
        var bothʗ4 = bothʗ3;
        var theirsʗ4 = theirsʗ3;
        runʗ1("read, parameter", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func5.1")] () => bothʗ4(param, theirsʗ4.@public()));
    })(6);

    foreach (var (i, each) in range(slice<nint>([7, 8]))) {
        var bothʗ5 = both;
        var theirsʗ5 = theirs;
        run("read, range", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func6")] () => bothʗ5(i * 10 + each, theirsʗ5.@public()));
    }

    switch (((any)@base).type()) {
    case nint chosen: {
        var bothʗ6 = both;
        var theirsʗ6 = theirs;
        run("read, case", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func7")] () => bothʗ6(chosen, theirsʗ6.@public()));
        break;
    }}

    var ready = new channel<bool>(0);
    nint start = 1;
    var done = new channel<nint>(0);
    var @out = new channel<@string>(0);
    var bothʗ7 = both;
    var doneʗ1 = done;
    var outʗ1 = @out;
    var readyʗ1 = ready;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func8")] () => {
        readyʗ1.ᐸꟷ(true);
        var evalᴛ1 = ᐸꟷ(doneʗ1);
        outʗ1.ᐸꟷ(bothʗ7(start, evalᴛ1));
    });
    ᐸꟷ(ready);
    start = 2;
    done.ᐸꟷ(3);
    fmt.Println("write outside", ᐸꟷ(@out));

    nint n = 1;
    ref var c = ref heap<cell>(out var Ꮡc);
    c = new cell(f: 1);
    nint reused = 1;
    var bothʗ8 = both;
    run("store", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func9")] () => {
        var evalᴛ2 = func([GoFunc("init.2.func9.1")] nint () => {
            n = 2;
            return 0;
        })();
        return bothʗ8(n, evalᴛ2);
    });
    var bothʗ9 = both;
    run("op store", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func10")] () => {
        var evalᴛ3 = func([GoFunc("init.2.func10.1")] nint () => {
            n += 5;
            return 0;
        })();
        return bothʗ9(n, evalᴛ3);
    });
    var bothʗ10 = both;
    run("increment", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func11")] () => {
        var evalᴛ4 = func([GoFunc("init.2.func11.1")] nint () => {
            n++;
            return 0;
        })();
        return bothʗ10(n, evalᴛ4);
    });
    var bothʗ11 = both;
    run("field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func12")] () => {
        var evalᴛ5 = func([GoFunc("init.2.func12.1")] nint () => {
            Ꮡc.Value.f = 9;
            return 0;
        })();
        return bothʗ11(Ꮡc.Value.ΔClone(), evalᴛ5);
    });
    var bothʗ12 = both;
    run("array element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func13")] () => {
        var evalᴛ6 = func([GoFunc("init.2.func13.1")] nint () => {
            Ꮡc.Value.a[1] = 9;
            return 0;
        })();
        return bothʗ12(Ꮡc.Value.a[1], evalᴛ6);
    });
    var bothʗ13 = both;
    run("range", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func14")] () => {
        var evalᴛ7 = func([GoFunc("init.2.func14.1")] nint () => {
            foreach (var iᴛ1 in range(4)) {
                n = iᴛ1;
            }
            return 0;
        })();
        return bothʗ13(n, evalᴛ7);
    });
    var bothʗ14 = both;
    run("select", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func15")] () => {
        var evalᴛ8 = func([GoFunc("init.2.func15.1")] nint () => {
            var one = new channel<nint>(1);
            one.ᐸꟷ(44);
            var oneᴛ1 = one;
            switch (select(ᐸꟷ(oneᴛ1, ꓸꓸꓸ))) {
            case 0 when oneᴛ1.ꟷᐳ(out n): {
                break;
            }}
            return 0;
        })();
        return bothʗ14(n, evalᴛ8);
    });
    var bothʗ15 = both;
    run("two on the left", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func16")] () => {
        var evalᴛ9 = func([GoFunc("init.2.func16.1")] nint () => {
            (n, Ꮡc.Value.f) = (Ꮡc.Value.f, n);
            return 0;
        })();
        return bothʗ15(n, evalᴛ9);
    });

    var bothʗ16 = both;
    var doneʗ2 = done;
    var outʗ2 = @out;
    var readyʗ2 = ready;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func17")] () => {
        readyʗ2.ᐸꟷ(true);
        var evalᴛ10 = ᐸꟷ(doneʗ2);
        outʗ2.ᐸꟷ(bothʗ16(reused, evalᴛ10));
    });
    ᐸꟷ(ready);
    reused = 2;
    nint fresh = 4;
    done.ᐸꟷ(fresh);
    fmt.Println("reused by :=", ᐸꟷ(@out));

    var bothʗ17 = both;
    var theirsʗ7 = theirs;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func18")] nint () => { nint result = default; GoFrame ᒐ = default; try {
        var bothʗ18 = bothʗ17;
        var theirsʗ8 = theirsʗ7;
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func18.1")] () => {
            var evalᴛ11 = theirsʗ8.@public();
            fmt.Println("named result", bothʗ18(result, evalᴛ11));
        }, ref ᒐ);
        result = 12; goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return result; })();
}

} // end main_package
