namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using go.sync;

partial class main_package {

partial struct State {
    internal array<Action> _ = new(0);
    internal @unsafe.Pointer info;
}
partial struct state /*State*/;

partial struct msg {
    internal State state;
    internal @string name;
    internal slice<byte> unknown;
    internal ж<msg> sub;
    internal slice<ж<msg>> list;
    internal any i;
}
partial struct Pointer /*global::go.unsafe_package.Pointer*/;
partial struct pointer {
    internal @unsafe.Pointer p;
}

internal static pointer Apply(this pointer p, uintptr f) { return new pointer(p: @unsafe.Add(p.p, f)); }
internal static ж<slice<byte>> Bytes(this pointer p) { return @unsafe.Pointer.To<slice<byte>>(p.p); }
internal static pointer Elem(this pointer p) { return new pointer(p: @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p.p))); }
internal static ж<@string> String(this pointer p) { return @unsafe.Pointer.To<@string>(p.p); }
internal static pointer pointer⁔(/*this*/ ж<state> Ꮡs) { return new pointer(p: @unsafe.Pointer.FromPinnedBox(Ꮡs)); }
internal static ж<state> stateOf(Pointer p) { return @unsafe.Pointer.To<state>((@unsafe.Pointer)p); }
internal static pointer pointer⁔(/*this*/ ж<msg> Ꮡm) { return stateOf(new Pointer(@unsafe.Pointer.FromPinnedBox(Ꮡm))).pointer(); }

partial struct twin /*msg*/;

internal static slice<byte> sink;
internal static readonly ж<uintptr> Ꮡnumber = new StaticBox<uintptr>(default(uintptr));
internal static ref uintptr number => ref ((StaticBox<uintptr>)Ꮡnumber).ValueSlot;

internal static void passing(ж<msg> m) {
    atomic.StoreUintptr(Ꮡnumber, (uintptr)m.Reinterpret<msg, twin>());
}

internal static (nint n, @string bad) walk(ж<msg> m) { nint n = default; @string bad = default; GoFrame ᒐ = default; try {
    defer([GoFunc("walk.func1")] () => {
        var r = recover(); if (r != nil) {
            bad = fmt.Sprint(r);
        }
    }, ref ᒐ);
    msg x = default;
    var p = m.pointer();
    for (nint i = 0; i < 20; i++) {
        var u = p.Apply(/* unsafe.Offsetof(x.unknown) */ (uintptr)24).Bytes();
        sink = new slice<byte>(5000);
        if (i % 4 == 0) {
            passing(m);
        }
        if (u != nil) {
            n += len(u.ValueSlot);
        }
        n += len(p.Apply(/* unsafe.Offsetof(x.name) */ (uintptr)8).String().Value);
        var q = p.Apply(/* unsafe.Offsetof(x.sub) */ (uintptr)48).Elem(); if (q.p != nil) {
            n += len(q.Apply(/* unsafe.Offsetof(x.unknown) */ (uintptr)24).Bytes().ValueSlot);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (n, bad); }

internal static (nint, @string) direct(ж<msg> m) {
    var p = (m.Reinterpret<msg, state>()).pointer();
    return (len(p.Apply(/* unsafe.Offsetof(m.unknown) */ (uintptr)24).Bytes().ValueSlot), p.Apply(/* unsafe.Offsetof(m.name) */ (uintptr)8).String().Value);
}

internal static partial void main() {
    var (ᴛ1, ᴛ2) = direct(Ꮡ(new msg(name: "direct", unknown: [1])));
    fmt.Println(ᴛ1, ᴛ2);
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("main.func1")] () => {
        for (;;) {
            var doneᴛ1 = doneʗ1;
            switch (builtin.trySelect(ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
            case 0 when doneᴛ1.ꟷᐳ(out _): {
                return;
            }
            default: {
                runtime.GC();
                break;
            }}
        }
    });
    var m = Ꮡ(new msg(name: "ab", unknown: [1, 2, 3], sub: Ꮡ(new msg(unknown: [1]))));
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    var bads = new map<@string, nint>{};
    nint total = 0;
    for (nint g = 0; g < 8; g++) {
        Ꮡwg.Add(1);
        var badsʗ1 = bads;
        var mʗ1 = m;
        goǃ([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            for (nint i = 0; i < 500; i++) {
                var (n, bad) = walk(mʗ1);
                Ꮡmu.Lock();
                total += n;
                if (bad != ""u8) {
                    badsʗ1[bad]++;
                } else if (n != 120) {
                    var evalᴛ1 = fmt.Sprint("n ", n);
                    badsʗ1[evalᴛ1]++;
                }
                Ꮡmu.Unlock();
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    close(done);
    fmt.Println(total == 8 * 500 * 120, bads);
}

} // end main_package
