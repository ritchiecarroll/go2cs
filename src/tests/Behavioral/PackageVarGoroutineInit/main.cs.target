namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint answer;
internal static void initᴛanswer() { answer = compute(6, 7); }

internal static partial nint compute(nint a, nint b) {
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("compute.func1")] (nint x, nint y) => {
        doneʗ1.ᐸꟷ(x * y);
    }, a, b);
    nint v = ᐸꟷ(done);
    fmt.Println("init var answer", v);
    return v;
}

internal static void init() { fmt.Println("init"); }

internal static void main() { fmt.Println("main", answer); }

} // end main_package
