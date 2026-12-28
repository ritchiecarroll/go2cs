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
    Δlog.Printf("Usage: %s < toml-file\n", path.Base(os.Args[0]));
    flag.PrintDefaults();
    os.Exit(1);
}

internal static partial void main() {
    if (flag.NArg() != 0) {
        flag.Usage();
    }

    ref var decoded = ref heap<any>(out var Ꮡdecoded);
    {
        var (_, err) = toml.NewDecoder(new os_FileжReader(os.Stdin)).Decode(Ꮡdecoded); if (err != nil) {
            Δlog.Fatalf("Error decoding TOML: %s", err);
        }
    }

    var j = json.NewEncoder(new os.FileжWriter(os.Stdout));
    j.SetIndent("", "  ");
    {
        var err = j.Encode(tag.Add("", decoded)); if (err != nil) {
            Δlog.Fatalf("Error encoding JSON: %s", err);
        }
    }
}

} // end main_package
