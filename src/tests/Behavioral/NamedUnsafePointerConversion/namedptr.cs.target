namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct intptr /*ж<nint>*/;

partial struct intptrptr /*ж<intptr>*/;

partial struct cellptr /*ж<cell>*/;

internal static readonly ж<array<atomic.Int32>> ᏑfinalizedBy = new StaticBox<array<atomic.Int32>>(new array<atomic.Int32>(4));
internal static ref array<atomic.Int32> finalizedBy => ref ((StaticBox<array<atomic.Int32>>)ᏑfinalizedBy).ValueSlot;

internal static cellptr mintCellptr(nint n) {
    var c = Ꮡ(new cell(n: n));
    runtime.SetFinalizer(c.OrTypedNil(), [GoFunc("mintCellptr.func1")] (ж<cell> cΔ1) => {
        ᏑfinalizedBy.at<atomic.Int32>(cΔ1.n / 100).Add(1);
    });
    return c;
}

internal static void namedPtrArm() {
    ref var n = ref heap<nint>(7, out var Ꮡn);
    stringptr p = new stringptr(@unsafe.Pointer.FromPinnedBox<nint>(new intptr(Ꮡn)));
    fmt.Println("named ptr", ~@unsafe.Pointer.To<nint>(p));

    ref var ip = ref heap<intptr>(out var Ꮡip);

    ip = Ꮡn;
    stringptr q = new stringptr(@unsafe.Pointer.FromPinnedBox<nint>(ip));
    (@unsafe.Pointer.To<nint>(q)).Value = 11;
    fmt.Println("named var write", n, ip.Value);

    stringptr pp = new stringptr(@unsafe.Pointer.FromPinnedBox<intptr>(new intptrptr(Ꮡip)));
    fmt.Println("named ptr to ptr", (~@unsafe.Pointer.To<intptr>(pp)).Value);

    ref var c = ref heap<cell>(new cell(n: 9), out var Ꮡc);
    stringptr r = new stringptr(@unsafe.Pointer.FromPinnedBox<cell>(new cellptr(Ꮡc)));
    churn();
    fmt.Println("named struct ptr after churn", (@unsafe.Pointer.To<cell>(r)).Value.n);

    intptr nilp = default;
    fmt.Println("named nil", new stringptr(@unsafe.Pointer.FromPinnedBox<nint>(nilp)) == default);

    fmt.Println("named same address", (uintptr)ip == (uintptr)Ꮡn, (uintptr)ip == (uintptr)Ꮡn);

    var (viaNamed, viaUnsafe) = (new slice<stringptr>(16), new slice<@unsafe.Pointer>(16));
    var (viaAlias, viaBoth) = (new slice<ptr>(16), new slice<stringptr>(16));
    foreach (var i in range(16)) {
        viaNamed[i] = new stringptr(@unsafe.Pointer.FromPinnedBox<cell>(mintCellptr(i)));
        viaUnsafe[i] = @unsafe.Pointer.FromPinnedBox<cell>(mintCellptr(100 + i));
        viaAlias[i] = ptr.FromPinnedBox<cell>(mintCellptr(200 + i));
        viaBoth[i] = (stringptr)@unsafe.Pointer.FromPinnedBox<cell>(mintCellptr(300 + i));
    }
    foreach (var _ᴛ1 in range(3)) {
        churn();
    }
    fmt.Println("named finalized", ᏑfinalizedBy.at<atomic.Int32>(0).Load(), ᏑfinalizedBy.at<atomic.Int32>(1).Load(), ᏑfinalizedBy.at<atomic.Int32>(2).Load(), ᏑfinalizedBy.at<atomic.Int32>(3).Load());
    nint sum = 0;
    foreach (var i in range(16)) {
        sum += (@unsafe.Pointer.To<cell>(viaNamed[i])).Value.n + (@unsafe.Pointer.To<cell>(viaUnsafe[i])).Value.n + (@unsafe.Pointer.To<cell>(viaAlias[i])).Value.n + (@unsafe.Pointer.To<cell>((@unsafe.Pointer)viaBoth[i])).Value.n;
    }
    fmt.Println("named retained", sum);
    runtime.KeepAlive(viaNamed);
    runtime.KeepAlive(viaUnsafe);
    runtime.KeepAlive(viaAlias);
    runtime.KeepAlive(viaBoth);
}

} // end main_package
