namespace go;

using json = encoding.json_package;
using errors = errors_package;
using flag = flag_package;
using fmt = fmt_package;
using Δio = io_package;
using Δlog = log_package;
using os = os_package;
using path = path_package;
using strings = strings_package;
using tabwriter = text.tabwriter_package;
using time = time_package;
using toml = github.com.BurntSushi.toml_package;
using encoding;
using github.com.BurntSushi;
using text;

partial class main_package {

internal static readonly ж<bool> ᏑflagTypes = new StaticBox<bool>(false);
internal static ref bool flagTypes => ref ((StaticBox<bool>)ᏑflagTypes).ValueSlot;
internal static readonly ж<bool> ᏑflagJSON = new StaticBox<bool>(false);
internal static ref bool flagJSON => ref ((StaticBox<bool>)ᏑflagJSON).ValueSlot;
internal static readonly ж<bool> ᏑflagTime = new StaticBox<bool>(false);
internal static ref bool flagTime => ref ((StaticBox<bool>)ᏑflagTime).ValueSlot;

internal static void init() {
    Δlog.SetFlags(0);
    flag.BoolVar(ᏑflagTypes, "types", flagTypes, "Show the types for every key.");
    flag.BoolVar(ᏑflagTime, "time", flagTypes, "Show how long the parsing took.");
    flag.BoolVar(ᏑflagJSON, "json", flagTypes, "Output parsed document as JSON.");
    flag.Usage = usage;
    flag.Parse();
}

internal static void usage() {
    Δlog.Printf("Usage: %s toml-file [ toml-file ... ]\n", path.Base(os.Args[0]));
    flag.PrintDefaults();
    os.Exit(1);
}

internal static void main() {
    if (flag.NArg() < 1 || flag.Args()[0] == "-") {
        read("-", new os_FileжReader(os.Stdin));
        return;
    }

    foreach (var (_, f) in range(flag.Args())) {
        var (fp, err) = os.Open(f);
        if (err != nil) {
            Δlog.Fatalf("reading %q: %s", f, err);
        }
        read(f, new os_FileжReader(fp));
        fp.Close();
    }
}

internal static void read(@string f, Δio.Reader fp) {
    var (d, err) = Δio.ReadAll(fp);
    if (err != nil) {
        Δlog.Fatalf("Error in '%s': %s", f, err);
    }

    ref var tmp = ref heap<any>(out var Ꮡtmp);
    var start = time.Now();
    (var md, err) = toml.Decode((@string)d, Ꮡtmp);
    if (err != nil) {
        ref var perr = ref heap(new toml.ParseError(), out var Ꮡperr);
        if (errors.As(err, Ꮡperr)) {
            Δlog.Fatalf("Error in '%s': %s", f, perr.ErrorWithPosition());
        }
        Δlog.Fatalf("Error in '%s': %s", f, err);
    }
    if (flagTime) {
        fmt.Printf("%f\n"u8, time.Since(start).Seconds());
    }
    if (flagTypes) {
        printTypes(md);
    }
    if (flagJSON) {
        var enc = json.NewEncoder(new os.FileжWriter(os.Stdout));
        enc.SetEscapeHTML(false);
        enc.SetIndent("", "  ");
        enc.Encode(tmp);
    }
}

internal static void printTypes(toml.MetaData md) {
    var tabw = tabwriter.NewWriter(new os.FileжWriter(os.Stdout), 0, 0, 2, (byte)' ', 0);
    foreach (var (_, key) in range(md.Keys())) {
        fmt.Fprintf(new tabwriter_WriterжWriter(tabw), "%s%s\t%s\n"u8,
            strings.Repeat("    ", len(key) - 1), key, md.Type(key.ꓸꓸꓸ));
    }
    tabw.Flush();
}

} // end main_package
