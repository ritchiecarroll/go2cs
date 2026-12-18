namespace go;

using fmt = fmt_package;
using lib = TypeArgumentImportPath.lib_package;
using TypeArgumentImportPath;

partial class main_package {

partial struct Plain<T> {
    public T V;
}

internal partial struct main_type /*dyn*/ {
    public lib.Item X;
}

internal static void main() {
    fmt.Printf("%T\n"u8, new Plain<ж<lib.Item>>());
    fmt.Printf("%T\n"u8, new Plain<slice<lib.Item>>());
    fmt.Printf("%T\n"u8, new Plain<map<@string, ж<lib.Item>>>());
    fmt.Printf("%T\n"u8, new Plain<channel<lib.Item>>());
    fmt.Printf("%T\n"u8, new Plain<Func<ж<lib.Item>, @string>>());
    fmt.Printf("%T\n"u8, new Plain<array<lib.Item>>(V: array<lib.Item>([new(N: 1), new(N: 2)])));
    fmt.Printf("%T\n"u8, new Plain<slice<Plain<ж<lib.Item>>>>());
    fmt.Printf("%T\n"u8, new Plain<main_type>());
    fmt.Printf("%T\n"u8, new lib.Pair<lib.Item, ж<lib.Item>>());
    fmt.Printf("%T\n"u8, new lib.Pair<slice<lib.Item>, nint>());
    fmt.Printf("%T\n"u8, new Plain<lib.Item>());
    fmt.Printf("%T %T\n"u8, slice<lib.Item>([]), Ꮡ(new lib.Item()));
}

} // end main_package
