namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct test {
    internal @string name;
    internal Action run;
}

internal static void main() {
    foreach (var (_, names) in range(slice<slice<test>>([runtimeNames, reflectNames, libraryNames]))) {
        foreach (var (_, t) in range(names)) {
            fmt.Print(t.name, ": ");
            t.run();
        }
    }
}

} // end main_package
