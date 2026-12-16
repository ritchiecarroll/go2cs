namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

internal static readonly ж<atomic.Int32> Ꮡfinalized = new StaticBox<atomic.Int32>(default(atomic.Int32));
internal static ref atomic.Int32 finalized => ref ((StaticBox<atomic.Int32>)Ꮡfinalized).ValueSlot;

internal static void setThroughPT(ж<nint> c) {
    var p = new PT(c);
    runtime.SetFinalizer((p ?? (PT)nil), [GoFunc("setThroughPT.func1")] (PT _) => {
        Ꮡfinalized.Add(1);
    });
}

internal static void churn() {
    foreach (var _ᴛ1 in range(64)) {
        _ = new slice<byte>((1 << 16));
    }
    runtime.GC();
}

internal static void finalizerArm() {
    var cells = new slice<ж<nint>>(16);
    foreach (var i in range(len(cells))) {
        cells[i] = @new<nint>();
        cells[i].Value = i;
        setThroughPT(cells[i]);
    }
    foreach (var _ᴛ1 in range(3)) {
        churn();
    }
    nint sum = 0;
    foreach (var (_, c) in range(cells)) {
        sum += c.Value;
    }
    fmt.Println("finalized while the pointee lives", Ꮡfinalized.Load(), "sum", sum);
    runtime.KeepAlive(cells);
}

} // end main_package
