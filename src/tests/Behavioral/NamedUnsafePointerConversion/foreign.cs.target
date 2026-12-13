namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using spl = global::go.go.namedunsafeptr.spl_package;

partial class main_package {

partial struct Foreign2 /*global::go.unsafe_package.Pointer*/;

internal static void foreignArm() {
    ref var n = ref heap<nint>(5, out var Ꮡn);
    Foreign2 z = default;
    Foreign2 f = (Foreign2)@unsafe.Pointer.FromPinnedBox(Ꮡn);
    spl.Ptr s = (spl.Ptr)(@unsafe.Pointer)f;
    Foreign2 g = (Foreign2)(@unsafe.Pointer)s;
    fmt.Println("foreign2", z == default, f != default, g == f, spl.ReadInt(s, 1), ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)g));
}

} // end main_package
