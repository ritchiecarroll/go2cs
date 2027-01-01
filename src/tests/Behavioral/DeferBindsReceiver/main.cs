namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct latch {
    internal bool held;
}

internal static void Lock(this ref latch l) { l.held = true; }

internal static void Unlock(this ref latch l) {
    fmt.Println("    unlock", l.held);
    l.held = false;
}

partial struct conn {
    internal @string id;
}

internal static void Touch(this ref conn c) { }
internal static void Close(this ref conn c) { fmt.Println("    close", c.id); }
internal static void Show(this conn c) { fmt.Println("    show", c.id); }

internal static bool Shut(this ref conn c) {
    fmt.Println("    shut", c.id);
    return true;
}

partial struct tags /*map[@string, nint]*/;

internal static void Touch(this tags t) { }
internal static void Print(this tags t) { fmt.Println("    tags", len(t), t["a"]); }
internal static void Count(this ref tags t) { fmt.Println("    count", len(t)); }

partial struct list /*[]@string*/;

internal static void Touch(this list l) { }
internal static void Print(this list l) { fmt.Println("    list", len(l), l); }

partial struct embedded {
    /*embed*/ internal conn conn;
}

partial struct server {
    internal @string id;
    internal ж<conn> p;
    internal conn v;
    internal ж<conn> pv;
    internal Action fn;
    internal tags m;
    internal list l;
    internal embedded @in;
    internal latch mu;
}

internal static void touch(this ref server s) { }
internal static void show(this server s) { fmt.Println("    server", s.id); }
internal static void current(this ref server s) { fmt.Println("    current", s.id); }

internal static void pointerField(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.p.Touch();
    defer(Ꮡs.Value.p.Close, ref ᒐ);
    s.p = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pointerFieldResult(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.p.Touch();
    defer(ᴛ0 => ᴛ0.Shut(), Ꮡs.Value.p, ref ᒐ);
    s.p = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueField(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.v.Touch();
    defer(ᴛ0 => ᴛ0.Show(), Ꮡs.Value.v, ref ᒐ);
    s.v.id = "new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueReceiver(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.touch();
    defer(ᴛ0 => ᴛ0.show(), Ꮡs.Value, ref ᒐ);
    s.id = "new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueThroughPointer(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.pv.Touch();
    defer(ᴛ0 => ᴛ0.Show(), (~Ꮡs.Value.pv), ref ᒐ);
    s.pv.id = "new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void valueReplaced(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.pv.Touch();
    defer(ᴛ0 => ᴛ0.Show(), (~Ꮡs.Value.pv), ref ᒐ);
    s.pv = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilPointer(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.pv.Touch();
    defer(ᴛ0 => ᴛ0.Show(), (~Ꮡs.Value.pv), ref ᒐ);
    fmt.Println("    body ran");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void funcField(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.fn();
    defer(Ꮡs.Value.fn, ref ᒐ, recovers: true);
    s.fn = [GoFunc("(*server).funcField.func1")] () => {
        fmt.Println("    new func");
    };
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void mapField(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.m.Touch();
    defer(ᴛ0 => ᴛ0.Print(), Ꮡs.Value.m, ref ᒐ);
    s.m = new tags(new map<@string, nint>{["a"] = 9, ["b"] = 2});
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void sliceField(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.l.Touch();
    defer(ᴛ0 => ᴛ0.Print(), Ꮡs.Value.l, ref ᒐ);
    s.l = append(s.l, (@string)"new");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void structInStruct(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    Ꮡs.Ꮡin.of(embedded.Ꮡconn).Touch();
    defer(ᴛ0 => ᴛ0.Show(), Ꮡs.Value.@in, ref ᒐ);
    s.@in.id = "new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct wrapper {
    /*embed*/ internal ж<conn> conn;
    internal nint n;
}

internal static void promoted(this ж<wrapper> Ꮡw) { GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    w.Touch();
    defer(Ꮡw.Value.conn.Close, ref ᒐ);
    w.conn = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void promotedValue(this ж<wrapper> Ꮡw) { GoFrame ᒐ = default; try {
    ref var w = ref Ꮡw.DerefOrNull();

    w.Touch();
    defer(ᴛ0 => ᴛ0.Show(), Ꮡw.Value.conn.Value, ref ᒐ);
    w.conn.id = "new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct holder {
    internal wrapper w;
}

internal static void deep(this ж<holder> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    h.w.Touch();
    defer(Ꮡh.Value.w.conn.Close, ref ᒐ);
    h.w.conn = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void both(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    defer(Ꮡs.Ꮡmu.Unlock, ref ᒐ);
    defer(Ꮡs.current, ref ᒐ);
    defer(Ꮡs.Value.p.Close, ref ᒐ);
    s.id = "both new";
    s.p = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void conditional(this ж<server> Ꮡs, bool on) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.p.Touch();
    if (on) {
        defer(Ꮡs.Value.p.Close, ref ᒐ);
    }
    s.p = Ꮡ(new conn("new"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void shadowed(this ж<server> Ꮡs, ж<server> other) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.touch();
    {
        ж<server> sΔ1 = other;
        var sʗ1 = sΔ1;
        defer(sʗ1.current, ref ᒐ);
    }
    s.id = "outer new";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void @fixed(this ж<server> Ꮡs) { GoFrame ᒐ = default; bool ᒐd1 = false; bool ᒐd2 = false; bool ᒐd3 = false; bool ᒐd4 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.v.Touch();
    /* defer s.v.Close() */ ᒐd1 = true;
    Ꮡs.Ꮡin.of(embedded.Ꮡconn).Touch();
    /* defer s.in.Close() */ ᒐd2 = true;
    s.m.Touch();
    /* defer s.m.Count() */ ᒐd3 = true;
    /* defer s.current() */ ᒐd4 = true;
    (s.id, s.v.id, s.@in.id, s.m) = ("new", "new", "new", new tags(new map<@string, nint>{["x"] = 1, ["y"] = 2, ["z"] = 3}));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd4) Ꮡs.DerefOrNull().current(); if (ᒐd3) Ꮡs.DerefOrNull().m.Count(); if (ᒐd2) Ꮡs.Ꮡin.of(embedded.Ꮡconn).Close(); if (ᒐd1) Ꮡs.DerefOrNull().v.Close(); ᒐ.Run(); } }

partial interface closer {
    void Close();
    void Pass(channel<bool> gate, channel<bool> done);
}

internal static void Pass(this ref conn c, channel<bool> gate, channel<bool> done) {
    ᐸꟷ(gate);
    fmt.Println("    pass", c.id);
    done.ᐸꟷ(true);
}

partial struct box<T, TΔcloser>
    where TΔcloser : struct, closerΔshape<T>
{
    internal T c;
}

internal static partial void use<T, TΔcloser>(this ж<box<T, TΔcloser>> Ꮡb, T next)
    where TΔcloser : struct, closerΔshape<T> { GoFrame ᒐ = default; try
{
    next = next.ΔCopy();
    ref var b = ref Ꮡb.DerefOrNull();

    TΔcloser.Close(b.c);
    defer(ᴛ0 => TΔcloser.Close(ᴛ0), Ꮡb.Value.c.ΔReceiver(), ref ᒐ);
    assign(ref b.c, next);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawn<T, TΔcloser>(this ref box<T, TΔcloser> b, T next, channel<bool> done)
    where TΔcloser : struct, closerΔshape<T>
{
    next = next.ΔCopy();

    var gate = new channel<bool>(0);
    goǃ((ᴛ0, ᴛ1, ᴛ2) => TΔcloser.Pass(ᴛ0, ᴛ1, ᴛ2), b.c.ΔReceiver(), gate, done);
    assign(ref b.c, next);
    gate.ᐸꟷ(true);
    ᐸꟷ(done);
}

partial struct common {
    internal conn v;
}

partial struct sharing {
    /*embed*/ internal ж<common> common;
}

internal static void promotedField(this ж<sharing> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.v.Touch();
    defer(Ꮡs.of(sharing.Ꮡv).Close, ref ᒐ);
    s.common = Ꮡ(new common(new conn("new")));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial interface recoverer {
    void Recover();
}

partial struct guard {
    internal @string name;
}

internal static void Recover(this guard g) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    fmt.Println("    recovered by", g.name, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct wrap {
    /*embed*/ internal recoverer recoverer;
}

internal static partial void embeddedRecover() { GoFrame ᒐ = default; try {
    ref var w = ref heap<wrap>(new wrap(new guard("local")), out var Ꮡw);
    defer(w.recoverer.Recover, ref ᒐ, recovers: true);
    throw panic("p1");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct nested {
    internal ж<wrap> w;
}

internal static partial void fieldRecover(this ж<nested> Ꮡn) { GoFrame ᒐ = default; try {
    ref var n = ref Ꮡn.DerefOrNull();

    defer((~Ꮡn.Value.w).recoverer.Recover, ref ᒐ, recovers: true);
    n.w = default;
    throw panic("p2");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<server> newServer() {
    return Ꮡ(new server(id: "s", p: Ꮡ(new conn("old")), v: new conn("old"), pv: Ꮡ(new conn("old")), fn: [GoFunc("newServer.func1")] () => {
        fmt.Println("    old func");
    },
        m: new tags(new map<@string, nint>{["a"] = 1}), l: new list(new @string[]{"old"}.slice()), @in: new embedded(new conn("old"))));
}

internal static partial void run(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println("    panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    run("pointer field", [GoFunc("main.func1")] () => {
        newServer().pointerField();
    });
    run("pointer field, result", [GoFunc("main.func2")] () => {
        newServer().pointerFieldResult();
    });
    run("value field", [GoFunc("main.func3")] () => {
        newServer().valueField();
    });
    run("value receiver", [GoFunc("main.func4")] () => {
        newServer().valueReceiver();
    });
    run("value through pointer", [GoFunc("main.func5")] () => {
        newServer().valueThroughPointer();
    });
    run("value replaced", [GoFunc("main.func6")] () => {
        newServer().valueReplaced();
    });
    run("nil pointer", [GoFunc("main.func7")] () => {
        var s = newServer();
        s.pv = default;
        s.nilPointer();
    });
    run("func field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
        newServer().funcField();
    });
    run("map field", [GoFunc("main.func9")] () => {
        newServer().mapField();
    });
    run("slice field", [GoFunc("main.func10")] () => {
        newServer().sliceField();
    });
    run("struct in struct", [GoFunc("main.func11")] () => {
        newServer().structInStruct();
    });
    run("promoted", [GoFunc("main.func12")] () => {
        (Ꮡ(new wrapper(conn: Ꮡ(new conn("old"))))).promoted();
    });
    run("promoted value", [GoFunc("main.func13")] () => {
        (Ꮡ(new wrapper(conn: Ꮡ(new conn("old"))))).promotedValue();
    });
    run("deep", [GoFunc("main.func14")] () => {
        (Ꮡ(new holder(new wrapper(conn: Ꮡ(new conn("old")))))).deep();
    });
    run("both", [GoFunc("main.func15")] () => {
        newServer().both();
    });
    run("conditional", [GoFunc("main.func16")] () => {
        newServer().conditional(true);
        newServer().conditional(false);
    });
    run("shadowed", [GoFunc("main.func17")] () => {
        newServer().shadowed(Ꮡ(new server(id: "inner")));
    });
    run("fixed", [GoFunc("main.func18")] () => {
        newServer().@fixed();
    });
    run("type parameter", [GoFunc("main.func19")] () => {
        (Ꮡ(new box<ж<conn>, connжcloserΔshape>(c: Ꮡ(new conn("old"))))).use(Ꮡ(new conn("new")));
    });
    run("type parameter, go", [GoFunc("main.func20")] () => {
        (Ꮡ(new box<ж<conn>, connжcloserΔshape>(c: Ꮡ(new conn("old"))))).spawn(Ꮡ(new conn("new")), new channel<bool>(0));
    });
    run("promoted field", [GoFunc("main.func21")] () => {
        (Ꮡ(new sharing(Ꮡ(new common(new conn("old")))))).promotedField();
    });
    run("embedded recover", embeddedRecover);
    run("field recover", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => {
        (Ꮡ(new nested(Ꮡ(new wrap(new guard("field")))))).fieldRecover();
    });
}

} // end main_package
