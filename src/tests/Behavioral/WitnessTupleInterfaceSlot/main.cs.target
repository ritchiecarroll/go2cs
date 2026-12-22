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

internal static @string Reach(this ж<pod> Ꮡp) { return "reach:"u8 + Ꮡp.Kind(); }

internal static void main() {
    var good = new lib.Source<ж<pod>>(List: [GoFunc("main.func1")] () => (Ꮡ(new pod("a")), default));
    fmt.Println(lib.Check<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good));

    var (o, err) = lib.Get<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good);
    fmt.Println(o.Kind(), err);

    var typedNil = new lib.Source<ж<pod>>(List: [GoFunc("main.func2")] () => (default, default));
    fmt.Println(lib.Check<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(typedNil));

    var failing = new lib.Source<ж<pod>>(List: [GoFunc("main.func3")] () => (default, lib.ErrGone));
    fmt.Println(lib.Failing<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(failing));

    fmt.Println(lib.Define<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good));
    fmt.Println(lib.Poll<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(good));

    var reach = [GoFunc("main.func4")] (ж<pod>, error) () => (Ꮡ(new pod("r")), default);
    fmt.Println(lib.ReachAssign(builtin.widenResult<ж<pod>, lib.Reacher>(reach, elemᴛ0 => new podжReacher(elemᴛ0))));
    fmt.Println(lib.ReachDefine(builtin.widenResult<ж<pod>, lib.Reacher>(reach, elemᴛ0 => new podжReacher(elemᴛ0))));
    (var r, err) = lib.ReachReturn<ж<pod>, lib.ReacherΔshapeDyn<ж<pod>>>(reach);
    fmt.Println(r.Reach(), err);
    ж<pod> none = default;
    var noneʗ1 = none;
    fmt.Println(lib.ReachVar<lib.Reacher, lib.ReacherΔshapeOf<lib.Reacher>>([GoFunc("main.func5")] (lib.Reacher, lib.Reacher) () => (new podжReacher(Ꮡ(new pod("x"))), new podжReacher(noneʗ1))));
    var noneʗ2 = none;
    fmt.Println(lib.ReachVar<ж<pod>, lib.ReacherΔshapeDyn<ж<pod>>>([GoFunc("main.func6")] (ж<pod>, ж<pod>) () => (Ꮡ(new pod("y")), noneʗ2)));
    fmt.Println(lib.ReachArg<ж<pod>, lib.ReacherΔshapeDyn<ж<pod>>>(reach));
    fmt.Println(lib.ReachKept<podжReacherᴾ>(() => reach(), Ꮡ(new pod("k"))));
}

} // end main_package
