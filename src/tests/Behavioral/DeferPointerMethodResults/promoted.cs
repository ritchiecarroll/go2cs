namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct @base {
    internal nint n;
}

internal static error Flush(this ref @base b) {
    b.n++;
    fmt.Println("flush", b.n);
    return default;
}

internal static void Many(this ref @base b, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    b.n++;
    fmt.Println("many", xs, b.n);
}

internal static void Close(this ref @base b) {
    b.n++;
    fmt.Println("close", b.n);
}

internal static error Send(this ref @base b, channel<@string> c) {
    c.ᐸꟷ(fmt.Sprint("sent ", b.n));
    return default;
}

partial struct conn {
    internal nint id;
    /*embed*/ internal @base @base;
}

partial struct server {
    /*embed*/ internal conn conn;
}

partial struct link {
    internal conn c;
    internal server s;
}

partial struct owner {
    internal ж<link> l;
}

internal static void elements() { GoFrame ᒐ = default; try {
    var s = slice<conn>([new(@base: new @base(10)), new(@base: new @base(20))]);
    ref var a = ref heap<array<server>>(array<server>([new(new conn(@base: new @base(30))), new(new conn(@base: new @base(40)))]), out var Ꮡa);
    nint i = 1;
    var sʗ1 = s;
    defer(ᴛ0 => ᴛ0.Flush(), Ꮡ(sʗ1, i).of(conn.Ꮡbase), ref ᒐ);
    var sʗ2 = s;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Many(ᴛ1, ᴛ2), Ꮡ(sʗ2, i).of(conn.Ꮡbase), 1, 2, ref ᒐ);
    var sʗ3 = s;
    defer(ᴛ0 => ᴛ0.Many(), Ꮡ(sʗ3, i).of(conn.Ꮡbase), ref ᒐ);
    var sʗ4 = s;
    defer(Ꮡ(sʗ4, i).of(conn.Ꮡbase).Close, ref ᒐ);
    defer(ᴛ0 => ᴛ0.Flush(), Ꮡa.at<server>(i).of(server.Ꮡbase), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.Many(ᴛ1), Ꮡa.at<server>(i).Ꮡconn.of(conn.Ꮡbase), 3, ref ᒐ);
    i = 0;
    s[1].n = 50;
    s = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pointers(ж<link> Ꮡp) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    ref var o = ref heap<owner>(new owner(l: Ꮡp), out var Ꮡo);
    var oʗ1 = o;
    defer(ᴛ0 => ᴛ0.Flush(), oʗ1.l.Ꮡc.of(conn.Ꮡbase), ref ᒐ);
    var oʗ2 = o;
    defer((ᴛ0, ᴛ1) => ᴛ0.Many(ᴛ1), oʗ2.l.Ꮡs.of(server.Ꮡbase), 4, ref ᒐ);
    defer(ᴛ0 => ᴛ0.Flush(), Ꮡp.Ꮡc.of(conn.Ꮡbase), ref ᒐ);
    defer(Ꮡp.Ꮡs.of(server.Ꮡbase).Close, ref ᒐ);
    var other = Ꮡ(new link());
    (o.l, p.c.n) = (other, 60);
    Ꮡp = other; p = ref Ꮡp.DerefOrNull();
    p.c.n = 70;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void starred() { GoFrame ᒐ = default; try {
    ref var a = ref heap<array<conn>>(array<conn>([new(@base: new @base(100)), new(@base: new @base(110))]), out var Ꮡa);
    var pa = Ꮡa;
    nint i = 1;
    ref var c = ref heap<ж<conn>>(Ꮡ(new conn(@base: new @base(120))), out var Ꮡc);
    var pc = Ꮡc;
    var paʗ1 = pa;
    defer(ᴛ0 => ᴛ0.Flush(), paʗ1.at<conn>(i), ref ᒐ);
    var paʗ2 = pa;
    defer((ᴛ0, ᴛ1) => ᴛ0.Many(ᴛ1), paʗ2.at<conn>(i), 5, ref ᒐ);
    var pcʗ1 = pc;
    defer((ᴛ0, ᴛ1) => ᴛ0.Many(ᴛ1), (pcʗ1.ValueSlot).nilcheck(), 6, ref ᒐ);
    var cʗ1 = c;
    defer(ᴛ0 => ᴛ0.Flush(), cʗ1.nilcheck(), ref ᒐ);
    (pa, i) = (Ꮡ(new array<conn>(2, () => new(nil))), 0);
    c = Ꮡ(new conn(@base: new @base(130)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawnedElement() { GoFrame ᒐ = default; try {
    var s = slice<conn>([new(@base: new @base(80)), new(@base: new @base(90))]);
    var c = new channel<@string>(0);
    nint i = 1;
    var sʗ1 = s;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), Ꮡ(sʗ1, i).of(conn.Ꮡbase), c);
    i = 0;
    fmt.Println(ᐸꟷ(c));
    foreach (var iΔ1 in range(len(s))) {
        var sʗ2 = s;
        defer(ᴛ0 => ᴛ0.Flush(), Ꮡ(sʗ2, iΔ1).of(conn.Ꮡbase), ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void promoted() {
    elements();
    pointers(Ꮡ(new link()));
    starred();
    spawnedElement();
}

} // end main_package
