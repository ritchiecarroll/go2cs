namespace go.PackageVarGoroutineForeignStart;

using sync = sync_package;

partial class wgstart_package {

internal static nint @base = 3;

public static readonly ж<nint> ᏑTotal = new StaticBox<nint>(default(nint));
public static ref nint Total => ref ((StaticBox<nint>)ᏑTotal).ValueSlot;
internal static void initᴛTotal() { Total = sum(); }

internal static nint sum() {
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new sync.Mutex(), out var Ꮡmu);
    nint t = 0;

    foreach (var _ᴛ1 in range(3)) {
        Ꮡwg.Go([GoFunc("sum.func1")] () => {
            Ꮡmu.Lock();
            t += @base;
            Ꮡmu.Unlock();
        });
    }

    Ꮡwg.Wait();
    return t;
}

} // end wgstart_package
