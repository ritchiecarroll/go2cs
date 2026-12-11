global using Modes = go.map<go.@string, go.io.fs_package.FileMode>;

namespace go;

using fmt = fmt_package;
using fs = io.fs_package;
using lib = DefinedMapAliasParenDeref.lib_package;
using DefinedMapAliasParenDeref;
using io;

partial class main_package {

partial struct modes /*map<@string, io.fs.FileMode>*/;

internal static nint dirs(this modes m) {
    nint n = 0;
    foreach (var (_, mode) in m) {
        if (mode.IsDir()) {
            n++;
        }
    }
    return n;
}

internal static void main() {
    lib.Export e = default;
    ref var w = ref heap<libꓸFields>(out var Ꮡw);
    e.Set(Ꮡw, 7, (fs.FileMode)(fs.ModeDir | 493));
    fmt.Println("fields:", e.Has(w, 7), e.Has(w, 8), e.Get(w, 7), e.Count(1, 0));

    ref var a = ref heap<slice<ж<lib.Named>>>(slice<ж<lib.Named>>([Ꮡ(new lib.Named(Name: "x")), Ꮡ(new lib.Named(Name: "y")), Ꮡ(new lib.Named(Name: "z"))]), out var Ꮡa);
    fmt.Println("deref:", lib.Names(Ꮡa), lib.Total(Ꮡa));

    var m = new modes(new map<@string, fs.FileMode>{["a"] = fs.ModeDir, ["b"] = 0});
    fmt.Println("modes:", m.dirs());
}

} // end main_package
