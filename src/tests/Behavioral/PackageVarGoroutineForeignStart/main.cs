namespace go;

using fmt = fmt_package;
using helperstart = PackageVarGoroutineForeignStart.helperstart_package;
using timerstart = PackageVarGoroutineForeignStart.timerstart_package;
using wgstart = PackageVarGoroutineForeignStart.wgstart_package;
using PackageVarGoroutineForeignStart;

partial class main_package {

internal static void main() {
    fmt.Println(wgstart.Total, helperstart.Doubled, timerstart.Timed);
}

} // end main_package
