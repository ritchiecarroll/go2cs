namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using waits = PackageVarImportInitGoroutine.waits_package;
using PackageVarImportInitGoroutine;
using go.os;

partial class main_package {

internal static void main() {
    fmt.Println("result", waits.Result);

    if (len(Δos.Args) > 1) {
        return;
    }

    var (self, err) = Δos.Executable();

    if (err != nil) {
        throw panic(err);
    }

    foreach (var (_, setting) in range(slice<@string>(["DOTNET_TieredCompilation=0", "DOTNET_TC_QuickJit=0"]))) {
        var child = exec.Command(self, "child");
        child.Env = append(Δos.Environ(), setting);
        var (@out, errΔ1) = child.CombinedOutput();
        fmt.Printf("%s: %s%v\n"u8, setting, @out, errΔ1);
    }
}

} // end main_package
