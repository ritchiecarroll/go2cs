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
    var sʗ1 = s;
    goǃ([GoFunc("goTwoFields.func1")] () => {
        Ꮡsʗ1.Ꮡst.Ꮡhits.Add(1);
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
    fmt.Println("go, two fields:", Ꮡs.Ꮡst.Ꮡhits.Load());
}

internal static void deferTwoFields() {
    ref var s = ref heap(new server(), out var Ꮡs);
    var sʗ1 = s;
    func([GoFunc("deferTwoFields.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var sʗ2 = sʗ1;
            defer([GoFunc("deferTwoFields.func1.1")] () => {
                fmt.Println("defer, two fields:", Ꮡsʗ2.Ꮡst.Ꮡhits.Load());
            }, ref ᒐ);
            Ꮡsʗ1.Ꮡst.Ꮡhits.Add(1);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
}

internal static void closureTwoFields() {
    ref var s = ref heap(new server(), out var Ꮡs);
    var sʗ1 = s;
    [GoFunc("closureTwoFields.func1")] void add() {
        Ꮡsʗ1.Ꮡst.Ꮡhits.Add(2);
    }
    add();
    add();
    fmt.Println("closure, two fields:", Ꮡs.Ꮡst.Ꮡhits.Load(), s.st.n);
}

internal static void closureParens() {
    ref var s = ref heap(new server(), out var Ꮡs);
    [GoFunc("closureParens.func1")] void add() {
        Ꮡ((Ꮡs.Value.st)).Ꮡhits.Add(1);
        Ꮡ((Ꮡs.Value)).Ꮡhits.Add(10);
    }
    add();
    fmt.Println("closure, parentheses:", Ꮡs.Ꮡst.Ꮡhits.Load(), Ꮡs.Ꮡhits.Load());
}

internal static void closureArrayElement() {
    ref var s = ref heap(new server(), out var Ꮡs);
    var sʗ1 = s;
    [GoFunc("closureArrayElement.func1")] void add() {
        Ꮡsʗ1.at(server.Ꮡslots, 1).Ꮡhits.Add(3);
    }
    add();
    fmt.Println("closure, array element:", Ꮡs.at(server.Ꮡslots, 0).Ꮡhits.Load(), Ꮡs.at(server.Ꮡslots, 1).Ꮡhits.Load());
}

internal static void closurePromotedLock() {
    ref var a = ref heap<app>(new app(name: "a", c: new lockedMap(m: new map<@string, nint>{})), out var Ꮡa);
    var aʗ1 = a;
    [GoFunc("closurePromotedLock.func1")] void set(@string k) {
        Ꮡaʗ1.Ꮡc.of(lockedMap.ᏑMutex).Lock();
        aʗ1.c.m[k]++;
        Ꮡaʗ1.Ꮡc.of(lockedMap.ᏑMutex).Unlock();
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
    var aʗ1 = a;
    [GoFunc("closureLockReleasedOutside.func1")] void @lock() {
        Ꮡaʗ1.Ꮡc.of(lockedMap.ᏑMutex).Lock();
    }
    @lock();
    fmt.Println("closure lock, TryLock while held:", Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).TryLock());
    Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Unlock();
    fmt.Println("closure lock, TryLock after Unlock:", Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).TryLock());
}

internal static void closureThreeFields() {
    outer o = default;
    var oʗ1 = o;
    [GoFunc("closureThreeFields.func1")] void inc() {
        oʗ1.@in.c.inc();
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
}

} // end main_package
