namespace go;

using fmt = fmt_package;
using Δruntime = runtime_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial @string here() {
    var (pc, _, line, _) = Δruntime.Caller(1);
    return fmt.Sprintf("%s:%d"u8, Δruntime.FuncForPC(pc).Name(), line);
}

internal static @string direct = here();

internal static @string viaClosure = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] @string () => {
    return here();
})();

internal static @string viaClosure2 = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] @string () => {
    return here();
})();

internal static void initΔ1() { fmt.Println("main.go init 1:", here()); }

internal static void initΔ2() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.2.func1")] @string literal() => here();
    fmt.Println("main.go init 2:", here(), "literal:", literal());
}

internal static void main() {
    fmt.Println("direct:", direct);
    fmt.Println("viaClosure:", viaClosure);
    fmt.Println("viaClosure2:", viaClosure2);
    stacks();
}

} // end main_package
