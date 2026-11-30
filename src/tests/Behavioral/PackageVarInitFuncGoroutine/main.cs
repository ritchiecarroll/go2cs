namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static nint @base = 7;

internal static nint square(nint n) { return n * n; }

internal static nint result;

[MethodImpl(MethodImplOptions.NoInlining)] [GoInit] internal static void init() {
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("init.0.func1")] () => {
        var evalᴛ1 = square(@base);
        doneʗ1.ᐸꟷ(evalᴛ1);
    });
    result = ᐸꟷ(done);
    fmt.Println("init", result);
}

internal static void main() { fmt.Println("main", result); }

} // end main_package
