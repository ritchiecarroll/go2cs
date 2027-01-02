namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.deeper.lib_package;
using System.Runtime.CompilerServices;
using go.BoundPastHiddenEmbed.deeper;

partial class deeper_package {

partial struct h {
    /*embed*/ public go.BoundPastHiddenEmbed.deeper.lib_package.Two Two;
}
partial struct hp {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.deeper.lib_package.Mixed> Mixed;
}
partial struct hn {
    /*embed*/ public go.BoundPastHiddenEmbed.deeper.lib_package.Named Named;
}

// Go method set entry for the promoted 'Named.Hid()'
internal static @string Hid⁔(/*this*/ hn recvᴛ) => recvᴛ.Named.Hid();
partial struct hb {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.deeper.lib_package.Box<nint>> Box;
}
partial struct hg<T> {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.deeper.lib_package.Box<T>> Box;
}

internal static readonly ж<lib.Two> Ꮡpkg = new StaticBox<lib.Two>(lib.NewTwo(70));
internal static ref lib.Two pkg => ref ((StaticBox<lib.Two>)Ꮡpkg).ValueSlot;
internal static lib.Two recvᴛ1ʗ = builtin.boundEmbed(pkg, "mid", "counter");
internal static Func<@string> pkgRead = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvᴛ1ʗ.Read();
internal static ж<lib.Two> recvᴛ2ʗ = Ꮡ(builtin.boundEmbed(pkg, "mid"));
internal static Func<nint, nint> pkgInc = recvᴛ2ʗ.Inc;

internal static partial void two() { GoFrame ᒐ = default; try {
    var t = new h(lib.NewTwo(1));
    var recvʗ1 = builtin.boundEmbed(t.Two, "mid", "counter");
    var recvʗ2 = Ꮡ(builtin.boundEmbed(t.Two, "mid"));
    var read = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ1.Read();
    var inc = recvʗ2.Inc;
    t.Inc(4);
    fmt.Println(read(), t.Two.Read());
    t.Two.SwapLow(20);
    fmt.Println(inc(1), t.Two.Read());
    t.Two.SwapHigh(30);
    fmt.Println(inc(1), t.Two.Read(), read());
    ref var d = ref heap<lib.Two>(lib.NewTwo(5), out var Ꮡd);
    var p = Ꮡd;
    var recvʗ3 = builtin.boundEmbed(p.Value, "mid", "counter");
    var r2 = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ3.Read();
    var pʗ1 = p;
    defer(Ꮡ(builtin.boundEmbed(pʗ1.Value, "mid")).Inc, (nint)1, ref ᒐ);
    var pʗ2 = p;
    var recvʗ4 = builtin.boundEmbed(p.Value, "mid", "counter");
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("two.func1")] (Func<@string> s) => {
        fmt.Println("deferred", s(), pʗ2.Read());
    }, [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ4.Read(), ref ᒐ);
    p.Inc(3);
    p.SwapHigh(9);
    fmt.Println(r2(), p.Read());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void mixed() { GoFrame ᒐ = default; try {
    ref var m = ref heap<hp>(new hp(func([GoFunc("mixed.func1")] ж<lib.Mixed> () => {
        ref var mΔ1 = ref heap<lib.Mixed>(lib.NewMixed(2), out var ᏑmΔ1);
        return ᏑmΔ1;
    })()), out var Ꮡm);
    var recvʗ1 = builtin.boundEmbed(m.Mixed.Value, "wrap", "low", "counter");
    var recvʗ2 = Ꮡ(builtin.nonnilEmbed(m.Mixed.Value, "wrap", "low", "counter")).nilcheck();
    var r = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ1.Read();
    var i = recvʗ2.Inc;
    i(5);
    fmt.Println(r(), m.Mixed.Value.Read());
    m.Mixed.Swap(40);
    fmt.Println(i(1), r(), m.Mixed.Value.Read());
    foreach (var k in range(2)) {
        var mʗ1 = m;
        defer(Ꮡ(builtin.nonnilEmbed(mʗ1.Mixed.Value, "wrap", "low", "counter")).nilcheck().Inc, k, ref ᒐ);
        var mʗ2 = m;
        defer([GoFunc("mixed.func2")] () => {
            fmt.Println(mʗ2.Mixed.Value.Read());
        }, ref ᒐ);
    }
    bool ok = m.N > 0 && m.Mixed.Value.Read() != ""u8 && (builtin.boundEmbed(m.Mixed.Value, "wrap", "low", "counter") is var recvʗ3 && call([GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ3.Read()) != ""u8);
    fmt.Println(ok);
    var c = new channel<nint>(0);
    var cʗ1 = c;
    var recvʗ4 = Ꮡ(builtin.nonnilEmbed(m.Mixed.Value, "wrap", "low", "counter")).nilcheck();
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("mixed.func3")] (Func<nint, nint> f) => {
        cʗ1.ᐸꟷ(f(1));
    }, recvʗ4.Inc);
    fmt.Println(ᐸꟷ(c));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string call(Func<@string> f) { return f(); }

internal static partial void named() { GoFrame ᒐ = default; try {
    ref var n = ref heap<hn>(new hn(lib.NewNamed("a")), out var Ꮡn);
    var f = builtin.boundEmbed(n.Named, "holder", "Namer").Name;
    var g = builtin.boundEmbed(n.Named, "holder2", "hidden").Hid;
    var d = builtin.boundEmbed(n.Named, "holder", "Namer").Name;
    defer(ᴛ1 => fmt.Println(ᴛ1), n.Name("x"), ref ᒐ);
    defer(show, builtin.boundEmbed(n.Named, "holder", "Namer").Name, ref ᒐ);
    n.Named.Set("b");
    fmt.Println(f("1"), g(), d("2"), n.Name("3"), n.Named.Hid());
    var e = ((Func<lib.Named, @string, @string>)((p0, p1) => p0.Name(p1)));
    fmt.Println(e(n.Named, "e"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void show(Func<@string, @string> f) { fmt.Println("show", f("y")); }

internal static partial void gen<T>(T a, T b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    var x = new hg<T>(lib.NewBox(a));
    var recvʗ1 = builtin.boundEmbed(x.Box.Value, "cell");
    var recvʗ2 = Ꮡ(x.Box.Value);
    var get = [GoWrapper("gen[...].func1")] () => recvʗ1.Get();
    var put = recvʗ2.Put;
    x.Put(b);
    fmt.Println((get()).OrTypedNilOf(), (x.Box.Value.Get()).OrTypedNilOf());
    x.Box.Swap(a);
    put(a);
    fmt.Println((get()).OrTypedNilOf(), (x.Box.Value.Get()).OrTypedNilOf());
}

internal static partial void box() {
    var x = new hb(lib.NewBox((nint)1));
    var recvʗ1 = builtin.boundEmbed(x.Box.Value, "cell");
    var recvʗ2 = Ꮡ(x.Box.Value);
    var get = [GoWrapper("cell[...].Get-fm", "BoundPastHiddenEmbed/deeper/lib", TypeArguments = "int")] () => recvʗ1.Get();
    var put = recvʗ2.Put;
    x.Put(2);
    fmt.Println(get(), x.Box.Value.Get());
    x.Box.Swap(3);
    put(4);
    fmt.Println(get(), x.Box.Value.Get());
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
    fmt.Println(name, "bound");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nils() {
    @try("zero two", [GoFunc("nils.func1")] () => {
        lib.Two t = new(nil);
        var recvʗ1 = builtin.boundEmbed(t, "mid", "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ1.Read();
        _ = f;
    });
    @try("zero two inc", [GoFunc("nils.func2")] () => {
        lib.Two t = new(nil);
        var recvʗ2 = Ꮡ(builtin.boundEmbed(t, "mid"));
        var f = recvʗ2.Inc;
        _ = f;
    });
    @try("nil mixed", [GoFunc("nils.func3")] () => {
        hp m = new(nil);
        var recvʗ3 = builtin.boundEmbed(m.Mixed.Value, "wrap", "low", "counter");
        var f = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/deeper/lib")] () => recvʗ3.Read();
        _ = f;
    });
    @try("zero mixed inc", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nils.func4")] () => {
        lib.Mixed m = new(nil);
        var recvʗ4 = Ꮡ(builtin.nonnilEmbed(m, "wrap", "low", "counter")).nilcheck();
        var f = recvʗ4.Inc;
        fmt.Println("ok");
        f(1);
    });
    @try("zero named", [GoFunc("nils.func5")] () => {
        lib.Named n = new(nil);
        var f = builtin.nonnil(builtin.boundEmbed(n, "holder", "Namer")).Name;
        _ = f;
    });
    @try("zero box", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nils.func6")] () => {
        var b = Ꮡ(new lib.Box<nint>());
        var recvʗ5 = Ꮡ(b.Value);
        
        var bʗ1 = b;
        var f = [GoWrapper("(*cell[...]).Put-fm", "BoundPastHiddenEmbed/deeper/lib", TypeArguments = "int")] (nint p1) => recvʗ5.Put(p1);
        fmt.Println("ok");
        f(1);
    });
    @try("defer nil", [GoFunc("nils.func7")] () => { GoFrame ᒐ = default; try {
        var b = Ꮡ(new lib.Box<nint>());
        var bʗ2 = b;
        defer(Ꮡ(bʗ2.Value).Put, (nint)1, ref ᒐ);
        fmt.Println("before");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

public static partial void Run() {
    two();
    mixed();
    named();
    gen((@string)"p", (@string)"q");
    box();
    nils();
    pkg.Inc(1);
    pkgInc(2);
    fmt.Println(pkgRead(), pkg.Read());
}

} // end deeper_package
