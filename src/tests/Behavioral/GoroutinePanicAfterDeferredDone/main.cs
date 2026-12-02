namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;

partial class main_package {

internal static partial void main() {
    runtime.GOMAXPROCS(1);

    fmt.Println("before goroutine panic");

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);

    goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        throw panic("panic after deferred Done");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    Ꮡwg.Wait();
}

} // end main_package
