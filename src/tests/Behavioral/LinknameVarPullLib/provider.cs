namespace go;

// import _ "unsafe" (nothing to initialize)

partial class LinknameVarPullLib_package {

public static @string secret = "pulled across the linkname";

public static UntypedInt Limit => 16;

partial struct Meter {
    public nint N;
}

public static nint advance(ж<Meter> Ꮡm, nint by) {
    ref var m = ref Ꮡm.DerefOrNull();

    m.N += by;
    return m.N;
}

public static (nint, error) level(ж<Meter> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    return (m.N, default);
}

} // end LinknameVarPullLib_package
