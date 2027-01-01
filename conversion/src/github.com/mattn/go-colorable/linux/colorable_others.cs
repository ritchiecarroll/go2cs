namespace go.github.com.mattn.go_colorable;

using io = io_package;
using os = os_package;
// import _ "github.com/mattn/go-isatty" (init forced in ImportInitializers)

partial class colorable_package {

public static io.Writer NewColorable(ж<os.File> @file) {
    if (@file == nil) {
        throw panic("nil passed instead of *os.File to NewColorable()");
    }

    return new os.FileжWriter(@file);
}

public static io.Writer NewColorableStdout() {
    return new os.FileжWriter(os.Stdout);
}

public static io.Writer NewColorableStderr() {
    return new os.FileжWriter(os.Stderr);
}

public static Action EnableColorsStdout(ж<bool> Ꮡenabled) {
    ref var enabled = ref Ꮡenabled.DerefOrNull();

    if (Ꮡenabled != nil) {
        enabled = true;
    }
    return [GoFunc("EnableColorsStdout.func1")] () => {
    };
}

} // end colorable_package
