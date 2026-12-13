// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11.3): v.go as the converter would emit it. v closes w's open
// T twice and chooses per pair: x places no pair for *z.Cfg, so Dyn; x places LжObjectΔshape, so the pair.
namespace go.WitnessCrossModule;

using fmt = go.fmt_package;
using w = w_package;
using x = x_package;
using z = z_package;

partial class v_package {

public static @string Run() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "a"u8;
    w.Cache<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>> c = default;
    c.Put(Ꮡ(new z.Cfg(Name: Ꮡa)));
    w.Cache<ж<x.L>, x.LжObjectΔshape> d = default;
    d.Put(Ꮡ(new x.L(N: "L"u8)));
    var (_, same) = d.Store()._<x.Store<ж<x.L>, x.LжObjectΔshape>>(ᐧ);
    return fmt.Sprint(c.Names(), " ", d.Names(), " ", same);
}

} // end v_package
