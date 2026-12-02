namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint limit = 3;

internal static bool ready;
internal static void initᴛready() { ready = start(); }

internal static partial bool start() {
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("start.func1")] () => {
        doneʗ1.ᐸꟷ(limit * 2);
    });
    fmt.Println("got", ᐸꟷ(done));
    return true;
}

internal static void main() { fmt.Println("main", ready); }

} // end main_package
