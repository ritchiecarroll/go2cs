namespace go;

using fmt = fmt_package;
using engine = ForeignAliasSpelling.engine_package;
using gen = ForeignAliasSpelling.forms.gen_package;
using template = ForeignAliasSpelling.html.template_package;
using managed = ForeignAliasSpelling.managed_package;
using managedtest = ForeignAliasSpelling.managed.managedtest_package;
using words = ForeignAliasSpelling.words_package;
using ForeignAliasSpelling;
using ForeignAliasSpelling.forms;
using ForeignAliasSpelling.html;
using ForeignAliasSpelling.managed;
using pb = ForeignAliasSpelling.forms.pb_package;
using Δinternal = ForeignAliasSpelling.managed.internal_package;

partial class main_package {

internal static void main() {
    @string name = words.Name(0);
    @string other = words.Name(1);
    name += "-"u8 + other;
    var list = words.Names();
    list = append(list, name);
    var at = words.At(3, 4);
    at.X++;
    var origin = words.Origin();
    origin.Y = at.X;
    fmt.Println(name, list, len(list), at.Value, origin);

    foreach (var (_, f) in range(gen.Generate("one", "two").File)) {
        fmt.Printf("%s %q\n"u8, f.Name, f.Content);
    }

    var e = Ꮡ(new engine.Engine());
    e.SetTemplate(Ꮡ(new template.Template(HTML: "p")));
    fmt.Println(e.Render("twice", "x"));
    e.SetFuncMap(new templateꓸFuncMap(new map<@string, Func<@string, @string>>{["twice"] = [GoFunc("main.func1")] (@string s) => s + s}));
    fmt.Println(e.Render("twice", "x"), e.Len());

    var (ᴛ1, ᴛ2) = managedtest.Run(managed.Default(), "a", "b");
    fmt.Println(ᴛ1, ᴛ2);
}

} // end main_package
