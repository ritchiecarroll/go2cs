namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using go.sync;

partial class main_package {

partial struct stats {
    internal atomic.Int64 hits;
    internal nint n;
}

partial struct server {
    internal stats st;
    internal array<stats> slots = new(2);
    internal atomic.Int64 hits;
}

partial struct lockedMap {
    /*embed*/ public sync_package.Mutex Mutex;
    internal map<@string, nint> m;
}

partial struct app {
    internal @string name;
    internal lockedMap c;
}

partial struct counter {
    internal nint n;
}

internal static void inc(this ref counter c) { c.n++; }
internal static nint get(this counter c) { return c.n; }

partial struct inner {
    internal counter c;
}
partial struct outer {
    internal inner @in;
}

internal static partial void goTwoFields() {
    ref var s = ref heap(new server(), out var Ꮡs);
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("goTwoFields.func1")] () => {
        Ꮡs.Ꮡst.Ꮡhits.Add(1);
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
    fmt.Println("go, two fields:", Ꮡs.Ꮡst.Ꮡhits.Load());
}

internal static void deferTwoFields() {
    ref var s = ref heap(new server(), out var Ꮡs);
    func([GoFunc("deferTwoFields.func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer([GoFunc("deferTwoFields.func1.1")] () => {
                fmt.Println("defer, two fields:", Ꮡs.Ꮡst.Ꮡhits.Load());
            }, ref ᒐ);
            Ꮡs.Ꮡst.Ꮡhits.Add(1);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
}

internal static void closureTwoFields() {
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("closureTwoFields.func1")] void add() {
        Ꮡs.Ꮡst.Ꮡhits.Add(2);
    }
    add();
    add();
    fmt.Println("closure, two fields:", Ꮡs.Ꮡst.Ꮡhits.Load(), s.st.n);
}

internal static void closureParens() {
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("closureParens.func1")] void add() {
        Ꮡs.Ꮡst.Ꮡhits.Add(1);
        Ꮡs.Ꮡhits.Add(10);
    }
    add();
    fmt.Println("closure, parentheses:", Ꮡs.Ꮡst.Ꮡhits.Load(), Ꮡs.Ꮡhits.Load());
}

internal static void closureArrayElement() {
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("closureArrayElement.func1")] void add() {
        Ꮡs.at(server.Ꮡslots, 1).Ꮡhits.Add(3);
    }
    add();
    fmt.Println("closure, array element:", Ꮡs.at(server.Ꮡslots, 0).Ꮡhits.Load(), Ꮡs.at(server.Ꮡslots, 1).Ꮡhits.Load());
}

internal static void closurePromotedLock() {
    ref var a = ref heap<app>(new app(name: "a", c: new lockedMap(m: new map<@string, nint>{})), out var Ꮡa);
    [GoFunc("closurePromotedLock.func1")] void set(@string k) {
        Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Lock();
        Ꮡa.Value.c.m[k]++;
        Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Unlock();
    }
    set("x");
    set("x");
    var locked = Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).TryLock();
    fmt.Println("closure, promoted lock:", a.c.m["x"], locked);
    if (locked) {
        Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Unlock();
    }
}

internal static void closureLockReleasedOutside() {
    ref var a = ref heap<app>(new app(c: new lockedMap(m: new map<@string, nint>{})), out var Ꮡa);
    [GoFunc("closureLockReleasedOutside.func1")] void @lock() {
        Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Lock();
    }
    @lock();
    fmt.Println("closure lock, TryLock while held:", Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).TryLock());
    Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Unlock();
    fmt.Println("closure lock, TryLock after Unlock:", Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).TryLock());
}

internal static void closureThreeFields() {
    outer o = default;
    [GoFunc("closureThreeFields.func1")] void inc() {
        o.@in.c.inc();
    }
    inc();
    inc();
    var evalᴛ1 = o.@in.c.get();
    fmt.Println("closure, three fields:", o.@in.c.n, evalᴛ1);
}

internal static void closureOneField() {
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("closureOneField.func1")] void add() {
        Ꮡs.Ꮡhits.Add(1);
    }
    add();
    fmt.Println("closure, one field:", Ꮡs.Ꮡhits.Load());
}

internal static void nearMisses() {
    ref var o = ref heap(new outer(), out var Ꮡo);
    [GoFunc("nearMisses.func1")] nint read() => Ꮡo.Value.@in.c.get();
    o.@in.c.n = 4;
    fmt.Println("near miss, value receiver read:", read());
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("nearMisses.func2")] void set() {
        Ꮡs.Value.st.n = 5;
    }
    set();
    fmt.Println("near miss, two-field write:", s.st.n);
}

partial struct wrap {
    /*embed*/ internal counter counter;
}

partial struct holder {
    internal wrap @in;
    internal @string name;
}

partial struct gmid<T> {
    internal counter c;
    internal T t;
}

partial struct gouter<T> {
    internal gmid<T> b;
}

internal static void closureMethodValue() {
    ref var h = ref heap(new holder(), out var Ꮡh);
    [GoFunc("closureMethodValue.func1")] void bump() {
        var f = Ꮡh.Ꮡin.inc;
        f();
    }
    bump();
    fmt.Println("closure, method value:", h.@in.n);
}

internal static void nestedClosure() {
    holder h = new();
    [GoFunc("nestedClosure.func1")] void outer() {
        [GoFunc("nestedClosure.func1.1")] void inner() {
            h.@in.counter.inc();
        }
        inner();
    }
    outer();
    fmt.Println("nested closure:", h.@in.n);
}

internal static holder /*r*/ paramAndResult(holder h) {
    holder r = new();

    [GoFunc("paramAndResult.func1")] void p() {
        h.@in.counter.inc();
    }
    [GoFunc("paramAndResult.func2")] void q() {
        r.@in.counter.inc();
        r.@in.counter.inc();
    }
    p();
    q();
    fmt.Println("parameter:", h.@in.n);
    return r;
}

internal static void genericStruct() {
    gouter<@string> o = default;
    [GoFunc("genericStruct.func1")] void f() {
        o.b.c.inc();
    }
    f();
    fmt.Println("generic struct:", o.b.c.n);
}

internal static void rangeVariable() {
    var hs = slice<holder>([new(), new()]);
    nint total = 0;
    foreach (var (_, vᴛ1) in range(hs)) {
        var v = vᴛ1;

        [GoFunc("rangeVariable.func1")] void bump() {
            v.@in.counter.inc();
        }
        bump();
        total += v.@in.n;
    }
    fmt.Println("range variable:", total, hs[0].@in.n);
}

partial struct pbox {
    internal counter c;
}

internal static void bump(this ref pbox p) {
    p.c.inc();
    fmt.Println("paren field:", p.c.n, p.c.n);
}

internal static void bumpValue(this ж<pbox> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var g = Ꮡp.Ꮡc.inc;
    g();
    fmt.Println("paren method value:", p.c.n);
}

partial struct pe {
    internal counter e;
}
partial struct pembed {
    /*embed*/ internal pe pe;
}
partial struct pembedPtr {
    /*embed*/ internal ж<pe> pe;
}

internal static void bump(this ref pembed p) {
    p.e.inc();
    fmt.Println("paren embed:", p.e.n, p.e.n);
}

internal static void bump(this ref pembedPtr p) {
    p.e.inc();
    fmt.Println("paren pointer embed:", p.e.n, p.e.n);
}

internal static void parenPointerReceiver() {
    ref var b = ref heap<pbox>(new pbox(c: new counter(n: 1)), out var Ꮡb);
    b.bump();
    Ꮡb.bumpValue();
    var e = new pembed(new pe(e: new counter(n: 1)));
    e.bump();
    var ep = new pembedPtr(Ꮡ(new pe(e: new counter(n: 1))));
    ep.bump();
}

partial struct tally /*num:nint*/;

internal static void inc(this ref tally t) { t++; }

partial struct getter {
    internal counter x;
    internal tally t;
}

internal static ж<counter> get(this ж<getter> Ꮡg) { return Ꮡg.Ꮡx; }
internal static ж<tally> tget(this ж<getter> Ꮡg) { return Ꮡg.Ꮡt; }

partial struct gmidE {
    internal getter e;
}
partial struct gtop {
    /*embed*/ internal ж<gmidE> gmidE;
}

internal static void deferThroughPointerEmbed() {
    GoFrame ᒐ = default;
    try {
        ref var r = ref heap<gtop>(new gtop(Ꮡ(new gmidE(e: new getter(x: new counter(n: 1), t: 1)))), out var Ꮡr);
        defer([GoFunc("deferThroughPointerEmbed.func1")] () => {
            var evalᴛ1 = Ꮡr.of(gtop.Ꮡe).get();
            var evalᴛ2 = Ꮡr.of(gtop.Ꮡe).tget();
            fmt.Println("defer pointer embed after:", (evalᴛ1.Value).n, (nint)(evalᴛ2.Value));
        }, ref ᒐ);
        defer(Ꮡr.of(gtop.Ꮡe).get().nilcheck().inc, ref ᒐ);
        defer(Ꮡr.of(gtop.Ꮡe).tget().nilcheck().inc, ref ᒐ);
        var evalᴛ3 = Ꮡr.of(gtop.Ꮡe).get();
        var evalᴛ4 = Ꮡr.of(gtop.Ꮡe).tget();
        fmt.Println("defer pointer embed body:", (evalᴛ3.Value).n, (nint)(evalᴛ4.Value));
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void deferThroughPointerEmbedReplaced() {
    GoFrame ᒐ = default;
    try {
        ref var r = ref heap<gtop>(new gtop(Ꮡ(new gmidE(e: new getter(x: new counter(n: 1), t: 1)))), out var Ꮡr);
        var old = r.gmidE;
        var oldʗ1 = old;
        defer([GoFunc("deferThroughPointerEmbedReplaced.func1")] () => {
            var evalᴛ1 = Ꮡr.of(gtop.Ꮡe).get();
            var evalᴛ2 = Ꮡr.of(gtop.Ꮡe).tget();
            fmt.Println("defer pointer embed replaced after:", (evalᴛ1.Value).n, (nint)(evalᴛ2.Value), "old:", oldʗ1.e.x.n, (nint)oldʗ1.e.t);
        }, ref ᒐ);
        defer(Ꮡr.of(gtop.Ꮡe).get().nilcheck().inc, ref ᒐ);
        defer(Ꮡr.of(gtop.Ꮡe).tget().nilcheck().inc, ref ᒐ);
        var evalᴛ3 = Ꮡr.of(gtop.Ꮡe).get();
        var evalᴛ4 = Ꮡr.of(gtop.Ꮡe).tget();
        fmt.Println("defer pointer embed replaced body:", (evalᴛ3.Value).n, (nint)(evalᴛ4.Value));
        r.gmidE = Ꮡ(new gmidE(e: new getter(x: new counter(n: 10), t: 10)));
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void main() {
    goTwoFields();
    deferTwoFields();
    closureTwoFields();
    closureParens();
    closureArrayElement();
    closurePromotedLock();
    closureLockReleasedOutside();
    closureThreeFields();
    closureOneField();
    nearMisses();
    closureMethodValue();
    nestedClosure();
    fmt.Println("named result:", paramAndResult(new holder()).@in.n);
    genericStruct();
    rangeVariable();
    parenPointerReceiver();
    deferThroughPointerEmbed();
    deferThroughPointerEmbedReplaced();
}

} // end main_package
