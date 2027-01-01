namespace go.github.com.mattn.go_colorable.cmd;

using io = io_package;
using os = os_package;
using colorable = go.github.com.mattn.go_colorable.colorable_package;
using go.github.com.mattn.go_colorable;

partial class main_package {

internal static void main() {
    io.Copy(colorable.NewColorableStdout(), new os_FileжReader(os.Stdin));
}

} // end main_package
