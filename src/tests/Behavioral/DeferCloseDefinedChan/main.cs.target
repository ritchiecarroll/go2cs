namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

partial struct CI /*chan nint*/;
partial struct CS /*chan<- @string*/;
partial struct CSt /*chan EmptyStruct*/;
partial struct M /*map[@string, nint]*/;
partial struct L /*[]nint*/;
partial struct H {
    internal CI c;
    internal CSt done;
    internal M m;
}

internal static void run(this ж<H> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    defer(ᴛ1 => close<EmptyStruct>(ᴛ1), h.done, ref ᒐ);
    defer(ᴛ1 => close<nint>(ᴛ1), h.c, ref ᒐ);
    h.c.ᐸꟷ(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static CI gen(nint n) { GoFrame ᒐ = default; try {
    var c = new CI(n);
    defer(ᴛ1 => close<nint>(ᴛ1), c, ref ᒐ);
    foreach (var i in range(n)) {
        c.ᐸꟷ(i);
    }
    return c;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void send(CS c) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => close<@string>(ᴛ1), c, ref ᒐ);
    c.ᐸꟷ("a");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<bool> /*r*/ swap() {
    slice<bool> r = default;

    var (a, b) = (new CI(1), new CI(1));
    ref var c = ref heap<CI>(a, out var Ꮡc);
    var bʗ1 = b;
    func([GoFunc("swap.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close<nint>(ᴛ1), Ꮡc.ValueSlot, ref ᒐ);
        Ꮡc.ValueSlot = bʗ1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var (_, ok) = ᐸꟷ<nint>(a, ꟷ);
    r = append(r, ok);
    var bᴛ1 = b;
    switch (builtin.trySelect(ᐸꟷ<nint>(bᴛ1, ꓸꓸꓸ))) {
    case 0 when bᴛ1.ꟷᐳ(out _): {
        r = append(r, true);
        break;
    }
    default: {
        r = append(r, false);
        break;
    }}
    return r;
}

internal static partial void main() {
    foreach (var v in gen(3)) {
        fmt.Println(v);
    }
    var h = Ꮡ(new H(new CI(1), new CSt(0), new M(new map<@string, nint>{["a"] = 1, ["b"] = 2})));
    var hʗ1 = h;
    goǃ(hʗ1.run);
    ᐸꟷ<EmptyStruct>(h.done);
    fmt.Println(ᐸꟷ<nint>(h.c));
    var s = new channel<@string>(1);
    send(s);
    var (x, ok) = ᐸꟷ(s, ꟷ);
    var (y, ok2) = ᐸꟷ(s, ꟷ);
    fmt.Println(x, ok, y, ok2, swap());
    var d = new CSt(0);
    goǃ(ᴛ1 => close<EmptyStruct>(ᴛ1), d);
    ᐸꟷ<EmptyStruct>(d);
    var hʗ2 = h;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer((ᴛ1, ᴛ2) => delete(ᴛ1, ᴛ2), hʗ2.m, (@string)"a", ref ᒐ);
        defer(ᴛ1 => fmt.Println(ᴛ1), len(hʗ2.m), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(h.m);
    var l = new L(new nint[]{1, 2, 3}.slice());
    var lʗ1 = l;
    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => clear(ᴛ1), lʗ1[1..], ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(l);
    var hʗ3 = h;
    func([GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => clear(ᴛ1), hʗ3.m, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(len(h.m));
    func([GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func4.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        defer(ᴛ1 => close<nint>(ᴛ1), ((CI)default), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var dʗ1 = d;
    func([GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func5.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        defer(ᴛ1 => close<EmptyStruct>(ᴛ1), dʗ1, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    var t = slice<CI>([new CI(0)]);
    var tʗ1 = t;
    goǃ([GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        defer(ᴛ1 => close<nint>(ᴛ1), tʗ1[0], ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    (_, ok) = ᐸꟷ<nint>(t[0], ꟷ);
    fmt.Println(ok);
}

} // end main_package
