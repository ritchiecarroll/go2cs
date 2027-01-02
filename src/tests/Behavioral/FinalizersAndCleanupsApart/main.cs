namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using time = time_package;
using go.os;
using sync;

partial class main_package {

partial struct obj {
    internal array<nint> s = new(8);
}

internal static readonly ж<atomic.Int64> Ꮡfinalized = new StaticBox<atomic.Int64>(default(atomic.Int64));
internal static ref atomic.Int64 finalized => ref ((StaticBox<atomic.Int64>)Ꮡfinalized).ValueSlot;
internal static readonly ж<atomic.Int64> Ꮡcleaned = new StaticBox<atomic.Int64>(default(atomic.Int64));
internal static ref atomic.Int64 cleaned => ref ((StaticBox<atomic.Int64>)Ꮡcleaned).ValueSlot;

internal static partial void register(nint n) {
    for (nint i = 0; i < n; i++) {
        runtime.SetFinalizer(Ꮡ(new obj()), [GoFunc("register.func1")] (ж<obj> _) => {
            Ꮡfinalized.Add(1);
        });
        runtime.AddCleanup(Ꮡ(new obj()), [GoFunc("register.func2")] (nint _) => {
            Ꮡcleaned.Add(1);
        }, 1);
    }
}

internal static partial void finalizer(Action f) {
    runtime.SetFinalizer(Ꮡ(new obj()), [GoFunc("finalizer.func1")] (ж<obj> _) => {
        f();
    });
}

internal static partial void cleanup(Action f) {
    runtime.AddCleanup(Ꮡ(new obj()), [GoFunc("cleanup.func1")] (Action fΔ1) => {
        fΔ1();
    }, f);
}

internal static bool collect(Func<bool> done) {
    for (nint i = 0; i < 200 && !done(); i++) {
        runtime.GC();
        time.Sleep(time.Millisecond);
    }
    return done();
}

internal static void ends() { GoFrame ᒐ = default; try {
    defer(() => fmt.Println("deferred"), ref ᒐ);
    runtime.Goexit();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void child(@string how) {
    runtime.GOMAXPROCS(4);
    var c = new channel<@string>(0);
    ref var got = ref heap(new atomic.Value(), out var Ꮡgot);
    var cʗ1 = c;
    var wait = [GoFunc("child.func1")] () => {
        Ꮡgot.Store(ᐸꟷ(cʗ1));
    };
    var cʗ2 = c;
    var send = [GoFunc("child.func2")] () => {
        cʗ2.ᐸꟷ("sent");
    };
    var gotten = [GoFunc("child.func3")] () => Ꮡgot.Load() != nil;
    [GoFunc("child.func4")] void some() {
        register(50);
        collect([GoFunc("child.func4.1")] () => Ꮡfinalized.Load() > 40 && Ꮡcleaned.Load() > 40);
    }
    switch (ᐧ) {
    case {} when how == "a finalizer waits for a cleanup"u8: {
        finalizer(wait);
        cleanup(send);
        fmt.Println(collect(gotten), Ꮡgot.Load());
        break;
    }
    case {} when how == "a cleanup waits for a finalizer"u8: {
        cleanup(wait);
        finalizer(send);
        fmt.Println(collect(gotten), Ꮡgot.Load());
        break;
    }
    case {} when how == "Goexit in a finalizer"u8: {
        finalizer(ends);
        collect([GoFunc("child.func5")] () => false);
        some();
        fmt.Println(Ꮡfinalized.Load(), Ꮡcleaned.Load() > 40);
        break;
    }
    case {} when how == "Goexit in a cleanup"u8: {
        cleanup(ends);
        collect([GoFunc("child.func6")] () => false);
        some();
        fmt.Println(Ꮡfinalized.Load() > 40, Ꮡcleaned.Load());
        break;
    }}

    fmt.Println("goroutines", runtime.NumGoroutine());
}

internal static void main() {
    if (len(Δos.Args) > 1) {
        child(Δos.Args[1]);
        return;
    }
    var (self, err) = Δos.Executable();
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    foreach (var (_, how) in range(slice<@string>(["a finalizer waits for a cleanup", "a cleanup waits for a finalizer",
        "Goexit in a finalizer", "Goexit in a cleanup"]))) {
        var (@out, errΔ1) = exec.Command(self, how).CombinedOutput();
        fmt.Printf("%s: %v\n%s"u8, how, errΔ1, @out);
    }
}

} // end main_package
