namespace go;

using fmt = fmt_package;
using os = os_package;
using io;
using Δfs = io.fs_package;

partial class main_package {

internal static partial (@string, Δfs.FileMode) mk(Δfs.FileInfo fi) { return (fi.Name(), (Δfs.FileMode)(fi.Mode() & os.ModeDir)); }

internal static void main() {
    others();
    var (fi, err) = os.Stat(".");
    if (err != nil) {
        throw panic(err);
    }
    var (n, m) = mk(fi);
    var f = newFS("r");
    var evalᴛ1 = f.open("x");
    fmt.Println(n, m, f.root, evalᴛ1, f.OrTypedNil());
}

} // end main_package
