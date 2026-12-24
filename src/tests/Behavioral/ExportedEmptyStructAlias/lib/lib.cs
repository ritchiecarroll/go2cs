global using None = go.EmptyStruct;
global using Set = go.map<go.@string, go.EmptyStruct>;

namespace go.ExportedEmptyStructAlias;

using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

partial struct Empty {
}

public static Set New(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    var s = new Set{};
    foreach (var (_, name) in range(names)) {
        s[name] = new None();
    }
    return s;
}

} // end lib_package
