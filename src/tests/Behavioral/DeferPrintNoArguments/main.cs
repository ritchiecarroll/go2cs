namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

internal static void deferred() { GoFrame ᒐ = default; try {
    defer(() => fmt.Println("deferred first, runs last"), ref ᒐ);
    defer(() => println(), ref ᒐ);
    defer(() => print(), ref ᒐ);
    defer(ᴛ1 => println(ᴛ1), (@string)"with an argument", ref ᒐ);
    fmt.Println("body");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ inLoop() { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("inLoop.func1")] () => {
        n *= 10;
    }, ref ᒐ);
    foreach (var i in range(3)) {
        defer(() => println(), ref ᒐ);
        n += i;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void recovers() { GoFrame ᒐ = default; try {
    defer([GoFunc("recovers.func1")] () => {
        fmt.Println("recovered", recover());
    }, ref ᒐ);
    defer(() => println(), ref ᒐ);
    throw panic("p");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() { GoFrame ᒐ = default; try {
    deferred();
    fmt.Println(inLoop());
    recovers();
    goǃ(() => println());
    goǃ(() => print());
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ(Ꮡwg.Done);
    Ꮡwg.Wait();

    [GoFunc("main.func1")] void printlnΔ1() {
        fmt.Println("own println");
    }
    var printlnʗ1 = printlnΔ1;
    defer(printlnʗ1, ref ᒐ);
    fmt.Println("done");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
