namespace go.MainGoLibraryName;

partial class compiler_package {

public static readonly @string Version = "v0.1"u8;

public static @string Kind(ж<Context> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (c.Parent == nil) {
        return "root";
    }
    return "child";
}

} // end compiler_package
