namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

partial interface Invoker {
    error Invoke();
}

partial struct removeAll /*@string*/;

internal static error Invoke(this removeAll r) {
    fmt.Println("invoke", (@string)r);
    return default;
}

partial struct point {
    public nint X, Y;
}

internal static error Invoke(this point p) {
    fmt.Println("invoke point", p.X, p.Y);
    return default;
}

public static void AppendInvoke(ж<error> Ꮡinto, Invoker invoker) {
    ref var into = ref Ꮡinto.DerefOrNull();

    var err = invoker.Invoke(); if (err != nil) {
        into = err;
    }
}

internal static void echo(any v) { fmt.Println("deferred", v); }

internal static error /*err*/ run(@string dir) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.ValueSlot;

    defer((ᴛ1, ᴛ2) => AppendInvoke(ᴛ1, ᴛ2), Ꮡerr, (removeAll)dir, ref ᒐ);
    fmt.Println("running in", dir);
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡerr.ValueSlot; }

internal static void deferValues() { GoFrame ᒐ = default; try {
    nint n = 7;
    var s = slice<nint>([1, 2]);
    ref var p = ref heap<point>(new point(3, 4), out var Ꮡp);
    defer(ᴛ1 => echo(ᴛ1), n, ref ᒐ);
    defer(ᴛ1 => echo(ᴛ1), s, ref ᒐ);
    defer(ᴛ1 => echo(ᴛ1), p, ref ᒐ);
    (n, s, p) = (70, default, new point());
    fmt.Println("changed", n, s, p);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goValues() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    nint x = 7;
    goǃ((ᴛ1, ᴛ2) => reportValue(ᴛ1, ᴛ2), Ꮡwg, x);
    Ꮡwg.Wait();

    ref var err = ref heap<error>(out var Ꮡerr);
    Ꮡwg.Add(1);
    goǃ([GoFunc("goValues.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        AppendInvoke(Ꮡerr, new point(5, 6));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();

    Ꮡwg.Add(1);
    goǃ((ᴛ1, ᴛ2) => invokeAndDone(ᴛ1, ᴛ2), Ꮡwg, new point(8, 9));
    Ꮡwg.Wait();
}

internal static void reportValue(ж<Δsync.WaitGroup> wg, any v) { GoFrame ᒐ = default; try {
    defer(wg.Done, ref ᒐ);
    fmt.Println("go any", v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void invokeAndDone(ж<Δsync.WaitGroup> wg, Invoker invoker) { GoFrame ᒐ = default; try {
    defer(wg.Done, ref ᒐ);
    invoker.Invoke();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    fmt.Println(run("tmp"));
    deferValues();
    goValues();
}

} // end main_package
