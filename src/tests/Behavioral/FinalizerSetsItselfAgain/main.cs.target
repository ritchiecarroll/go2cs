namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using go.sync;

partial class main_package {

partial struct obj {
    internal nint id;
    internal ж<obj> next;
    internal array<nint> arr = new(4);
}

internal static readonly ж<Δsync.Mutex> Ꮡmu = new StaticBox<Δsync.Mutex>(default(Δsync.Mutex));
internal static ref Δsync.Mutex mu => ref ((StaticBox<Δsync.Mutex>)Ꮡmu).ValueSlot;
internal static slice<@string> trace;

internal static void note(@string s) {
    Ꮡmu.Lock();
    trace = append(trace, s);
    Ꮡmu.Unlock();
}

internal static @string seen(nint n) { GoFrame ᒐ = default; try {
    foreach (var _ᴛ1 in range(400)) {
        runtime.GC();
        time.Sleep(time.Millisecond);
        Ꮡmu.Lock();
        nint k = len(trace);
        Ꮡmu.Unlock();
        if (k >= n) {
            break;
        }
    }
    foreach (var _ᴛ2 in range(3)) {
        runtime.GC();
        time.Sleep(time.Millisecond);
    }
    Ꮡmu.Lock();
    defer(Ꮡmu.Unlock, ref ᒐ);
    @string s = strings.Join(trace, " ");
    trace = default;
    return s;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void again(this ж<obj> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    o.id++;
    note(fmt.Sprint("again", o.id));
    if (o.id < 3) {
        runtime.SetFinalizer(Ꮡo.OrTypedNil(), ((Action<ж<obj>>)(main_package.again)));
    }
}

internal static partial void rearmed() { runtime.SetFinalizer(Ꮡ(new obj()), ((Action<ж<obj>>)(main_package.again))); }

internal static partial void other() {
    runtime.SetFinalizer(Ꮡ(new obj(id: 1)), [GoFunc("other.func1")] (ж<obj> o) => {
        note("first");
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("other.func1.1")] (ж<obj> oΔ1) => {
            note("second");
        });
    });
}

internal static partial void withCleanup() {
    var o = Ꮡ(new obj());
    runtime.AddCleanup(o, [GoFunc("withCleanup.func1")] (nint n) => {
        note(fmt.Sprint("cleanup", n));
    }, 1);
    runtime.SetFinalizer(o.OrTypedNil(), ((Action<ж<obj>>)(main_package.again)));
}

internal static partial void cleanupInside() {
    runtime.SetFinalizer(Ꮡ(new obj()), [GoFunc("cleanupInside.func1")] (ж<obj> o) => {
        note("fin");
        runtime.AddCleanup(o, [GoFunc("cleanupInside.func1.1")] (nint _) => {
            note("late");
        }, 0);
    });
}

internal static partial void clearedInside() {
    var o = Ꮡ(new obj());
    runtime.AddCleanup(o, [GoFunc("clearedInside.func1")] (nint _) => {
        note("clean");
    }, 0);
    runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("clearedInside.func2")] (ж<obj> oΔ1) => {
        note("fin");
        runtime.SetFinalizer(oΔ1.OrTypedNil(), default);
    });
}

internal static channel<ж<obj>> back = new channel<ж<obj>>(1);

internal static partial void revive() {
    runtime.SetFinalizer(Ꮡ(new obj(id: 7)), [GoFunc("revive.func1")] (ж<obj> o) => {
        note("back");
        back.ᐸꟷ(o);
    });
}

internal static partial void outside() {
    var o = ᐸꟷ(back);
    runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("outside.func1")] (ж<obj> oΔ1) => {
        note(fmt.Sprint("again from outside ", oΔ1.id));
    });
}

internal static partial void through() {
    var o = Ꮡ(new obj());
    runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("through.func1")] (ж<obj> oΔ1) => {
        note("whole");
        oΔ1.arr[0] = 5;
        runtime.SetFinalizer(oΔ1.OrTypedNil(), [GoFunc("through.func1.1")] (ж<obj> oΔ2) => {
            note(fmt.Sprint("arr", oΔ2.arr[0]));
        });
    });
}

internal static int64 many() {
    ref var n = ref heap(new atomic.Int64(), out var Ꮡn);
    func([GoFunc("many.func1")] () => {
        foreach (var _ᴛ1 in range(200)) {
            var o = Ꮡ(new obj());
            o.next = Ꮡ(new obj());
            ref var f = ref heap<Action<ж<obj>>>(out var Ꮡf);
            Ꮡf.ValueSlot = [GoFunc("many.func1.1")] (ж<obj> oΔ1) => {
                Ꮡn.Add(1);
                oΔ1.id++; if (oΔ1.id < 4) {
                    runtime.SetFinalizer(oΔ1.OrTypedNil(), (Ꮡf.ValueSlot).OrTypedNilFunc());
                }
            };
            runtime.SetFinalizer(o.OrTypedNil(), (Ꮡf.ValueSlot).OrTypedNilFunc());
            runtime.SetFinalizer(o.next.OrTypedNil(), (Ꮡf.ValueSlot).OrTypedNilFunc());
        }
    })();
    foreach (var _ᴛ2 in range(400)) {
        runtime.GC();
        time.Sleep(time.Millisecond);
        if (Ꮡn.Load() >= 1600) {
            break;
        }
    }
    return Ꮡn.Load();
}

internal static void main() {
    rearmed();
    fmt.Println(seen(3));
    other();
    fmt.Println(seen(2));
    withCleanup();
    fmt.Println(seen(4));
    cleanupInside();
    fmt.Println(seen(2));
    clearedInside();
    fmt.Println(seen(2));
    revive();
    fmt.Println(seen(1));
    outside();
    fmt.Println(seen(1));
    through();
    fmt.Println(seen(2));
    fmt.Println(many());
}

} // end main_package
