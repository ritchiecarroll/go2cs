namespace go;

using fmt = fmt_package;
// import _ "unsafe" (nothing to initialize)
using LinknameVarPullLib = LinknameVarPullLib_package;

partial class main_package {

internal static @string secret { get => go.LinknameVarPullLib_package.secret; set => go.LinknameVarPullLib_package.secret = value; }

internal static nint limit;

internal static nint brute;

/*linkname*/ internal static partial nint advance(ж<LinknameVarPullLib.Meter> m, nint by) {
    return LinknameVarPullLib.advance(m, by);
}

/*linkname*/ internal static partial (nint, error) read(ж<LinknameVarPullLib.Meter> m) {
    var (ᴛ1, ᴛ2) = LinknameVarPullLib.level(m);
    return (ᴛ1, ᴛ2);
}

internal static void main() {
    fmt.Println(secret);

    fmt.Println(limit, brute);
    (limit, brute) = (3, limit + 4);
    fmt.Println(limit, brute);

    var m = Ꮡ(new LinknameVarPullLib.Meter(N: 1));
    fmt.Println(advance(m, 2), m.N);
    var (ᴛ1, ᴛ2) = read(m);
    fmt.Println(ᴛ1, ᴛ2);
}

} // end main_package
