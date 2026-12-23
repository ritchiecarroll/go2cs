namespace go;

using fmt = fmt_package;
using storage = OwnTypeNamedAsPath.registry.storage_package;
using OwnTypeNamedAsPath.registry;

partial class main_package {

internal static void main() {
    var r = storage.New(4);
    var (ᴛ1, ᴛ2) = r.Repository("a").Describe();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(r.Hold().Sum());
    fmt.Println(r.Page(7).OwnTypeNamedAsPath.Last());
}

} // end main_package
