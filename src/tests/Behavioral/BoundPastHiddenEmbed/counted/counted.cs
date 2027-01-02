namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.counted.lib_package;
using go.BoundPastHiddenEmbed.counted;

partial class counted_package {

partial struct h {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.counted.lib_package.In> In;
}
partial struct x {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.counted.lib_package.Row> Row;
}

internal static partial void deferred(h p) { GoFrame ᒐ = default; try {
    var pʗ1 = p;
    defer(Ꮡ(pʗ1.In.Value).Inc, ref ᒐ);
    var pʗ2 = p;
    defer(ᴛ0 => ᴛ0.Next(), Ꮡ(pʗ2.In.Value), ref ᒐ);
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    var old = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/counted/lib")] () => recvʗ1.Read();
    p.In.Swap(100);
    fmt.Println(old(), p.In.Value.Read());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void row(x p) { GoFrame ᒐ = default; try {
    var pʗ1 = p;
    defer(Ꮡ(builtin.nonnilEmbed(pʗ1.Row.Value, "cell", "Tally")).nilcheck().Bump, ref ᒐ);
    p.Row.Swap(50);
    fmt.Println(p.Get());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void Run() { GoFrame ᒐ = default; try {
    ref var p = ref heap<h>(new h(lib.NewIn(1)), out var Ꮡp);
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    var recvʗ2 = builtin.boundEmbed(p.In.Value, "counter");
    var read = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/counted/lib")] () => recvʗ1.Read();
    var add = [GoWrapper("counter.Add-fm", "BoundPastHiddenEmbed/counted/lib")] (nint p1) => recvʗ2.Add(p1);
    p.Inc();
    fmt.Println(read(), add(10), p.In.Value.Read());
    var recvʗ3 = Ꮡ(p.In.Value);
    var recvʗ4 = Ꮡ(p.In.Value);
    var inc = recvʗ3.Inc;
    var next = recvʗ4.Next;
    var recvʗ5 = builtin.boundEmbed(p.In.Value, "counter");
    var c = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/counted/lib")] () => recvʗ5.Read();
    p.In.Swap(7);
    inc();
    fmt.Println(next(), c(), p.In.Value.Read());
    deferred(p);
    fmt.Println(p.In.Value.Read());
    var r = new x(lib.NewRow(3));
    var recvʗ6 = Ꮡ(builtin.nonnilEmbed(r.Row.Value, "cell", "Tally")).nilcheck();
    var recvʗ7 = Ꮡ(builtin.nonnilEmbed(r.Row.Value, "cell", "Tally")).nilcheck();
    var bump = recvʗ6.Bump;
    var get = recvʗ7.Get;
    bump();
    r.Row.Swap(9);
    bump();
    fmt.Println(get(), r.Get());
    row(r);
    fmt.Println(r.Get());
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    var pʗ1 = p;
    goǃ([GoFunc("Run.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
        var pʗ2 = pʗ1;
        defer(Ꮡ(pʗ2.In.Value).Inc, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
    fmt.Println(p.In.Value.Read());
    h z = new h(Ꮡ(new lib.In()));
    defer([GoFunc("Run.func2")] () => {
        fmt.Println("nil", recover() != nil);
    }, ref ᒐ);
    var recvʗ8 = builtin.boundEmbed(z.In.Value, "counter");
    var g = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/counted/lib")] () => recvʗ8.Read();
    fmt.Println(g());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end counted_package
