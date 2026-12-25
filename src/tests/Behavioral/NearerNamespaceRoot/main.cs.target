namespace go;

using fmt = fmt_package;
using typed = NearerNamespaceRoot.sigs.NearerNamespaceRoot.typed_package;
using NearerNamespaceRoot.sigs.NearerNamespaceRoot;

partial class main_package {

internal static partial void main() {
    var gateways = typed.NewGateways();
    var (one, name) = gateways.Get();
    var (list, listName) = gateways.List();

    fmt.Println(one.N, name, len(list.Items), list.Items[0].N, listName);
    var (ᴛ1, ᴛ2) = typed.Version();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4, ᴛ5) = typed.Second();
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7, ᴛ8, ᴛ9) = typed.Handled();
    fmt.Println(ᴛ6, ᴛ7, ᴛ8, ᴛ9);
}

} // end main_package
