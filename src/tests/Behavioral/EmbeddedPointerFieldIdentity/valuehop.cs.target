namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial struct conn_addr /*dyn*/ {
    internal nint port;
}

partial struct conn {
    internal nint n;
    internal atomic.Int32 counter;
    internal conn_addr addr;
}

internal static void bump(this ref conn c) { c.n++; }

partial struct session {
    /*embed*/ internal ж<conn> conn;
}

partial struct handler {
    /*embed*/ internal session session;
}

partial struct deep {
    /*embed*/ internal handler handler;
}

partial struct alt /*session*/;

// Go method set entry for 'alt.bump()', which session promotes from an embedded field; alt is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void bump(this alt recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<alt, session>(ref recvᴛ).conn.Value.bump();
partial struct altHandler {
    /*embed*/ internal alt alt;
}

partial struct box<T> {
    /*embed*/ internal ж<conn> conn;
    internal T v;
}
partial struct boxHandler {
    /*embed*/ internal box<@string> box;
}

partial struct link {
    /*embed*/ internal ж<session> session;
}
partial struct linkHandler {
    /*embed*/ internal link link;
}

internal static readonly ж<handler> Ꮡglobal = new StaticBox<handler>(new handler(new session(Ꮡ(new conn(n: 1)))));
internal static ref handler global => ref ((StaticBox<handler>)Ꮡglobal).ValueSlot;

internal static ж<nint> count(ж<handler> h) { return h.of(handler.Ꮡn); }

internal static void report(@string name, ж<nint> Ꮡp, ж<conn> Ꮡold, ref conn now) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var old = ref Ꮡold.DerefOrNull();

    p = 10;
    fmt.Println(name, Ꮡp == Ꮡold.Ꮡn, old.n, now.n);
}

internal static partial void valueHops() {
    var old = Ꮡ(new conn(n: 1));
    var h = Ꮡ(new handler(new session(old)));
    var p = count(h);
    h.conn = Ꮡ(new conn(n: 2));
    report("pointer", p, old, ref (h.conn).DerefOrNull());

    old = global.conn;
    p = Ꮡglobal.of(handler.Ꮡn);
    global.conn = Ꮡ(new conn(n: 2));
    report("global", p, old, ref (global.conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var l = new handler(new session(old));
    p = Ꮡ(l).of(handler.Ꮡn);
    l.conn = Ꮡ(new conn(n: 2));
    report("local", p, old, ref (l.conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var s = slice<handler>([new(), new(new session(old))]);
    p = Ꮡ(s, 1).of(handler.Ꮡn);
    s[1].conn = Ꮡ(new conn(n: 2));
    report("slice", p, old, ref (s[1].conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var m = new map<@string, ж<handler>>{["a"] = Ꮡ(new handler(new session(old)))};
    p = m["a"].of(handler.Ꮡn);
    m["a"].conn = Ꮡ(new conn(n: 2));
    report("map", p, old, ref (m["a"].conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var d = Ꮡ(new deep(new handler(new session(old))));
    p = d.of(deep.Ꮡn);
    d.conn = Ꮡ(new conn(n: 2));
    report("deep", p, old, ref (d.conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var a = Ꮡ(new altHandler(new alt(new session(old))));
    p = a.of(altHandler.Ꮡn);
    a.Value.conn = Ꮡ(new conn(n: 2));
    report("defined", p, old, ref ((~a).conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var b = Ꮡ(new boxHandler(new box<@string>(old, "v")));
    p = b.of(boxHandler.Ꮡn);
    b.conn = Ꮡ(new conn(n: 2));
    report("generic", p, old, ref (b.conn).DerefOrNull());

    old = Ꮡ(new conn(n: 1));
    var k = Ꮡ(new linkHandler(new link(Ꮡ(new session(old)))));
    p = k.of(linkHandler.Ꮡn);
    k.conn = Ꮡ(new conn(n: 2));
    report("link", p, old, ref (k.conn).DerefOrNull());

    old = Ꮡ(new conn());
    h.conn = old;
    var c = h.of(handler.Ꮡcounter);
    var add = h.of(handler.Ꮡcounter).Add;
    var recvʗ1 = h.Value.session.conn;
    
    var hʗ1 = h;
    var bump = [GoWrapper("(*conn).bump-fm")] () => recvʗ1.bump();
    var port = h.of(handler.Ꮡaddr).of(conn_addr.Ꮡport);
    var hʗ2 = h;
    func([GoFunc("valueHops.func1")] () => { GoFrame ᒐ = default; try {
        var hʗ3 = hʗ2;
        defer(hʗ3.of(handler.Ꮡcounter).Add, (int32)100, ref ᒐ);
        hʗ2.conn = Ꮡ(new conn());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    c.Add(1);
    add(10);
    bump();
    port.Value = 80;
    var evalᴛ1 = old.counter.Load();
    var evalᴛ2 = h.of(handler.Ꮡcounter).Load();
    fmt.Println("methods", evalᴛ1, old.n, old.addr.port, evalᴛ2, h.n, h.addr.port);

    var keys = new map<ж<nint>, @string>{[old.Ꮡn] = "old"};
    h.conn = old;
    fmt.Println("key", keys[h.of(handler.Ꮡn)], h.of(handler.Ꮡn) == h.Ꮡsession.of(session.Ꮡn), h.of(handler.Ꮡn) == h.session.conn.Ꮡn);

    var hʗ4 = h;
    func([GoFunc("valueHops.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("valueHops.func2.1")] () => {
            fmt.Println("nil", recover());
        }, ref ᒐ);
        hʗ4.conn = default;
        var q = hʗ4.of(handler.Ꮡn);
        fmt.Println("unreached", q.OrTypedNil());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
