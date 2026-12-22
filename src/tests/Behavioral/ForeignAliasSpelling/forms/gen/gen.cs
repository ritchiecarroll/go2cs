namespace go.ForeignAliasSpelling.forms;

using Δplugin = go.ForeignAliasSpelling.forms.plugin.plugin_go_package;
using pb = go.ForeignAliasSpelling.forms.pb_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class gen_package {

public static ж<pb.Response> Generate(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    var r = @new<pb.Response>();
    foreach (var (_, n) in range(names)) {
        r.File = append(r.File, Ꮡ(new plugin_goꓸResponse_File(Name: n + ".go"u8, Content: "package "u8 + n)));
    }
    ref var last = ref heap<pb.Response_File>(new plugin_goꓸResponse_File(Name: "last"), out var Ꮡlast);
    r.File = append(r.File, Ꮡlast);
    return r;
}

} // end gen_package
