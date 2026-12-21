namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial struct Pointer<T> {
    internal ж<T> v;
}

public static ж<T> Load<T>(this ref Pointer<T> p) { return p.v; }

partial interface loader {
    ж<nint> Load();
}

internal static partial void main() {
    ref var a1 = ref heap<nint>(out var Ꮡa1);
    a1 = 3;
    ref var a2 = ref heap<nint>(out var Ꮡa2);
    a2 = 4;
    loader local = new Pointerжloader(Ꮡ(new Pointer<nint>(v: Ꮡa1)));
    var ap = @new<atomic.Pointer<nint>>();
    ap.Store(Ꮡa2);
    loader foreign = new atomic_Pointerжloader(ap);
    var evalᴛ1 = local.Load();
    var evalᴛ2 = foreign.Load();
    fmt.Println("local:", evalᴛ1.Value, "foreign:", evalᴛ2.Value);
}

} // end main_package
