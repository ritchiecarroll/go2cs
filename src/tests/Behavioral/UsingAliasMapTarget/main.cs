global using Index = go.map<go.@string, go.slice<go.@string>>;

namespace go;

using fmt = fmt_package;
using lib = UsingAliasMapTarget.lib_package;
using UsingAliasMapTarget;
using http = net.http_package;

partial class main_package {

internal static void main() {
    var r = new libꓸReferences{["fmt"] = new map<libꓸSymbol, bool>{["Println"] = true, ["Sprint"] = true}, ["os"] = new map<libꓸSymbol, bool>{["Exit"] = true}};
    fmt.Println("references:", lib.Count(r));

    var h = new libꓸHeaders{["x"] = new map<@string, slice<@string>>{["Y"] = ["z"]}};
    fmt.Println("headers:", len(h["x"]["Y"]));

    var idx = new Index{["Println"] = ["fmt"]};
    fmt.Println("index:", len(idx["Println"]), idx["Println"][0]);

    fmt.Println("describe:", lib.Describe());
    fmt.Println("visit:", lib.Visit());
}

} // end main_package
