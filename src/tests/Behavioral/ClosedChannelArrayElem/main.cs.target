namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct holder {
    internal array<nint> at = new(2);
}

/*[2]*/ partial struct feed /*chan array<nint>*/;

internal static channel<array<nint>> closed() {
    var c = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    close(c);
    return c;
}

internal static /*[2]*/ array<nint> take(/*<-*/channel<array<nint>> c) { return ᐸꟷ(c); }

internal static (T, bool) recv<T>(channel<T> c) {
    var (v, ok) = ᐸꟷ(c, ꟷ);
    return (v, ok);
}

internal static slice<T> /*all*/ drain<T>(/*<-*/channel<T> c) {
    slice<T> all = default;

    for (nint i = 0; i < 3; i++) {
        all = append(all, ᐸꟷ(c));
    }
    return all;
}

internal static partial void main() {
    var c = closed();
    var v = ᐸꟷ(c);
    fmt.Println(v, len(v), v == new nint[]{}.array(2));
    v[1] = 5;
    var (w, ok) = ᐸꟷ(c, ꟷ);
    fmt.Println(v, w, ok);
    w[0]++;
    fmt.Println(w.Clone(), ᐸꟷ(c));
    {
        var (x, okΔ1) = ᐸꟷ(c, ꟷ); if (!okΔ1) {
            (x[0], x[1]) = (1, 2);
            fmt.Println(x);
        }
    }
    array<nint> kept = array<nint>([8, 9]);
    kept.Assign(ᐸꟷ(c));
    kept[1]++;
    (var keptᴛ1, ok) = ᐸꟷ(c, ꟷ);
    kept.Assign(keptᴛ1);
    fmt.Println(kept, ok);

    var never = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var x): {
        x[1] = 3;
        fmt.Println("select", x);
        break;
    }}
    var cᴛ2 = c;
    var neverᴛ1 = never;
    switch (select(ᐸꟷ(cᴛ2, ꓸꓸꓸ), ᐸꟷ(neverᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ2.ꟷᐳ(out var x, out var okΔ2): {
        x[0] = 4;
        fmt.Println("select", x, okΔ2);
        break;
    }
    case 1 when neverᴛ1.ꟷᐳ(out _): {
        break;
    }}
    var cᴛ3 = c;
    switch (builtin.trySelect(ᐸꟷ(cᴛ3, ꓸꓸꓸ))) {
    case 0 when cᴛ3.ꟷᐳ(out var x, out var okΔ3): {
        x[0] = 6;
        fmt.Println("select", x, okΔ3);
        break;
    }
    default: {
        fmt.Println("default");
        break;
    }}
    var table = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2);
    var cᴛ4 = c;
    switch (select(ᐸꟷ(cᴛ4, ꓸꓸꓸ))) {
    case 0 when cᴛ4.ꟷᐳ(out var tableᴛ1): {
        table["k"] = tableᴛ1;
        fmt.Println(table.OrTypedNil(2L), len(table["k", () => new array<nint>(2)]));
        break;
    }}

    var b = new channel<array<nint>>(2, ChanCargo.Of(null, new nint[] { 2 }));
    b.ᐸꟷ(array<nint>([1, 2]));
    b.ᐸꟷ(array<nint>([3, 4]));
    close(b);
    fmt.Println(ᐸꟷ(b), ᐸꟷ(b), ᐸꟷ(b), cap(b));
    foreach (var x in b) {
        fmt.Println("not reached", x);
    }

    var (late, other) = (new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 })), new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 })));
    var results = GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2)), 2);
    ref var ready = ref heap(new Δsync.WaitGroup(), out var Ꮡready);
    ref var done = ref heap(new Δsync.WaitGroup(), out var Ꮡdone);
    Ꮡready.Add(3);
    Ꮡdone.Add(3);
    var lateʗ1 = late;
    var resultsʗ1 = results;
    goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡdone.Done, ref ᒐ);
        Ꮡready.Done();
        resultsʗ1[0].Assign(ᐸꟷ(lateʗ1));
        resultsʗ1[0][0]++;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var lateʗ2 = late;
    var otherʗ1 = other;
    var resultsʗ2 = results;
    goǃ([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡdone.Done, ref ᒐ);
        Ꮡready.Done();
        var lateᴛ1 = lateʗ2;
        var otherᴛ1 = otherʗ1;
        switch (select(ᐸꟷ(lateᴛ1, ꓸꓸꓸ), ᐸꟷ(otherᴛ1, ꓸꓸꓸ))) {
        case 0 when lateᴛ1.ꟷᐳ(out var xᴛ1): {
            ref var x = ref heap(xᴛ1, out var Ꮡx);
            x[1]++;
            resultsʗ2[1].Assign(x);
            break;
        }
        case 1 when otherᴛ1.ꟷᐳ(out _): {
            break;
        }}
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var lateʗ3 = late;
    var resultsʗ3 = results;
    goǃ([GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡdone.Done, ref ᒐ);
        Ꮡready.Done();
        ref var x = ref heap<array<nint>>(out var Ꮡx);
        (x, var okΔ4) = ᐸꟷ(lateʗ3, ꟷ);
        x[1] += len(x);
        resultsʗ3[2].Assign(x);
        fmt.Println("woken", okΔ4);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡready.Wait();
    close(late);
    Ꮡdone.Wait();
    fmt.Println(results.OrTypedNil(2L));

    fmt.Println(take(c.AsRecvOnly()), (drain(c.AsRecvOnly())).OrTypedNil(2L));
    (var g, ok) = recv(c);
    g[1] = 7;
    fmt.Println(g, ok);
    var f = new feed(0);
    close<array<nint>>(f);
    fmt.Println(ᐸꟷ<array<nint>>(f));
    var r = reflect.ValueOf(c.WithCargo(ChanCargo.Of(null, new nint[] { 2 })));
    (var z, ok) = r.Recv();
    fmt.Println(z.Len(), z.Interface(), ok);
    var m = reflect.MakeChan(reflect.TypeOf(c.WithCargo(ChanCargo.Of(null, new nint[] { 2 }))), 0);
    m.Close();
    (z, ok) = m.Recv();
    fmt.Println(z.Len(), z.Interface(), ok);
    (z, ok) = m.TryRecv();
    fmt.Println(z.Len(), z.Interface(), ok);
    (var chosen, z, ok) = reflect.Select([new(Dir: reflect.SelectRecv, Chan: m)]);
    fmt.Println(chosen, z.Len(), z.Interface(), ok, z.Type(), z.Type().Len(), m.Type());
    var sent = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    sent.ᐸꟷ(array<nint>([1, 2]));
    (z, ok) = reflect.ValueOf(sent.WithCargo(ChanCargo.Of(null, new nint[] { 2 }))).Recv();
    fmt.Println(z.Interface(), ok, z.Type(), z.Type().Len());
    var mc = m.Interface()._ᶜʰ<channel<array<nint>>>([GoChanDir.Both], dims: [2]);
    fmt.Println(ᐸꟷ(mc));

    var n = new channel<array<array<@string>>>(0, ChanCargo.Of(null, new nint[] { 2, 3 }));
    close(n);
    var deep = ᐸꟷ(n);
    deep[1][2] = "x";
    fmt.Printf("%q\n"u8, deep);
    var h = new channel<array<holder>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    close(h);
    var hs = ᐸꟷ(h);
    hs[1].at[0] = 1;
    fmt.Println(hs);
    var (p, s, ptr) = (new channel<pair>(0, ChanCargo.Of(null, new nint[] { 2 })), new channel<holder>(0), new channel<ж<array<nint>>>(0, ChanCargo.Of(null, new nint[] { 2 })));
    close(p);
    close(s);
    close(ptr);
    fmt.Println(ᐸꟷ(p), ᐸꟷ(s), ᐸꟷ(ptr) == nil);
}

} // end main_package
