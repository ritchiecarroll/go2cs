namespace go;

using fmt = fmt_package;
using box = OwnTypeNamedAsPath.crypto.compress.box_package;
using storage = OwnTypeNamedAsPath.registry.storage_package;
using OwnTypeNamedAsPath.crypto.compress;
using OwnTypeNamedAsPath.registry;

partial class main_package {

internal static void main() {
    var r = storage.New(4);
    var (ᴛ1, ᴛ2) = r.Repository("a").Describe();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(r.Hold().Sum());

    var p = r.Page(7);
    p.Rename("renamed");
    fmt.Println(p.OwnTypeNamedAsPath.Last(), p.Name());
    var (ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8) = box.New().Describe();
    fmt.Println(ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8);
}

} // end main_package
