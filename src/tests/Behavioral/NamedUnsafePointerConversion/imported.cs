namespace go;

using fmt = fmt_package;
using spl = global::go.go.namedunsafeptr.spl_package;
using @unsafe = unsafe_package;
using bytes = bytes_package;

partial class main_package {

internal static spl.Ptr ptrTo(ж<nint> c) { return new spl.Ptr(@unsafe.Pointer.FromPinnedBox(c)); }

internal static void importedArm() {
    ref var n = ref heap<nint>(41, out var Ꮡn);
    fmt.Println("imported", spl.ReadInt(new spl.Ptr(@unsafe.Pointer.FromPinnedBox(Ꮡn)), 0), spl.ReadInt(ptrTo(Ꮡn), 1));

    var (m, k) = (@new<nint>(), @new<nint>());
    m.Value = 7;
    k.Value = 9;
    spl.Keep(0, new spl.Ptr(@unsafe.Pointer.FromPinnedBox(m)));
    spl.Keep(1, ptrTo(k));
    (m, k) = (default, default);
    churn();
    fmt.Println("imported retained", spl.ReadKept(0), spl.ReadKept(1), m == nil, k == nil);

    var (fp, fr) = (spl.NewP(5), spl.NewR("abc"));
    spl.Ptr sp = new spl.Ptr(@unsafe.Pointer.FromPinnedBox<spl.secret>(fp));
    spl.Ptr sr = new spl.Ptr(@unsafe.Pointer.FromPinnedBox<bytes.Buffer>(fr));
    fmt.Println("imported foreign", spl.GetP((spl.P)@unsafe.Pointer.To<spl.secret>(sp)), spl.LenR((spl.R)@unsafe.Pointer.To<bytes.Buffer>(sr)));
}

} // end main_package
