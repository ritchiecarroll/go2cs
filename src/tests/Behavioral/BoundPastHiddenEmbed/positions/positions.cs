global using fn = System.Func<nint>;

namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using slices = slices_package;
using lib = go.BoundPastHiddenEmbed.positions.lib_package;
using System.Runtime.CompilerServices;
using go.BoundPastHiddenEmbed.positions;
using iter = iter_package;
using ꓸꓸꓸfn = variadic<fn>;

partial class positions_package {

partial struct h {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.positions.lib_package.In> In;
}

partial struct rec {
    internal fn f;
    internal slice<fn> g;
}

internal static fn ret(h p) {
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    return [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ1.Read();
}

internal static (fn, Action) ret2(h p) {
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    var recvʗ2 = Ꮡ(p.In.Value);
    return ([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ1.Read(), recvʗ2.Inc);
}

internal static (fn f, error e) named(h p) {
    fn f = default;
    error e = default;

    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ1.Read();
    return (f, e);
}
internal static fn two(fn f, fn g) { return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("two.func1")] () => f() * 100 + g(); }
internal static fn id(fn f) { return f; }

internal static slice<fn> all;

internal static void add(params ꓸꓸꓸfn fsʗp) {
    var fs = fsʗp.sslice();

    all = appendꓸꓸꓸ(all, fs);
}

internal static partial void show(h p, @string name, params ꓸꓸꓸfn fsʗp) {
    var fs = fsʗp.sslice();

    p.In.Swap(999);
    foreach (var (_, f) in range(fs)) {
        fmt.Print(name, " ", f(), " ");
    }
    fmt.Println();
}

internal static h mk(nint n) { return new h(lib.NewIn(n)); }

internal static nint n0 = 0;

public static partial void Run() { GoFrame ᒐ = default; try {
    var p = mk(1);
    var evalᴛ1 = ret(p);
    show(p, "ret", evalᴛ1);
    p = mk(2);
    var (a, inc) = ret2(p);
    inc();
    var (b, _) = named(p);
    show(p, "ret2", a, b);
    p = mk(3);
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    var evalᴛ2 = id([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ1.Read());
    var recvʗ2 = builtin.boundEmbed(p.In.Value, "counter");
    var recvʗ3 = builtin.boundEmbed(p.In.Value, "counter");
    var r = new rec([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ2.Read(), new fn[]{[GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ3.Read(), evalᴛ2}.slice());
    show(p, "lit", r.f, r.g[0], r.g[1]);
    p = mk(4);
    var recvʗ4 = builtin.boundEmbed(p.In.Value, "counter");
    var m = new map<@string, fn>{["a"] = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ4.Read()};
    var recvʗ5 = builtin.boundEmbed(p.In.Value, "counter");
    m["b"] = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ5.Read();
    show(p, "map", m["a"], m["b"]);
    p = mk(5);
    {
        var recvʗ6 = builtin.boundEmbed(p.In.Value, "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ6.Read(); if (f() == 5) {
            show(p, "if", f);
        } else {
            var recvʗ7 = builtin.boundEmbed(p.In.Value, "counter");
            var gΔ1 = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ7.Read(); if (gΔ1() == 6) {
                fmt.Println("no");
            }
        }
    }
    p = mk(6);
    if (p.N == 0) {
    } else {
        var recvʗ8 = builtin.boundEmbed(p.In.Value, "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ8.Read(); if (true) {
            show(p, "elseif", f);
        }
    }
    p = mk(7);
    var recvʗ9 = builtin.boundEmbed(p.In.Value, "counter");
    for (var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ9.Read(); n0 < 1; n0++) {
        show(p, "for", f);
    }
    p = mk(8);
    nint n = 0;
    for (var f = (fn)default; n < 3; ) {
        if (f != nil) {
            p.Inc();
            fmt.Print("post ", f(), " ");
        }
        n++;
        var recvʗ10 = builtin.boundEmbed(p.In.Value, "counter");
        f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ10.Read();
    }
    fmt.Println();
    p = mk(9);
    for (;;) {
        var recvʗ11 = builtin.boundEmbed(p.In.Value, "counter");
        var recvʗ12 = builtin.boundEmbed(p.In.Value, "counter");
        if (!(two([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ11.Read(), [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ12.Read())() < 1111)) break;
        p.Inc();
    }
    fmt.Println("cond", p.In.Value.Read());
    p = mk(10);
    {
        var recvʗ13 = builtin.boundEmbed(p.In.Value, "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ13.Read();
        var recvʗ14 = builtin.boundEmbed(p.In.Value, "counter");
        switch (id([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ14.Read())()) {
        case var ᴛ when (builtin.boundEmbed(p.In.Value, "counter") is var recvʗ15 && ᴛ == id([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ15.Read())()): {
            show(p, "switch", f);
            break;
        }}
    }

    p = mk(11);
    var c = new channel<fn>(2);
    var recvʗ16 = builtin.boundEmbed(p.In.Value, "counter");
    c.ᐸꟷ([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ16.Read());
    var selᴛ1 = c;
    var recvʗ17 = builtin.boundEmbed(p.In.Value, "counter");
    var cᴛ1 = selᴛ1.ᐸꟷ([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ17.Read(), ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    var evalᴛ3 = ᐸꟷ(c);
    var evalᴛ4 = ᐸꟷ(c);
    show(p, "chan", evalᴛ3, evalᴛ4);
    p = mk(12);
    var fs = slices.Collect([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func1")] (Func<fn, bool> y) => {
        var recvʗ18 = builtin.boundEmbed(p.In.Value, "counter");
        _ = y([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ18.Read()) && (builtin.boundEmbed(p.In.Value, "counter") is var recvʗ19 && y([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ19.Read()));
    });
    show(p, "iter"u8, fs.ꓸꓸꓸ);
    p = mk(13);
    [GoFunc("Run.func2")] fn cl() {
        var recvʗ20 = builtin.boundEmbed(p.In.Value, "counter");
        return [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ20.Read();
    }
    var x = cl();
    show(p, "closure", x);
    p = mk(14);
    var recvʗ21 = builtin.boundEmbed(p.In.Value, "counter");
    var evalᴛ5 = id([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ21.Read());
    var evalᴛ6 = id(evalᴛ5);
    var recvʗ22 = builtin.boundEmbed(p.In.Value, "counter");
    add([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ22.Read(), evalᴛ6);
    show(p, "variadic"u8, all.ꓸꓸꓸ);
    p = mk(15);
    func([GoFunc("Run.func3")] () => { GoFrame ᒐ = default; try {
        var recvʗ23 = builtin.boundEmbed(p.In.Value, "counter");
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func3.1")] (fn f) => {
            show(p, "defer", f);
        }, [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ23.Read(), ref ᒐ);
        p.Inc();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    p = mk(16);
    var recvʗ24 = builtin.boundEmbed(p.In.Value, "counter");
    var q = two([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ24.Read(), [GoFunc("Run.func4")] () => p.In.Value.Read());
    p.In.Swap(17);
    fmt.Println("mixed", q());
    p = mk(18);
    var ok = p.N > 0 && (builtin.boundEmbed(p.In.Value, "counter") is var recvʗ25 && show2([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ25.Read())) || (builtin.boundEmbed(p.In.Value, "counter") is var recvʗ26 && show2([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ26.Read()));
    fmt.Println(ok);
    p = mk(19);
    array<fn> arr = new(2);
    var recvʗ27 = builtin.boundEmbed(p.In.Value, "counter");
    var recvʗ28 = builtin.boundEmbed(p.In.Value, "counter");
    (arr[1], arr[0]) = ([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ27.Read(), [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ28.Read());
    show(p, "arr"u8, arr[..].ꓸꓸꓸ);
    var ps = slice<h>([mk(20), mk(21)]);
    foreach (var i in range(len(ps))) {
        var recvʗ29 = builtin.boundEmbed(ps[i].In.Value, "counter");
        arr[i] = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ29.Read();
        var psʗ1 = ps;
        defer(Ꮡ(psʗ1[i].In.Value).Inc, ref ᒐ);
    }
    ps[0].In.Swap(0);
    ps[1] = mk(0);
    fmt.Println(arr[0](), arr[1]());

    var recvʗ30 = builtin.boundEmbed(p.In.Value, "counter");
    any e = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ30.Read();
    p.In.Swap(1);
    fmt.Println(e._ᶠ<fn>()());
    
    var g = ((Func<h, nint>)((p0) => p0.In.Value.Read()));
    fmt.Println(g(p), ((Func<ж<lib.In>, nint>)([GoWrapper("(*In).Read", "BoundPastHiddenEmbed/positions/lib")] (p0) => builtin.wrapperRecv(p0).Read()))(p.In));
L:
    for (nint i = 0; ; i++) {
        var recvʗ31 = builtin.boundEmbed(p.In.Value, "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/positions/lib")] () => recvʗ31.Read();
        switch (ᐧ) {
        case {} when i is 1: {
            p.Inc();
            fmt.Println("label", f());
            goto break_L;
            break;
        }}

continue_L:;
    }
break_L:;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial bool show2(fn f) {
    fmt.Print("and ", f(), " ");
    return false;
}

} // end positions_package
