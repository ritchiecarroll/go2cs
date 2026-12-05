namespace go;

using fmt = fmt_package;
using spl = global::go.go.namedunsafeptr.spl_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static spl.Ptr ptrTo(ж<nint> c) { return new spl.Ptr(@unsafe.Pointer.FromPinnedBox(c)); }

internal static void importedArm() {
    ref var n = ref heap<nint>(41, out var Ꮡn);
    fmt.Println("imported", spl.ReadInt(new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡn)), 0), spl.ReadInt(ptrTo(Ꮡn), 1));

    var (m, k) = (@new<nint>(), @new<nint>());
    (m.Value, k.Value) = (7, 9);
    spl.Keep(0, new spl.Ptr(@unsafe.Pointer.FromPinnedBox(m)));
    spl.Keep(1, ptrTo(k));
    (m, k) = (default, default);
    churn();
    fmt.Println("imported retained", spl.ReadKept(0), spl.ReadKept(1), m == nil, k == nil);
}

} // end main_package
