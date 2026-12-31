global using Link = go.PromotedThroughHiddenEmbed.codec_package.Conn;
global using Second = go.PromotedThroughHiddenEmbed.codec_package.Conn;
global using Own = go.main_package.own;
global using Mutex = go.sync_package.Mutex;

namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using codec = PromotedThroughHiddenEmbed.codec_package;
using PromotedThroughHiddenEmbed;

partial class main_package {
// type Bundle[T any] = codec.Pool[T]

partial struct linked {
    internal Link l;
    internal nint id;
}

public partial struct own {
    internal nint n;
}

public static nint Add(this ref own o, nint n) {
    o.n += n;
    fmt.Println("own add", o.n);
    return o.n;
}

public static void Send(this ref own o, channel/*<-*/<nint> c) { c.ᐸꟷ(o.n); }

partial struct guarded {
    internal Mutex mu;
    internal nint n;
}

internal static nint bump(this ж<guarded> Ꮡg) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var g = ref Ꮡg.DerefOrNull();

    g.mu.Lock();
    /* defer g.mu.Unlock() */ ᒐd1 = true;
    g.n++;
    return g.n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡg.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static Link makeLink(nint n) {
    Link l = new(nil);
    l.N = n;
    return l;
}

internal static void deferredAliased() { GoFrame ᒐ = default; try {
    ref var l = ref heap(new Link(), out var Ꮡl);
    l.N = 10;
    defer([GoFunc("deferredAliased.func1")] () => {
        fmt.Println("aliased:", Ꮡl.Value.N);
    }, ref ᒐ);
    defer(Ꮡl.Close, ref ᒐ);
    defer(Ꮡl.Log, (@string)"aliased", ref ᒐ);
    defer(() => Ꮡl.Value.Flush(), ref ᒐ);
    defer(Ꮡl.Add, (nint)3, ref ᒐ);
    defer(() => Ꮡl.Value.Many(1, 2), ref ᒐ);
    l.N = 20;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredAliasedPlaces(Second pʗp, ж<Link> q) { GoFrame ᒐ = default; try {
    ref var p = ref heap(pʗp, out var Ꮡp);

    ref var made = ref heap<Link>(makeLink(5), out var Ꮡmade);
    var list = slice<Link>([makeLink(1), makeLink(2)]);
    var field = Ꮡ(new linked(l: makeLink(30)));
    ref var local = ref heap<linked>(new linked(l: makeLink(40)), out var Ꮡlocal);
    ref var bundle = ref heap(new codec.Pool<@string>(), out var Ꮡbundle);
    nint i = 1;
    var fieldʗ1 = field;
    var listʗ1 = list;
    defer([GoFunc("deferredAliasedPlaces.func1")] () => {
        fmt.Println("places:", Ꮡp.Value.N, Ꮡmade.Value.N, listʗ1[0].N, listʗ1[1].N, fieldʗ1.l.N, Ꮡlocal.Value.l.N, Ꮡbundle.Value.N);
    }, ref ᒐ);
    defer(Ꮡp.Add, (nint)1, ref ᒐ);
    defer(q.nilcheck().Add, (nint)2, ref ᒐ);
    defer(Ꮡmade.Log, (@string)"made", ref ᒐ);
    var listʗ2 = list;
    defer(Ꮡ(listʗ2, i).Add, (nint)100, ref ᒐ);
    var fieldʗ2 = field;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.Many(ᴛ1, ᴛ2, ᴛ3), fieldʗ2.Ꮡl, 1, 2, 3, ref ᒐ);
    defer(Ꮡlocal.Ꮡl.Log, (@string)"field of a local", ref ᒐ);
    defer(Ꮡbundle.Add, (nint)7, ref ᒐ);
    i = 0;
    if (p.N == 0) {
        defer(Ꮡp.Log, (@string)"in an if", ref ᒐ);
    }
    func([GoFunc("deferredAliasedPlaces.func2")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡmade.Add, (nint)1000, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawnedAliased() {
    var done = new channel<bool>(0);
    ref var l = ref heap<Link>(makeLink(50), out var Ꮡl);
    goǃ(Ꮡl.Run, done);
    ᐸꟷ(done);
    goǃ(ᴛ1 => Ꮡl.Value.Send("aliased", ᴛ1), done);
    ᐸꟷ(done);
    var add = Ꮡl.Add;
    fmt.Println(add(1), l.N);
}

internal static partial void ownAliased() { GoFrame ᒐ = default; try {
    var os = slice<Own>([new(1), new(2)]);
    ref var o = ref heap(new Own(), out var Ꮡo);
    nint i = 1;
    var osʗ1 = os;
    defer([GoFunc("ownAliased.func1")] () => {
        fmt.Println("own:", Ꮡo.Value.n, osʗ1[0].n, osʗ1[1].n);
    }, ref ᒐ);
    defer(Ꮡo.Add, (nint)5, ref ᒐ);
    var osʗ2 = os;
    defer(Ꮡ(osʗ2, i).Add, (nint)10, ref ᒐ);
    i = 0;
    o.n = 7;
    var c = new channel<nint>(1);
    goǃ(Ꮡo.Send, c.AsSendOnly());
    fmt.Println("sent", ᐸꟷ(c));
    ref var mu = ref heap(new Mutex(), out var Ꮡmu);
    func([GoFunc("ownAliased.func2")] () => { GoFrame ᒐ = default; try {
        Ꮡmu.Lock();
        defer(Ꮡmu.Unlock, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    ref var g = ref heap<guarded>(new guarded(), out var Ꮡg);
    Ꮡg.bump();
    fmt.Println("unlocked:", Ꮡmu.TryLock(), Ꮡg.bump());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void aliasedCalls() {
    deferredAliased();
    ref var q = ref heap<Link>(makeLink(60), out var Ꮡq);
    deferredAliasedPlaces(makeLink(0), Ꮡq);
    fmt.Println("q:", q.N);
    spawnedAliased();
    ownAliased();
}

} // end main_package
