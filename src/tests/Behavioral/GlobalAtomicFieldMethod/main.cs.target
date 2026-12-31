namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial struct controller {
    internal atomic.Int64 total;
}

internal static readonly ж<controller> Ꮡctrl = new StaticBox<controller>(default(controller));
internal static ref controller ctrl => ref ((StaticBox<controller>)Ꮡctrl).ValueSlot;

internal static partial void keep(ж<controller> c) { _ = c; }

internal static void bump() {
    ctrl.total.Add(5);
}

internal static void main() {
    keep(Ꮡctrl);
    bump();
    bump();
    fmt.Println(ctrl.total.Load());
}

} // end main_package
