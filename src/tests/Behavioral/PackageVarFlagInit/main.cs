namespace go;

using flag = flag_package;
using fmt = fmt_package;

partial class main_package {

internal static ж<bool> verbose = flag.Bool("v", false, "verbose output");
internal static ж<nint> level = flag.Int("level", 1, "detail level");

internal static void main() {
    var err = flag.CommandLine.Parse(["-v", "-level", "3"]);
    fmt.Println("parse error:", err);
    fmt.Println("verbose:", verbose.Value, "level:", level.Value);
}

} // end main_package
