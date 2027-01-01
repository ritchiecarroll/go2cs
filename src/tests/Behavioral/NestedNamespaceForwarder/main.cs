namespace go;

using fmt = fmt_package;
using osexec = os.exec_package;
using lib = NestedNamespaceForwarder.lib_package;
using NestedNamespaceForwarder;
using exec = os.exec_package;

partial class main_package {

partial struct MainWrapper {
    /*embed*/ public ж<os.exec_package.ExitError> ExitError;
}

partial interface errorCoder {
    @string Error();
    nint ExitCode();
}

internal static partial void main() {
    foreach (var (_, line) in range(lib.Probe())) {
        fmt.Println(line);
    }

    errorCoder m = new MainWrapper(Ꮡ(new osexec.ExitError()));
    fmt.Println(m.Error(), m.ExitCode());
}

} // end main_package
