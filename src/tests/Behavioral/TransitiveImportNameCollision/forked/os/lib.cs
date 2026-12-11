namespace go.TransitiveImportNameCollision.forked;

using os = go.os_package;
using fs = io.fs_package;
using go;
using io;

partial class os_package {

partial struct Modes /*map[@string, fs.FileMode]*/;

internal static nint Dirs⁔(/*this*/ Modes m) {
    nint n = 0;
    foreach (var (_, v) in m) {
        if (v.IsDir()) {
            n++;
        }
    }
    return n;
}

public static fs.FileMode Dir() { return (fs.FileMode)(os.ModeDir | 493); }

} // end os_package
