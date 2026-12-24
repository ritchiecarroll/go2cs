namespace go;

using gofs = io.fs_package;
using os = os_package;
using Δfs = io.fs_package;

partial class main_package {

partial struct fs {
    internal @string root;
}

internal static ж<fs> newFS(@string r) { return Ꮡ(new fs(r)); }

internal static error open(this ref fs f, @string p) {
    error e = new gofs.PathErrorжerror(Ꮡ(new gofs.PathError(Op: "open", Path: p, Err: gofs.ErrNotExist)));
    var (list, _) = os.ReadDir("/nowhere"); if (len(list) != 0) {
        return default;
    }
    return e;
}

} // end main_package
