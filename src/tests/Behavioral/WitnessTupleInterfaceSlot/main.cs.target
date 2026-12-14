namespace go;

using fmt = fmt_package;
using lib = WitnessTupleInterfaceSlot.lib_package;
using WitnessTupleInterfaceSlot;

partial class main_package {

partial struct pod {
    internal @string name;
}

internal static @string Kind(this ж<pod> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "pod(nil)";
    }
    return "pod:"u8 + p.name;
}

internal static void main() {
    var good = new lib.Source<ж<pod>>(List: [GoFunc("main.func1")] () => (Ꮡ(new pod("a")), default));
    fmt.Println(lib.Check<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good));

    var (o, err) = lib.Get<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good);
    fmt.Println(o.Kind(), err);

    var typedNil = new lib.Source<ж<pod>>(List: [GoFunc("main.func2")] () => (default, default));
    fmt.Println(lib.Check<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(typedNil));

    var failing = new lib.Source<ж<pod>>(List: [GoFunc("main.func3")] () => (default, lib.ErrGone));
    fmt.Println(lib.Failing<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(failing));
}

} // end main_package
