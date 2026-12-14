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

internal static (ж<pod>, error) lookup(@string name) { return (Ꮡ(new pod(name: name)), default); }

internal static (ж<pod>, error) query(@string name, nint limit) { return (Ꮡ(new pod(name: fmt.Sprint(name, limit))), default); }

internal static void main() {
    var fn = new lib.ListFunc<ж<pod>>(mk);
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(fn));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new lib.ListFunc<ж<pod>>(mk)));
    fmt.Println(lib.Named<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>("named", fn));
    fmt.Println(lib.Twice<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(fn));
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>([GoFunc("main.func1")] () => (Ꮡ(new pod(name: "lit")), default)));
    fmt.Println(lib.Lookup<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new lib.LookupFunc<ж<pod>>(lookup)));
    fmt.Println(lib.Query<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(new lib.QueryFunc<ж<pod>>(query)));
}

} // end main_package
