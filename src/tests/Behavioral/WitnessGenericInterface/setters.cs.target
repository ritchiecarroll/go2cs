namespace go;

using fmt = fmt_package;
using lib = WitnessGenericInterface.lib_package;
using WitnessGenericInterface;

partial class main_package {

partial struct cfg {
    internal @string v;
}

internal static void Set(this ref cfg c, @string s) { c.v = s; }
internal static @string Get(this ref cfg c) { return c.v; }

partial struct shouting {
}

internal static ж<cfg> Make(this shouting _, @string s) { return Ꮡ(new cfg(s + "!"u8)); }

internal static partial void setters() {
    var m = lib.NewMaker<cfg, lib.SetterΔshapeDyn<ж<cfg>, cfg>>();
    var p = m.Make("x");
    var evalᴛ1 = p.Get();
    fmt.Println(p.v, evalᴛ1);
    fmt.Println(new lib.Made<cfg, lib.SetterΔshapeDyn<ж<cfg>, cfg>>(M: m).Use("y"), new lib.Made<cfg, lib.SetterΔshapeDyn<ж<cfg>, cfg>>(M: new shouting()).Use("z"));
}

} // end main_package
