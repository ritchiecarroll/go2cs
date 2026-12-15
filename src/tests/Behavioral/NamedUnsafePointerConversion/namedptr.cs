namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial class intptr /*ж<nint>*/;

partial class intptrptr /*ж<intptr>*/;

partial class cellptr /*ж<cell>*/;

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

    fmt.Println("named same address", (uintptr)ip == (uintptr)Ꮡn);
}

} // end main_package
