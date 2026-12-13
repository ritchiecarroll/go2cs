namespace go.WitnessDynCrossAssembly;

using fmt = fmt_package;
using decl = go.WitnessDynCrossAssembly.decl_package;
using elem = go.WitnessDynCrossAssembly.elem_package;
using go.WitnessDynCrossAssembly;

partial class typed_package {

public static @string Run() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "a";
    ref var b = ref heap<@string>(out var Ꮡb);
    b = "b";
    decl.Store<ж<elem.Cfg>, decl.ObjectΔshapeDyn<ж<elem.Cfg>>> s = default;
    s.Add(Ꮡ(new elem.Cfg(Name: Ꮡa)));
    s.Add(Ꮡ(new elem.Cfg(Name: Ꮡb)));
    any any1 = s;
    var (_, same) = any1._<decl.Store<ж<elem.Cfg>, decl.ObjectΔshapeDyn<ж<elem.Cfg>>>>(ᐧ);
    decl.Applier<ж<elem.Cfg>, decl.namedΔshapeDyn<ж<elem.Cfg>>> ap = default;
    var c = Ꮡ(new elem.Cfg(Name: Ꮡa));
    var other = Ꮡ(new elem.Cfg(Name: Ꮡa));
    return fmt.Sprint(ap.Apply((ж<elem.Cfg>)(nil)), " ", ap.Apply(c), " ", ap.Same(c), " ", ap.Same(other), " ", s.Names(), " ", same, " ",
        decl.Local());
}

} // end typed_package
