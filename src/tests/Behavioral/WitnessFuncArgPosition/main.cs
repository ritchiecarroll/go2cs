namespace go;

using fmt = fmt_package;
using lib = WitnessFuncArgPosition.lib_package;
using WitnessFuncArgPosition;

partial class main_package {

partial struct pod {
    internal @string name;
}

internal static @string Kind(this ref pod p) { return "pod:"u8 + p.name; }

internal static (ж<pod>, error) mk() { return (Ꮡ(new pod(name: "a")), default); }

internal static void main() {
    var fn = new lib.ListFunc<ж<pod>>(mk);
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(builtin.widenResult<ж<pod>, lib.Object>(fn, elemᴛ0 => new podжObject(elemᴛ0))));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new lib.ListFunc<ж<pod>>(builtin.widenResult<ж<pod>, lib.Object>(mk, elemᴛ0 => new podжObject(elemᴛ0)))));
    fmt.Println(lib.Named<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>("named", builtin.widenResult<ж<pod>, lib.Object>(fn, elemᴛ1 => new podжObject(elemᴛ1))));
    fmt.Println(lib.Twice<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(builtin.widenResult<ж<pod>, lib.Object>(fn, elemᴛ0 => new podжObject(elemᴛ0))));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(builtin.widenResult<ж<pod>, lib.Object>([GoFunc("main.func1")] () => (Ꮡ(new pod(name: "lit")), default), elemᴛ0 => new podжObject(elemᴛ0))));
}

} // end main_package
