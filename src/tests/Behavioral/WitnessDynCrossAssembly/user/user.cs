namespace go.WitnessDynCrossAssembly;

using fmt = fmt_package;
using decl = go.WitnessDynCrossAssembly.decl_package;
using elem = go.WitnessDynCrossAssembly.elem_package;
using holder = go.WitnessDynCrossAssembly.holder_package;
using go.WitnessDynCrossAssembly;

partial class user_package {

public static @string Run() {
    ref var a = ref heap<@string>("a", out var Ꮡa);
    holder.Cache<ж<elem.Cfg>, decl.ObjectΔshapeDyn<ж<elem.Cfg>>> c = default;
    c.Put(Ꮡ(new elem.Cfg(Name: Ꮡa)));
    holder.Cache<ж<decl.L>, decl.LжObjectΔshape> d = default;
    d.Put(Ꮡ(new decl.L(N: "L")));
    var (_, same) = d.Store()._<decl.Store<ж<decl.L>, decl.LжObjectΔshape>>(ᐧ);
    return fmt.Sprint(c.Names(), " ", d.Names(), " ", same);
}

} // end user_package
