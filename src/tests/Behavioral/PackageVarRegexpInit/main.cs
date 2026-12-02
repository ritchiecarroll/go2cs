namespace go;

using fmt = fmt_package;

partial class main_package {

internal static bool first;
internal static void initᴛfirst() { first = note(word.MatchString("aaa")); }

internal static bool note(bool matched) {
    fmt.Println("init var first, matched:", matched);
    return matched;
}

internal static void main() { fmt.Println("main must not run", first, bad.OrTypedNil()); }

} // end main_package
