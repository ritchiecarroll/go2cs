global using FuncMap = go.ForeignAliasSpelling.text.template_package.FuncMap;

namespace go.ForeignAliasSpelling.html;

using template = go.ForeignAliasSpelling.text.template_package;
using go.ForeignAliasSpelling.text;

partial class template_package {

partial struct Template {
    public @string HTML;
    public FuncMap Funcs;
}

internal static partial @string Render⁔(/*this*/ ref Template t, @string name, @string arg) {
    var (f, ok) = t.Funcs[name, ꟷ]; if (ok) {
        var evalᴛ1 = f(arg);
        return "<"u8 + t.HTML + ">"u8 + evalᴛ1;
    }
    return "<"u8 + t.HTML + ">"u8 + arg;
}

} // end template_package
