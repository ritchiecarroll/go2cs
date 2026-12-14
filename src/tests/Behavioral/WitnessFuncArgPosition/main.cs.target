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
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(fn));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new lib.ListFunc<ж<pod>>(mk)));
    fmt.Println(lib.Named<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>("named", fn));
    fmt.Println(lib.Twice<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(fn));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>([GoFunc("main.func1")] () => (Ꮡ(new pod(name: "lit")), default)));
}

} // end main_package
