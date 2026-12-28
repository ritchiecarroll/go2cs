namespace go;

using fmt = fmt_package;
// import _ "unsafe" (nothing to initialize)
// import _ "LinknameVarPullLib" (nothing to initialize)

partial class main_package {

internal static @string secret { get => global::go.LinknameVarPullLib_package.secret; set => global::go.LinknameVarPullLib_package.secret = value; }

internal static nint limit;

internal static nint brute;

internal static void main() {
    fmt.Println(secret);

    fmt.Println(limit, brute);
    (limit, brute) = (3, limit + 4);
    fmt.Println(limit, brute);
}

} // end main_package
