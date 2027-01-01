namespace go;

using fmt = fmt_package;
using codec = PromotedThroughHiddenEmbed.codec_package;
using PromotedThroughHiddenEmbed;

partial class main_package {

partial struct Server {
    /*embed*/ public PromotedThroughHiddenEmbed.codec_package.Conn Conn;
    internal @string name;
}

partial struct Entry {
    internal array<nint> id = new(2);
    /*embed*/ public Server Server;
}

partial struct Holder {
    public codec.Conn C;
}

partial struct Keyed<K> {
    internal K key;
    /*embed*/ public PromotedThroughHiddenEmbed.codec_package.Pool<K> Pool;
}

internal static readonly ж<codec.Conn> Ꮡshared = new StaticBox<codec.Conn>(new codec.Conn(nil));
internal static ref codec.Conn shared => ref ((StaticBox<codec.Conn>)Ꮡshared).ValueSlot;

internal static void deferredLocal() { GoFrame ᒐ = default; try {
    ref var c = ref heap(new codec.Conn(), out var Ꮡc);
    defer(Ꮡc.Close, ref ᒐ);
    defer(Ꮡc.Log, (@string)"a", ref ᒐ);
    defer(() => Ꮡc.Value.Flush(), ref ᒐ);
    defer(Ꮡc.Add, (nint)3, ref ᒐ);
    defer(() => Ꮡc.Value.Many(), ref ᒐ);
    defer(() => Ꮡc.Value.Many(1, 2), ref ᒐ);
    c.N = 10;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredOwn() { GoFrame ᒐ = default; try {
    ref var s = ref heap(new Server(), out var Ꮡs);
    ref var e = ref heap(new Entry(), out var Ꮡe);
    defer(Ꮡs.Close, ref ᒐ);
    defer(Ꮡe.Log, (@string)"two deep", ref ᒐ);
    defer(() => Ꮡe.Value.Flush(), ref ᒐ);
    (s.N, e.N) = (20, 30);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredParameter(codec.Conn cʗp, ж<codec.Conn> Ꮡp) { GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var c = ref heap(cʗp, out var Ꮡc);

    defer(Ꮡc.Close, ref ᒐ);
    defer(Ꮡp.nilcheck().Close, ref ᒐ);
    defer(Ꮡc.Log, (@string)"parameter", ref ᒐ);
    defer(() => Ꮡp.Flush(), ref ᒐ);
    (c.N, p.N) = (40, 50);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredReceiver(this ж<Server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    defer(Ꮡs.nilcheck().Close, ref ᒐ);
    defer(Ꮡs.ᏑConn.Log, (@string)"field", ref ᒐ);
    s.N = 60;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredField() { GoFrame ᒐ = default; try {
    ref var h = ref heap(new Holder(), out var Ꮡh);
    var p = Ꮡ(new Holder());
    defer(Ꮡh.ᏑC.Close, ref ᒐ);
    var pʗ1 = p;
    defer(pʗ1.ᏑC.Log, (@string)"pointer", ref ᒐ);
    var pʗ2 = p;
    defer(ᴛ0 => ᴛ0.Flush(), pʗ2.ᏑC, ref ᒐ);
    (h.C.N, p.C.N) = (70, 80);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredElement() { GoFrame ᒐ = default; try {
    var s = new slice<codec.Conn>(2, () => new(nil));
    ref var a = ref heap(new array<codec.Conn>(2, () => new(nil)), out var Ꮡa);
    nint i = 1;
    var sʗ1 = s;
    defer(Ꮡ(sʗ1, i).Close, ref ᒐ);
    var sʗ2 = s;
    defer(ᴛ0 => ᴛ0.Flush(), Ꮡ(sʗ2, i), ref ᒐ);
    defer(Ꮡa.at<codec.Conn>(i).Add, (nint)1, ref ᒐ);
    defer(ᴛ0 => ᴛ0.Many(), Ꮡa.at<codec.Conn>(i), ref ᒐ);
    i = 0;
    (s[1].N, a[1].N) = (90, 100);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredGeneric<K>(K k) { GoFrame ᒐ = default; try {
    ref var x = ref heap<Keyed<K>>(new Keyed<K>(key: k.ΔCopy()), out var Ꮡx);
    defer(Ꮡx.Close, ref ᒐ);
    defer(Ꮡx.Log, (@string)"generic", ref ᒐ);
    defer(() => Ꮡx.Value.Flush(), ref ᒐ);
    x.N = 110;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredShared() { GoFrame ᒐ = default; try {
    defer(Ꮡshared.Close, ref ᒐ);
    defer(Ꮡshared.Add, (nint)2, ref ᒐ);
    shared.N = 120;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredInClosure() {
    ref var c = ref heap(new codec.Conn(), out var Ꮡc);
    func([GoFunc("deferredInClosure.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡc.Close, ref ᒐ);
        defer(() => Ꮡc.Value.Flush(), ref ᒐ);
        Ꮡc.Value.N = 130;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(c.N);
}

internal static partial void spawnedCalls() {
    ref var c = ref heap(new codec.Conn(), out var Ꮡc);
    var h = Ꮡ(new Holder());
    var s = new slice<Server>(1, () => new(nil));
    var done = new channel<bool>(0);
    goǃ(Ꮡc.Run, done);
    ᐸꟷ(done);
    goǃ(ᴛ1 => Ꮡc.Value.Send("spawned", ᴛ1), done);
    ᐸꟷ(done);
    var hʗ1 = h;
    goǃ(hʗ1.ᏑC.Run, done);
    ᐸꟷ(done);
    var sʗ1 = s;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Send(ᴛ1, ᴛ2), Ꮡ(sʗ1, 0), (@string)"element", done);
    ᐸꟷ(done);
    fmt.Println(c.N, h.C.N, s[0].N);
}

internal static partial void values() { GoFrame ᒐ = default; try {
    ref var c = ref heap(new codec.Conn(), out var Ꮡc);
    var s = new slice<Server>(1, () => new(nil));
    var h = Ꮡ(new Holder());
    var closeC = Ꮡc.Close;
    var addS = Ꮡ(s, 0).Add;
    var logH = h.ᏑC.Log;
    Actionꓸꓸꓸ<nint> manyC = Ꮡc.Many;
    (c.N, s[0].N, h.C.N) = (1, 2, 3);
    closeC();
    fmt.Println(addS(5));
    logH("value");
    manyC(7);
    var closeCʗ1 = closeC;
    defer(closeCʗ1, ref ᒐ);
    fmt.Println(c.N, s[0].N, h.C.N);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct unnamed_p /*dyn*/ {
    public codec.Conn C;
    internal nint n;
}

internal static void unnamed() { GoFrame ᒐ = default; try {
    var p = Ꮡ(new unnamed_p());
    p.of(unnamed_p.ᏑC).Close();
    p.of(unnamed_p.ᏑC).Log("unnamed");
    var pʗ1 = p;
    defer(ᴛ0 => ᴛ0.Flush(), pʗ1.of(unnamed_p.ᏑC), ref ᒐ);
    p.Value.C.N = 140;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct Record {
    internal array<nint> id = new(2);
    /*embed*/ public PromotedThroughHiddenEmbed.codec_package.Stamp Stamp;
}

partial struct Book {
    public Record R;
}

internal static partial void deferredStamps(Record r) { GoFrame ᒐ = default; try {
    r = r.ΔClone();

    var b = Ꮡ(new Book(R: r.ΔClone()));
    var s = slice<Record>([r.ΔClone(), r.ΔClone()]);
    nint i = 1;
    var rʗ1 = r;
    defer(ᴛ0 => ᴛ0.Show(), rʗ1.Stamp, ref ᒐ);
    var rʗ2 = r;
    defer(ᴛ0 => ᴛ0.Many(), rʗ2.Stamp, ref ᒐ);
    var rʗ3 = r;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Many(ᴛ1, ᴛ2), rʗ3.Stamp, 1, 2, ref ᒐ);
    var rʗ4 = r;
    defer((ᴛ0, ᴛ1) => ᴛ0.Next(ᴛ1), rʗ4.Stamp, 3, ref ᒐ);
    var bʗ1 = b;
    defer(ᴛ0 => ᴛ0.Show(), bʗ1.R.Stamp, ref ᒐ);
    var bʗ2 = b;
    defer((ᴛ0, ᴛ1) => ᴛ0.Next(ᴛ1), bʗ2.R.Stamp, 4, ref ᒐ);
    var sʗ1 = s;
    defer((ᴛ0, ᴛ1) => ᴛ0.Many(ᴛ1), sʗ1[i].Stamp, 5, ref ᒐ);
    var bʗ3 = b;
    func([GoFunc("deferredStamps.func1")] () => { GoFrame ᒐ = default; try {
        var rʗ5 = r;
        defer(ᴛ0 => ᴛ0.Show(), rʗ5.Stamp, ref ᒐ);
        var bʗ4 = bʗ3;
        defer(ᴛ0 => ᴛ0.Many(), bʗ4.R.Stamp, ref ᒐ);
        r.N = 200;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var c = new channel<@string>(0);
    var rʗ6 = r;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), rʗ6.Stamp, c);
    fmt.Println(ᐸꟷ(c));
    var bʗ5 = b;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), bʗ5.R.Stamp, c);
    fmt.Println(ᐸꟷ(c));
    var recvʗ1 = r.ΔClone();
    var recvʗ2 = b.R.ΔClone();
    
    var rʗ7 = r;
    var show = [GoWrapper("Stamp.Show-fm", "PromotedThroughHiddenEmbed/codec")] () => recvʗ1.Stamp.Show();
    var next = [GoWrapper("Stamp.Next-fm", "PromotedThroughHiddenEmbed/codec")] (nint p1) => recvʗ2.Stamp.Next(p1);
    (i, r.N, b.R.N, s[1].N) = (0, 300, 400, 500);
    show();
    next(6);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredCalls() {
    deferredLocal();
    deferredOwn();
    deferredParameter(new codec.Conn(), Ꮡ(new codec.Conn()));
    @new<Server>().deferredReceiver();
    deferredField();
    deferredElement();
    deferredGeneric((@string)"k");
    deferredGeneric<nint>(1);
    deferredShared();
    deferredInClosure();
    spawnedCalls();
    values();
    unnamed();
    deferredStamps(new Record(Stamp: new codec.Stamp(N: 100)));
}

} // end main_package
