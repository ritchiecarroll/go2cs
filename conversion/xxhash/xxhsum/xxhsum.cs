namespace go.github.com.cespare.xxhash.v2;

using fmt = fmt_package;
using io = io_package;
using os = os_package;
using xxhash = go.github.com.cespare.xxhash.v2.xxhash_package;
using go.github.com.cespare.xxhash.v2;

partial class main_package {

internal static void main() {
    if (contains(os.Args[1..], "-h")) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), """
Usage:
  %s [filenames]
If no filenames are provided or only - is given, input is read from stdin.

"""u8.Raw(), os.Args[0]);
        os.Exit(1);
    }
    if (len(os.Args) < 2 || len(os.Args) == 2 && os.Args[1] == "-") {
        printHash(new os_FileжReader(os.Stdin), "-");
        return;
    }
    foreach (var (_, path) in range(os.Args[1..])) {
        var (f, err) = os.Open(path);
        if (err != nil) {
            fmt.Fprintln(new os.FileжWriter(os.Stderr), err);
            continue;
        }
        printHash(new os_FileжReader(f), path);
        f.Close();
    }
}

internal static bool contains(slice<@string> ss, @string s) {
    foreach (var (_, s1) in range(ss)) {
        if (s1 == s) {
            return true;
        }
    }
    return false;
}

internal static void printHash(io.Reader r, @string name) {
    var h = xxhash.New();
    var (_, err) = io.Copy(new xxhash_DigestжWriter(h), r); if (err != nil) {
        fmt.Fprintln(new os.FileжWriter(os.Stderr), err);
        return;
    }
    fmt.Printf("%016x  %s\n"u8, h.Sum64(), name);
}

} // end main_package
