namespace go;

using json = encoding.json_package;
using flag = flag_package;
using Δlog = log_package;
using os = os_package;
using path = path_package;
using toml = github.com.BurntSushi.toml_package;
using tag = github.com.BurntSushi.toml.@internal.tag_package;
using encoding;
using github.com.BurntSushi;
using github.com.BurntSushi.toml.@internal;
using Δio = io_package;

partial class main_package {

internal static void init() {
    Δlog.SetFlags(0);
    flag.Usage = usage;
    flag.Parse();
}

internal static void usage() {
    Δlog.Printf("Usage: %s < json-file\n", path.Base(os.Args[0]));
    flag.PrintDefaults();
    os.Exit(1);
}

internal static partial void main() {
    if (flag.NArg() != 0) {
        flag.Usage();
    }

    ref var tmp = ref heap<any>(out var Ꮡtmp);
    var errΔ1 = json.NewDecoder(new os_FileжReader(os.Stdin)).Decode(Ꮡtmp); if (errΔ1 != nil) {
        Δlog.Fatalf("Error decoding JSON: %s", errΔ1);
    }

    var (rm, err) = tag.Remove(tmp);
    if (err != nil) {
        Δlog.Fatalf("Error decoding JSON: %s", err);
    }

    var errΔ2 = toml.NewEncoder(new os.FileжWriter(os.Stdout)).Encode(rm); if (errΔ2 != nil) {
        Δlog.Fatalf("Error encoding TOML: %s", errΔ2);
    }
}

} // end main_package
